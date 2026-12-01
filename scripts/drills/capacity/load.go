// Mixed business traffic against the fixed loopback entrance of the disposable capacity project.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"math/rand"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/askxuan/common"
	"github.com/askxuan/common/adminpolicy"
	"golang.org/x/net/websocket"
)

const base = "http://127.0.0.1:18586"
const secret = "isolated-capacity-drill-local-signing-key-20261201"

var client = &http.Client{Timeout: 12 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
var stage atomic.Int32
var phaseTimes [3]atomic.Int64
var faultStarting atomic.Bool
var writeSpread time.Duration

func phaseLabel(p int32) string {
	if p == 1 && faultStarting.Load() {
		return "cut"
	}
	return fmt.Sprint(p)
}

var mu sync.Mutex

type stat struct {
	OK, Failed int
	Bins       [12001]int
	MaxMS      int
	FirstError string
}

var stats = map[string]*stat{}
var nodes = map[string]map[string]int{}
var parkOwners = map[string]map[string]int{}
var reconnects atomic.Int64
var activeSockets atomic.Int64
var peakSockets atomic.Int64
var runID string

func measure(name string, start time.Time, err error, phase int32) {
	key := phaseLabel(phase) + "/" + name
	elapsedMS := int(time.Since(start).Milliseconds())
	mu.Lock()
	defer mu.Unlock()
	v := stats[key]
	if v == nil {
		v = &stat{}
		stats[key] = v
	}
	v.Bins[min(len(v.Bins)-1, elapsedMS/10)]++
	v.MaxMS = max(v.MaxMS, elapsedMS)
	if err == nil {
		v.OK++
	} else {
		v.Failed++
		if v.FirstError == "" {
			v.FirstError = err.Error()
		}
	}
}
func api(ctx context.Context, token, method, path string, body any) (json.RawMessage, error) {
	var reader io.Reader
	if body != nil {
		b, e := json.Marshal(body)
		if e != nil {
			return nil, e
		}
		reader = bytes.NewReader(b)
	}
	r, e := http.NewRequestWithContext(ctx, method, base+"/api/v1/"+path, reader)
	if e != nil {
		return nil, e
	}
	r.Header.Set("Content-Type", "application/json")
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	r.Header.Set("X-Client-Type", "h5")
	resp, e := client.Do(r)
	if e != nil {
		return nil, e
	}
	defer resp.Body.Close()
	var v struct {
		Code    *int
		Message string
		Data    json.RawMessage
	}
	if e = json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&v); e != nil {
		return nil, fmt.Errorf("%s %d: %w", path, resp.StatusCode, e)
	}
	if resp.StatusCode != 200 || v.Code == nil || *v.Code != 0 {
		return nil, fmt.Errorf("%s HTTP %d: %v %s", path, resp.StatusCode, func() int {
			if v.Code == nil {
				return -1
			}
			return *v.Code
		}(), v.Message)
	}
	node := resp.Header.Get("X-Drill-Node")
	p := phaseLabel(stage.Load())
	mu.Lock()
	if nodes[p] == nil {
		nodes[p] = map[string]int{}
	}
	nodes[p][node]++
	mu.Unlock()
	return v.Data, nil
}
func sleep(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}

type vu struct {
	id        int
	kind      string
	token     string
	roomOwner string
	confirmed [3]atomic.Int64
}

func (v *vu) mark(p int32) {
	if p != 1 || !faultStarting.Load() {
		v.confirmed[p].CompareAndSwap(0, time.Now().UnixMilli())
	}
}
func (v *vu) park(ctx context.Context) {
	var cookie *http.Cookie
	var lost time.Time
	for ctx.Err() == nil {
		p := stage.Load()
		start := time.Now()
		r, _ := http.NewRequestWithContext(ctx, "GET", base+"/quiet-api/session", nil)
		if cookie != nil {
			r.AddCookie(cookie)
		}
		resp, e := client.Do(r)
		if e == nil {
			io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
			for _, c := range resp.Cookies() {
				if c.Name == "quiet_guest" {
					cookie = c
				}
			}
			if resp.StatusCode != 200 || cookie == nil {
				e = fmt.Errorf("guest session HTTP %d", resp.StatusCode)
			}
		}
		var conn *websocket.Conn
		if e == nil {
			cfg, _ := websocket.NewConfig("ws://127.0.0.1:18586/quiet-ws", "https://localhost:8446")
			cfg.Header.Set("Cookie", cookie.String())
			dial, cancel := context.WithTimeout(ctx, 8*time.Second)
			conn, e = cfg.DialContext(dial)
			cancel()
		}
		var msg struct{ Type, RoomID string }
		if e == nil {
			conn.SetReadDeadline(time.Now().Add(8 * time.Second))
			e = websocket.JSON.Receive(conn, &msg)
			if e == nil && msg.Type != "welcome" {
				e = errors.New("missing welcome")
			}
		}
		if ctx.Err() != nil {
			if conn != nil {
				conn.Close()
			}
			return
		}
		measure("park.join", start, e, p)
		if e != nil {
			if conn != nil {
				conn.Close()
			}
			if !sleep(ctx, time.Millisecond*time.Duration(300+v.id%900)) {
				return
			}
			continue
		}
		mu.Lock()
		owner := strings.Split(msg.RoomID, "-")
		if len(owner) > 1 {
			v.roomOwner = owner[1]
			phase := phaseLabel(p)
			if parkOwners[phase] == nil {
				parkOwners[phase] = map[string]int{}
			}
			parkOwners[phase][owner[1]]++
		}
		mu.Unlock()
		if !lost.IsZero() {
			measure("park.reconnect", lost, nil, p)
			reconnects.Add(1)
			lost = time.Time{}
		}
		count := activeSockets.Add(1)
		for prev := peakSockets.Load(); count > prev && !peakSockets.CompareAndSwap(prev, count); prev = peakSockets.Load() {
		}
		v.mark(p)
		dead := make(chan struct{})
		go func() {
			defer close(dead)
			for {
				conn.SetReadDeadline(time.Now().Add(75 * time.Second))
				var frame []byte
				if websocket.Message.Receive(conn, &frame) != nil {
					return
				}
				if bytes.Contains(frame, []byte(`"type":"state"`)) {
					v.mark(stage.Load())
				}
			}
		}()
		pace := 4 * time.Second
		if v.id%5 == 0 {
			pace = 500 * time.Millisecond
		}
		t := time.NewTicker(pace)
		var turn int
	loop:
		for {
			select {
			case <-ctx.Done():
				break loop
			case <-dead:
				break loop
			case <-t.C:
				turn++
				conn.SetWriteDeadline(time.Now().Add(3 * time.Second))
				e = websocket.JSON.Send(conn, map[string]any{"type": "move", "x": float64(turn%2) * 0.1, "z": 5, "yaw": float64(turn % 6)})
				conn.SetWriteDeadline(time.Time{})
				if e != nil {
					break loop
				}
			}
		}
		t.Stop()
		conn.Close()
		<-dead
		activeSockets.Add(-1)
		lost = time.Now()
		if !sleep(ctx, time.Millisecond*time.Duration(300+v.id%900)) {
			return
		}
	}
}
func (v *vu) user(ctx context.Context, master string) {
	if v.kind == "park" {
		v.park(ctx)
		return
	}
	path := fmt.Sprintf("chats/CAP%d/messages", v.id)
	var completed [3]bool
	var acknowledged [3]int64
	var previousOrder int64
	interval := 12 * time.Second
	if v.kind == "chat" {
		interval = 4 * time.Second
	}
	next := time.Now()
	nextPoll := next
	for ctx.Err() == nil {
		p := stage.Load()
		if !time.Now().Before(next) {
			start := time.Now()
			var e error
			// Keep history and stock polling active while writes arrive throughout the same window.
			due := p == 0 || time.Since(time.UnixMilli(phaseTimes[p].Load())) >= time.Duration((v.id*7919)%10000)*writeSpread/10000
			counts := true
			switch v.kind {
			case "activity":
				var data json.RawMessage
				data, e = api(ctx, v.token, "GET", "marketing/activities/800001", nil)
				if e == nil && !bytes.Contains(data, []byte("Capacity")) {
					e = errors.New("unexpected activity")
				}
			case "diy":
				items := []map[string]any{{"materialId": 800001, "materialName": "Capacity bead", "quantity": 1, "spec": "10mm", "unitPrice": 2}}
				var data json.RawMessage
				data, e = api(ctx, v.token, "POST", "diy/orders/availability", map[string]any{"designId": 800000 + v.id, "items": items})
				if e == nil && !bytes.Contains(data, []byte(`"orderable":true`)) {
					e = errors.New("not orderable")
				}
				if v.id%20 == 0 && !completed[p] && !due {
					counts = false
				}
				if e == nil && v.id%20 == 0 && !completed[p] && due {
					buy := time.Now()
					body := map[string]any{"userId": fmt.Sprint(800000 + v.id), "designId": 800000 + v.id, "items": items, "addressId": 1, "requestId": fmt.Sprintf("capacity-%s-%d-%d", runID, v.id, p)}
					var ids [2]int64
					for i := range ids {
						data, e = api(ctx, v.token, "POST", "diy/orders", body)
						if e != nil {
							break
						}
						var row struct{ ID int64 }
						e = json.Unmarshal(data, &row)
						if e != nil || row.ID == 0 {
							e = errors.New("missing order ID")
							break
						}
						ids[i] = row.ID
					}
					if e == nil && p == 1 {
						previousOrder = ids[0]
					}
					if e == nil && p == 2 && previousOrder > 0 {
						body["requestId"] = fmt.Sprintf("capacity-%s-%d-1", runID, v.id)
						var old json.RawMessage
						old, e = api(ctx, v.token, "POST", "diy/orders", body)
						if e == nil {
							var row struct{ ID int64 }
							if err := json.Unmarshal(old, &row); err != nil || row.ID != previousOrder {
								e = errors.New("previously accepted order changed after failover")
							}
						}
					}
					if e == nil && ids[0] != ids[1] {
						e = errors.New("duplicate order")
					}
					measure("diy.checkout-retry", buy, e, p)
				}
			case "chat":
				marker := fmt.Sprintf("cap-%s-%d-%d", runID, v.id, p)
				if !completed[p] && due {
					_, e = api(ctx, v.token, "POST", path, map[string]string{"clientMessageId": marker, "kind": "text", "content": marker})
					var page json.RawMessage
					if e == nil {
						page, e = api(ctx, master, "GET", path+"?size=50", nil)
						if e == nil && p == 2 && completed[1] && !bytes.Contains(page, []byte(fmt.Sprintf("cap-%s-%d-1-reply", runID, v.id))) {
							e = errors.New("previously acknowledged reply missing after failover")
						}
						if e == nil && !bytes.Contains(page, []byte(marker)) {
							e = errors.New("master did not receive message")
						}
					}
					if e == nil {
						_, e = api(ctx, master, "POST", path, map[string]string{"clientMessageId": marker + "-reply", "kind": "text", "content": marker + "-reply"})
					}
					if e == nil {
						page, e = api(ctx, v.token, "GET", path+"?size=50", nil)
						if e == nil && !bytes.Contains(page, []byte(marker+"-reply")) {
							e = errors.New("customer did not receive reply")
						}
					}
					if e == nil {
						var w struct{ List []struct{ ID int64 } }
						if json.Unmarshal(page, &w) == nil && len(w.List) > 0 {
							acknowledged[p] = w.List[len(w.List)-1].ID
						}
						_, e = api(ctx, v.token, "POST", fmt.Sprintf("chats/CAP%d/read", v.id), map[string]int64{"throughId": acknowledged[p]})
					}
				} else {
					counts = completed[p]
					cursor := acknowledged[p]
					if p > 0 && !completed[p] {
						cursor = acknowledged[p-1]
					}
					_, e = api(ctx, v.token, "GET", fmt.Sprintf("%s?size=50&afterId=%d", path, cursor), nil)
				}
			}
			if ctx.Err() != nil {
				return
			}
			measure(v.kind, start, e, p)
			if e == nil && counts {
				completed[p] = true
				v.mark(p)
			}
			next = time.Now().Add(interval)
		}
		if !time.Now().Before(nextPoll) {
			tick := time.Now()
			data, err := api(ctx, v.token, "GET", "chats/incoming-call", nil)
			if ctx.Err() != nil {
				return
			}
			measure("incoming-call", tick, err, p)
			var hint struct{ PollAfterMs int }
			interval := 3 * time.Second
			if err == nil && json.Unmarshal(data, &hint) == nil && hint.PollAfterMs == 30000 {
				interval = 30 * time.Second
			}
			nextPoll = time.Now().Add(interval)
		}
		if !sleep(ctx, max(time.Millisecond, min(time.Until(next), time.Until(nextPoll)))) {
			return
		}
	}
}
func main() {
	n := flag.Int("users", 10000, "distinct simulated users")
	connections := flag.Int("http-connections", 0, "HTTP connection limit, defaults to one per user")
	ramp := flag.Duration("ramp", 60*time.Second, "arrival ramp")
	hold := flag.Duration("hold", 90*time.Second, "full-load time per phase")
	dir := flag.String("out", "", "local run directory")
	fault := flag.Bool("fault", false, "request an external stop of the isolated blue node")
	flag.DurationVar(&writeSpread, "write-spread", 40*time.Second, "spread each group of sends and purchases over this interval, use 0 for a burst")
	flag.Parse()
	writeSpread = min(max(0, writeSpread), *hold/2)
	if *n < 10 || *n > 10000 || *dir == "" {
		panic("users 10..10000 and out required")
	}
	if *connections == 0 {
		*connections = *n
	}
	if *connections < 1 || *connections > 10000 {
		panic("http-connections must be 1..10000")
	}
	client.Transport = &http.Transport{MaxIdleConns: *connections, MaxIdleConnsPerHost: *connections, MaxConnsPerHost: *connections, IdleConnTimeout: 90 * time.Second}
	if e := os.MkdirAll(*dir, 0700); e != nil {
		panic(e)
	}
	runID = fmt.Sprint(time.Now().UnixMilli())
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	masterToken, e := common.GenAccessToken(secret, common.TokenInfo{UserId: 3, UserType: "admin", Roles: []string{"master"}, ClientID: "master", RoleID: 3, AuthzScope: adminpolicy.Scope("master"), SessionID: "capacity-master", MasterID: 1, TempleID: 1, TempleCode: "T001"}, 14400)
	if e != nil {
		panic(e)
	}
	group := map[string]int{}
	users := make([]*vu, 0, *n)
	var wg sync.WaitGroup
	arrivals := rand.New(rand.NewSource(1)).Perm(*n)
	start := time.Now()
	for i := 1; i <= *n; i++ {
		kind := "diy"
		if i <= *n/10 {
			kind = "park"
		} else if i <= *n/5 {
			kind = "chat"
		} else if i <= *n*6/10 {
			kind = "activity"
		}
		token, e := common.GenAccessToken(secret, common.TokenInfo{UserId: int64(800000 + i), UserType: "user", Roles: []string{"customer"}, ClientID: "customer", SessionID: fmt.Sprintf("capacity-%d", 800000+i)}, 14400)
		if e != nil {
			panic(e)
		}
		v := &vu{id: i, kind: kind, token: token}
		group[kind]++
		users = append(users, v)
		wg.Add(1)
		go func(index int, v *vu) {
			defer wg.Done()
			if sleep(ctx, time.Until(start.Add(time.Duration(float64(*ramp)*float64(index)/float64(*n))))) {
				v.user(ctx, masterToken)
			}
		}(arrivals[i-1], v)
	}
	time.Sleep(max(0, time.Until(start.Add(*ramp))))
	phaseStarts := [3]int64{start.UnixMilli(), time.Now().UnixMilli(), 0}
	phaseTimes[1].Store(phaseStarts[1])
	stage.Store(1)
	time.Sleep(*hold)
	if *fault {
		faultStarting.Store(true)
		if e = os.WriteFile(filepath.Join(*dir, "cut-request"), []byte(runID), 0600); e != nil {
			panic(e)
		}
		deadline := time.Now().Add(30 * time.Second)
		for {
			if _, e = os.Stat(filepath.Join(*dir, "cut-done")); e == nil {
				break
			}
			if time.Now().After(deadline) {
				panic("node fault not acknowledged")
			}
			time.Sleep(50 * time.Millisecond)
		}
		phaseStarts[2] = time.Now().UnixMilli()
		phaseTimes[2].Store(phaseStarts[2])
		stage.Store(2)
		time.Sleep(*hold)
	}
	cancel()
	wg.Wait()
	coverage := map[string]map[string]int{}
	finalOwners := map[string]int{}
	lastConfirmation := map[string]int64{}
	for _, v := range users {
		if v.kind == "park" {
			finalOwners[v.roomOwner]++
		}
		for phase := range v.confirmed {
			key := fmt.Sprint(phase)
			if coverage[key] == nil {
				coverage[key] = map[string]int{}
			}
			if confirmed := v.confirmed[phase].Load(); confirmed > 0 {
				coverage[key][v.kind]++
				lastConfirmation[key] = max(lastConfirmation[key], confirmed-phaseStarts[phase])
			}
		}
	}
	metrics := map[string]any{}
	passed := true
	for key, s := range stats {
		percent := func(q float64) int {
			want := int(math.Ceil(q * float64(s.OK+s.Failed)))
			count := 0
			for i, v := range s.Bins {
				count += v
				if count >= want {
					if i == len(s.Bins)-1 {
						return s.MaxMS + 1
					}
					return (i + 1) * 10
				}
			}
			return s.MaxMS + 1
		}
		metrics[key] = map[string]any{"ok": s.OK, "failed": s.Failed, "p95msUpper": percent(.95), "p99msUpper": percent(.99), "maxMs": s.MaxMS, "example": s.FirstError}
		if strings.HasPrefix(key, "1/") && s.Failed > 0 {
			passed = false
		}
	}
	for k, count := range group {
		if coverage["1"][k] != count || (*fault && coverage["2"][k] != count) {
			passed = false
		}
	}
	if *fault && (len(parkOwners["0"]) < 2 || reconnects.Load() == 0 || len(finalOwners) != 1 || finalOwners[""] != 0) {
		passed = false
	}
	report := map[string]any{"run": runID, "passed": passed, "users": *n, "httpConnectionLimit": *connections, "mix": group, "confirmedDistinct": coverage, "metrics": metrics, "lastUserConfirmedMs": lastConfirmation, "upstreams": nodes, "roomOwners": parkOwners, "finalParkOwners": finalOwners, "peakParkSockets": peakSockets.Load(), "rejoined": reconnects.Load(), "ramp": ramp.String(), "writeSpread": writeSpread.String(), "holdPerPhase": hold.String(), "nodeFailure": *fault, "duration": time.Since(start).String()}
	b, _ := json.MarshalIndent(report, "", "  ")
	if e = os.WriteFile(filepath.Join(*dir, "result.json"), b, 0600); e != nil {
		panic(e)
	}
	fmt.Printf("passed=%t users=%d confirmed=%v peakSockets=%d rejoined=%d\n", passed, *n, coverage, peakSockets.Load(), reconnects.Load())
	if !passed {
		os.Exit(1)
	}
}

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
	"github.com/google/uuid"
	"golang.org/x/net/websocket"
)

const base = "http://127.0.0.1:18586"
const secret = "isolated-capacity-drill-local-signing-key-20261201"

var client = &http.Client{Timeout: 12 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
var stage atomic.Int32
var phaseTimes [3]atomic.Int64
var faultStarting atomic.Bool
var writeSpread time.Duration
var incomingPath = "chats/incoming-call"

func phaseLabel(p int32) string {
	if p == 1 && faultStarting.Load() {
		return "cut"
	}
	return fmt.Sprint(p)
}

var mu sync.Mutex

type stat struct {
	OK, Failed                int
	Bins                      [12001]int
	MaxMS                     int
	FirstError                string
	FirstErrorAt, LastErrorAt int64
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
			v.FirstErrorAt = time.Now().UnixMilli()
		}
		v.LastErrorAt = time.Now().UnixMilli()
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
			// Drain every byte using one buffer per client, including a marker split across reads.
			const state = `"type":"state"`
			buf := make([]byte, 16<<10)
			tail := 0
			for {
				conn.SetReadDeadline(time.Now().Add(75 * time.Second))
				n, err := conn.Read(buf[tail:])
				if n > 0 && bytes.Contains(buf[:tail+n], []byte(state)) {
					v.mark(stage.Load())
				}
				if err != nil {
					return
				}
				end := tail + n
				tail = copy(buf, buf[max(0, end-len(state)+1):end])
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
	// The H5 shell polls independently while the user sends a message or checks out.
	pollDone := make(chan struct{})
	go func() {
		defer close(pollDone)
		for ctx.Err() == nil {
			p := stage.Load()
			start := time.Now()
			data, err := api(ctx, v.token, "GET", incomingPath, nil)
			if ctx.Err() != nil {
				return
			}
			measure("incoming-call", start, err, p)
			delay := 3 * time.Second
			var hint struct{ PollAfterMs int }
			if err == nil && json.Unmarshal(data, &hint) == nil && hint.PollAfterMs == 30000 {
				delay = 30 * time.Second
			}
			if !sleep(ctx, delay) {
				return
			}
		}
	}()
	defer func() { <-pollDone }()
	path := fmt.Sprintf("chats/CAP%d/messages", v.id)
	var completed [3]bool
	var acknowledged [3]int64
	var previousOrder int64
	interval := 12 * time.Second
	if v.kind == "chat" {
		interval = 4 * time.Second
	}
	next := time.Now()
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
				request := func(step, token, method, url string, payload any) (json.RawMessage, error) {
					started := time.Now()
					data, err := api(ctx, token, method, url, payload)
					if ctx.Err() == nil {
						measure("chat."+step, started, err, p)
					}
					return data, err
				}
				if !completed[p] && due {
					_, e = request("send", v.token, "POST", path, map[string]string{"clientMessageId": marker, "kind": "text", "content": marker})
					var page json.RawMessage
					if e == nil {
						page, e = request("master-read", master, "GET", path+"?size=50", nil)
						if e == nil && p == 2 && completed[1] && !bytes.Contains(page, []byte(fmt.Sprintf("cap-%s-%d-1-reply", runID, v.id))) {
							e = errors.New("previously acknowledged reply missing after failover")
						}
						if e == nil && !bytes.Contains(page, []byte(marker)) {
							e = errors.New("master did not receive message")
						}
					}
					if e == nil {
						_, e = request("reply", master, "POST", path, map[string]string{"clientMessageId": marker + "-reply", "kind": "text", "content": marker + "-reply"})
					}
					if e == nil {
						page, e = request("receive", v.token, "GET", path+"?size=50", nil)
						if e == nil && !bytes.Contains(page, []byte(marker+"-reply")) {
							e = errors.New("customer did not receive reply")
						}
					}
					if e == nil {
						var w struct{ List []struct{ ID int64 } }
						if json.Unmarshal(page, &w) == nil && len(w.List) > 0 {
							acknowledged[p] = w.List[len(w.List)-1].ID
						}
						_, e = request("receipt", v.token, "POST", fmt.Sprintf("chats/CAP%d/read", v.id), map[string]int64{"throughId": acknowledged[p]})
					}
					if ctx.Err() == nil {
						measure("chat.exchange", start, e, p)
					}
				} else {
					counts = completed[p]
					cursor := acknowledged[p]
					if p > 0 && !completed[p] {
						cursor = acknowledged[p-1]
					}
					_, e = request("poll", v.token, "GET", fmt.Sprintf("%s?size=50&afterId=%d", path, cursor), nil)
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
		if !sleep(ctx, time.Until(next)) {
			return
		}
	}
}

type ringSample struct {
	Direction  string `json:"direction"`
	AcceptedMS int64  `json:"acceptedMs"`
	ObservedMS int64  `json:"observedMs"`
	Error      string `json:"error,omitempty"`
}

// Start just after an empty poll so discovery includes the normal H5 polling delay.
func probeRing(ctx context.Context, caller, callee, conversation string, sample *ringSample) error {
	type result struct {
		Call *struct{ ID, ConversationID, State string }
	}
	var idle result
	data, err := api(ctx, callee, "GET", "chats/incoming-call", nil)
	if err != nil {
		return err
	}
	if json.Unmarshal(data, &idle) != nil || idle.Call != nil {
		return errors.New("expected an idle recipient")
	}
	start := time.Now()
	path := "chats/" + conversation + "/calls"
	id := uuid.NewString()
	data, err = api(ctx, caller, "POST", path, map[string]string{"action": "start", "kind": "audio", "sdp": "v=0\r\nisolated-capacity-probe", "clientId": id})
	if err != nil {
		return err
	}
	sample.AcceptedMS = time.Since(start).Milliseconds()
	var invitation result
	if json.Unmarshal(data, &invitation) != nil || invitation.Call == nil || invitation.Call.ID != id || invitation.Call.State != "ringing" {
		return errors.New("invitation was not accepted")
	}
	next := start.Add(3 * time.Second)
	for {
		if !sleep(ctx, max(time.Duration(0), time.Until(next))) {
			return ctx.Err()
		}
		data, err = api(ctx, callee, "GET", incomingPath, nil)
		if err != nil {
			return err
		}
		var seen result
		if err = json.Unmarshal(data, &seen); err != nil {
			return err
		}
		if seen.Call != nil {
			if seen.Call.ID != id || seen.Call.ConversationID != conversation || seen.Call.State != "ringing" {
				return errors.New("recipient received a different invitation")
			}
			sample.ObservedMS = time.Since(start).Milliseconds()
			break
		}
		next = time.Now().Add(3 * time.Second)
	}
	data, err = api(ctx, callee, "POST", path+"/"+id, map[string]string{"action": "reject"})
	if err != nil {
		return err
	}
	var ended result
	if json.Unmarshal(data, &ended) != nil || ended.Call == nil || ended.Call.ID != id || ended.Call.State != "rejected" {
		return errors.New("callee could not dismiss the invitation")
	}
	return nil
}

// Match the node being stopped to the room owner IDs observed on live sockets.
func blueParkOwner(ctx context.Context) (string, error) {
	const url = "http://blue:8096/quiet-api/"
	session, _ := http.NewRequestWithContext(ctx, http.MethodGet, url+"session", nil)
	resp, err := client.Do(session)
	if err != nil {
		return "", err
	}
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	cfg, _ := websocket.NewConfig("ws://blue:8096/quiet-ws", "https://localhost:8446")
	for _, cookie := range resp.Cookies() {
		cfg.Header.Add("Cookie", cookie.Name+"="+cookie.Value)
	}
	conn, err := cfg.DialContext(ctx)
	if err != nil {
		return "", err
	}
	defer conn.Close()
	conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	var welcome struct{ Type, RoomID string }
	if err = websocket.JSON.Receive(conn, &welcome); err != nil {
		return "", err
	}
	parts := strings.SplitN(welcome.RoomID, "-", 3)
	if welcome.Type != "welcome" || len(parts) != 3 || parts[0] != "park" || parts[1] == "" {
		return "", errors.New("blue node returned an invalid room ID")
	}
	return parts[1], nil
}

func main() {
	n := flag.Int("users", 10000, "distinct simulated users")
	connections := flag.Int("http-connections", 0, "HTTP connection limit, defaults to one per user")
	ramp := flag.Duration("ramp", 60*time.Second, "arrival ramp")
	hold := flag.Duration("hold", 180*time.Second, "full-load time per phase")
	dir := flag.String("out", "", "local run directory")
	fault := flag.Bool("fault", false, "request an external stop of the isolated blue node")
	probes := flag.Bool("ring-probes", false, "check invitation discovery in both directions during each full-load phase")
	waitForCalls := flag.Bool("wait-for-calls", true, "use the H5 incoming-call wait protocol")
	flag.DurationVar(&writeSpread, "write-spread", 40*time.Second, "spread each group of sends and purchases over this interval, use 0 for a burst")
	flag.Parse()
	if *waitForCalls {
		incomingPath += "?wait=1"
	}
	writeSpread = min(max(0, writeSpread), *hold/2)
	if *n < 10 || *n > 10000 || *dir == "" {
		panic("users 10..10000 and out required")
	}
	if *fault && *n/10 < 3 {
		panic("the three-node fault drill needs at least 30 users")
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
	var stoppedOwner string
	var ownerErr error
	if *fault {
		preflight, finish := context.WithTimeout(ctx, 15*time.Second)
		for {
			stoppedOwner, ownerErr = blueParkOwner(preflight)
			if ownerErr == nil || !sleep(preflight, 250*time.Millisecond) {
				break
			}
		}
		finish()
	}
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
	var rings [2][]ringSample
	probePhase := func(p int32) {
		if !*probes {
			return
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			v := users[len(users)-1]
			for _, direction := range []string{"master-to-customer", "customer-to-master"} {
				caller, callee := masterToken, v.token
				if direction == "customer-to-master" {
					caller, callee = callee, caller
				}
				probeCtx, stop := context.WithTimeout(ctx, min(30*time.Second, *hold/2))
				sample := ringSample{Direction: direction}
				if err := probeRing(probeCtx, caller, callee, fmt.Sprintf("CAP%d", v.id), &sample); err != nil {
					sample.Error = err.Error()
				} else if stage.Load() != p || (p == 1 && faultStarting.Load()) {
					sample.Error = "probe crossed the stage boundary"
				}
				stop()
				rings[p-1] = append(rings[p-1], sample)
			}
		}()
	}
	probePhase(1)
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
		probePhase(2)
		time.Sleep(*hold)
	}
	finalActivePark := activeSockets.Load()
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
		m := map[string]any{"ok": s.OK, "failed": s.Failed, "p95msUpper": percent(.95), "p99msUpper": percent(.99), "maxMs": s.MaxMS, "example": s.FirstError}
		if s.Failed > 0 {
			m["firstErrorUnixMs"], m["lastErrorUnixMs"] = s.FirstErrorAt, s.LastErrorAt
		}
		metrics[key] = m
		if !strings.HasPrefix(key, "0/") && s.Failed > 0 {
			passed = false
		}
	}
	for k, count := range group {
		if coverage["1"][k] != count || (*fault && coverage["2"][k] != count) {
			passed = false
		}
	}
	if *fault && (len(parkOwners["0"]) != 3 || parkOwners["0"][stoppedOwner] == 0 || reconnects.Load() == 0 || len(finalOwners) != 2 || finalOwners[stoppedOwner] != 0 || finalOwners[""] != 0 || finalActivePark != int64(group["park"])) {
		passed = false
	}
	report := map[string]any{"run": runID, "passed": passed, "users": *n, "httpConnectionLimit": *connections, "mix": group, "confirmedDistinct": coverage, "metrics": metrics, "lastUserConfirmedMs": lastConfirmation, "upstreams": nodes, "roomOwners": parkOwners, "finalParkOwners": finalOwners, "peakParkSockets": peakSockets.Load(), "rejoined": reconnects.Load(), "ramp": ramp.String(), "writeSpread": writeSpread.String(), "holdPerPhase": hold.String(), "nodeFailure": *fault, "duration": time.Since(start).String()}
	if *probes {
		report["ringProbes"] = rings
		for i, phase := range rings {
			if (i == 0 || *fault) && len(phase) != 2 {
				passed = false
			}
			for _, sample := range phase {
				if sample.Error != "" {
					passed = false
				}
			}
		}
		report["passed"] = passed
	}
	report["finalLiveParkSockets"] = finalActivePark
	report["stoppedParkOwner"] = stoppedOwner
	if ownerErr != nil {
		report["parkOwnerProbeError"] = ownerErr.Error()
	}
	report["incomingPath"] = incomingPath
	report["independentForegroundPolling"] = true
	b, _ := json.MarshalIndent(report, "", "  ")
	if e = os.WriteFile(filepath.Join(*dir, "result.json"), b, 0600); e != nil {
		panic(e)
	}
	fmt.Printf("passed=%t users=%d confirmed=%v peakSockets=%d rejoined=%d\n", passed, *n, coverage, peakSockets.Load(), reconnects.Load())
	if !passed {
		os.Exit(1)
	}
}

package middleware

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/askxuan/common"
	"github.com/askxuan/gateway-service/internal/config"
	"github.com/askxuan/gateway-service/internal/proxy"
)

func TestOnlyLiveSessionAttestationReplacesLegacyRedisCheck(t *testing.T) {
	for _, tc := range []struct {
		name     string
		status   int
		marker   string
		expect   error
		fallback bool
	}{
		{"fresh", 204, "1", nil, false},
		{"missing attestation", 204, "", common.ErrDependencyUnavailable, false},
		{"older authority", 200, "", common.ErrSessionRevoked, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Prefer") != "return=minimal" {
					t.Error("missing negotiation")
				}
				w.Header().Set("X-AskXuan-Session-Checked", tc.marker)
				w.WriteHeader(tc.status)
				if tc.status == 200 {
					_, _ = io.WriteString(w, `{"code":0}`)
				}
			}))
			defer server.Close()
			called := false
			client := &SecurityClient{AuthURL: server.URL, LegacySessionCheck: func(context.Context, *common.CustomClaims) error {
				called = true
				return common.ErrSessionRevoked
			}}
			err := client.ValidateAccess(context.Background(), "test", &common.CustomClaims{UserType: "user"})
			if err != tc.expect || called != tc.fallback {
				t.Fatalf("error %v, legacy session check %v", err, called)
			}
		})
	}
}

func TestBatchChecksFailClosedAndSupportOlderAuthorities(t *testing.T) {
	for _, tc := range []struct {
		name         string
		status       int
		marker, body string
		want         error
		legacy       bool
	}{
		{"approved", 200, "1", "[0]", nil, false}, {"revoked", 200, "1", "[40105]", common.ErrSessionRevoked, false},
		{"invalid token", 200, "1", "[" + strconv.Itoa(common.ErrTokenInvalid.Code) + "]", common.ErrTokenInvalid, false},
		{"forbidden", 403, "", "", common.ErrDependencyUnavailable, false}, {"unknown code", 200, "1", "[99999]", common.ErrDependencyUnavailable, false},
		{"null decision", 200, "1", "[null]", common.ErrDependencyUnavailable, false}, {"missing decision", 200, "1", "[]", common.ErrDependencyUnavailable, false},
		{"missing attestation", 200, "", "[0]", common.ErrDependencyUnavailable, false}, {"old authority", 404, "", "", common.ErrSessionRevoked, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var legacy atomic.Bool
			var batches atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/api/v1/auth/access" {
					legacy.Store(true)
					_, _ = io.WriteString(w, `{"code":40105}`)
					return
				}
				signed, e := common.ParseToken("batch-test", strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
				batches.Add(1)
				if e != nil || signed.ClientID != "gateway-service" || r.Method != "POST" {
					t.Error("expected a signed internal POST")
				}
				w.Header().Set("X-AskXuan-Session-Checked", tc.marker)
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, tc.body)
			}))
			defer srv.Close()
			client := &SecurityClient{AuthURL: srv.URL, Secret: "batch-test", CustomerBatch: &CustomerAccessBatch{}}
			if got := client.ValidateAccess(context.Background(), "synthetic", &common.CustomClaims{UserType: "user"}); got != tc.want || legacy.Load() != tc.legacy || batches.Load() != 1 {
				t.Fatalf("decision %v, legacy %v, batches %d", got, legacy.Load(), batches.Load())
			}
		})
	}
}

func TestTransientCustomerCheckRevalidatesOnce(t *testing.T) {
	for _, tc := range []struct {
		name   string
		first  int
		second int
		want   error
	}{
		{"authority recovers", 200, 0, nil},
		{"upstream recovers", 503, 0, nil},
		{"connection recovers", 0, 0, nil},
		{"revoked during outage", 504, common.ErrSessionRevoked.Code, common.ErrSessionRevoked},
		{"still unavailable", 502, common.ErrDependencyUnavailable.Code, common.ErrDependencyUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			client := &SecurityClient{AuthURL: "http://auth.internal", Secret: "batch-test", CustomerBatch: &CustomerAccessBatch{},
				Client: &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
					defer r.Body.Close()
					var tokens []string
					if err := json.NewDecoder(r.Body).Decode(&tokens); err != nil || len(tokens) != 1 || tokens[0] != "my-token" {
						t.Error("recheck did not present the original customer's token")
					}
					status, code := http.StatusOK, tc.second
					if calls.Add(1) == 1 {
						status, code = tc.first, common.ErrDependencyUnavailable.Code
						if status == 0 {
							return nil, io.ErrUnexpectedEOF
						}
					}
					return &http.Response{StatusCode: status, Header: http.Header{"X-Askxuan-Session-Checked": {"1"}}, Body: io.NopCloser(strings.NewReader("[" + strconv.Itoa(code) + "]"))}, nil
				})},
			}
			if err := client.ValidateAccess(context.Background(), "my-token", &common.CustomClaims{UserType: "user"}); err != tc.want || calls.Load() != 2 {
				t.Fatalf("got %v, %d live checks", err, calls.Load())
			}
		})
	}
}

func TestTransientCustomerCheckHasOneSecondToRecover(t *testing.T) {
	var calls atomic.Int32
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if calls.Add(1) == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		<-release
		w.Header().Set("X-AskXuan-Session-Checked", "1")
		_, _ = io.WriteString(w, "[0]")
	}))
	defer srv.Close()
	defer close(release)
	client := &SecurityClient{AuthURL: srv.URL, Secret: "batch-test", CustomerBatch: &CustomerAccessBatch{}}
	started := time.Now()
	if err := client.ValidateAccess(context.Background(), "my-token", &common.CustomClaims{UserType: "user"}); err != common.ErrDependencyUnavailable || time.Since(started) > 2*time.Second || calls.Load() != 2 {
		t.Fatalf("got %v after %v, %d checks", err, time.Since(started), calls.Load())
	}
}

func TestConcurrentCustomerChecksKeepTheirOwnDecision(t *testing.T) {
	var groups atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		groups.Add(1)
		var tokens []string
		if err := json.NewDecoder(r.Body).Decode(&tokens); err != nil || len(tokens) == 0 || len(tokens) > 64 {
			t.Errorf("invalid group of %d: %v", len(tokens), err)
			http.Error(w, "invalid group", 400)
			return
		}
		codes := make([]int, len(tokens))
		for i, token := range tokens {
			id, _ := strconv.Atoi(token)
			if id%2 == 1 {
				codes[i] = common.ErrSessionRevoked.Code
			}
		}
		w.Header().Set("X-AskXuan-Session-Checked", "1")
		_ = json.NewEncoder(w).Encode(codes)
	}))
	defer srv.Close()
	client := &SecurityClient{AuthURL: srv.URL, Secret: "batch-test", CustomerBatch: &CustomerAccessBatch{}}
	var ready, done sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < 96; i++ {
		ready.Add(1)
		done.Add(1)
		go func(id int) {
			defer done.Done()
			ready.Done()
			<-start
			got := client.checkCustomer(context.Background(), strconv.Itoa(id))
			if id%2 == 0 && got != nil || id%2 == 1 && got != common.ErrSessionRevoked {
				t.Errorf("account %d got %v", id, got)
			}
		}(i)
	}
	ready.Wait()
	close(start)
	done.Wait()
	if n := groups.Load(); n < 2 || n >= 96 {
		t.Fatalf("96 concurrent accounts used %d groups", n)
	}
}

func TestAuthorityCancellationBeforeHeadersDoesNotMarkGatewayDown(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { <-r.Context().Done() }))
	defer upstream.Close()
	var checks atomic.Int32
	h := AuthWithOptions("cancel-test", nil, AuthOptions{RecheckInterval: 10 * time.Millisecond, ValidateAccess: func(context.Context, string, *common.CustomClaims) error {
		if checks.Add(1) > 1 {
			return common.ErrSessionRevoked
		}
		return nil
	}})(proxy.New([]config.Upstream{{Prefix: "/api/v1/chats", Target: strings.TrimPrefix(upstream.URL, "http://")}}, nil, http.DefaultTransport))
	token, _ := common.GenAccessToken("cancel-test", common.TokenInfo{UserId: 7, UserType: "user", Roles: []string{"customer"}, ClientID: "customer"}, 60)
	r := httptest.NewRequest("GET", "/api/v1/chats/incoming-call", nil)
	r.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"code":40105`) {
		t.Fatalf("expected a user decision, got %d %s", w.Code, w.Body.String())
	}
}

func TestQueuedAccessStillChecksLiveAuthority(t *testing.T) {
	entered := make(chan struct{}, 2)
	release := make(chan struct{}, 2)
	authority := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		entered <- struct{}{}
		<-release
		_, _ = io.WriteString(w, `{"code":0}`)
	}))
	defer authority.Close()
	check := &SecurityClient{AuthURL: authority.URL, AccessSlots: make(chan struct{}, 1)}
	claims := &common.CustomClaims{UserType: "user"}
	done := make(chan error, 2)
	go func() { done <- check.ValidateAccess(context.Background(), "active", claims) }()
	<-entered
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := check.ValidateAccess(ctx, "cancelled", claims); err != common.ErrDependencyUnavailable {
		t.Fatalf("cancelled waiter: %v", err)
	}
	go func() { done <- check.ValidateAccess(context.Background(), "next", claims) }()
	release <- struct{}{}
	<-entered
	release <- struct{}{}
	for i := 0; i < 2; i++ {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
}

func TestConsumerAvailabilityCoversReadsWritesUploadsAndPublicPersonalization(t *testing.T) {
	token, _ := common.GenAccessToken("consumer-security-test", common.TokenInfo{UserId: 7, UserType: "user", Roles: []string{"customer"}, ClientID: "customer"}, 60)
	for _, surface := range []struct{ method, path string }{
		{"GET", "/api/v1/users/profile"}, {"PUT", "/api/v1/users/profile"}, {"GET", "/api/v1/bookings"},
		{"POST", "/api/v1/files/upload"}, {"GET", "/api/v1/bookings/1/receipt-files/2/download"},
		{"POST", "/api/v1/ai/sessions/1/messages"}, {"POST", "/api/v1/auth/im-token"}, {"GET", "/api/v1/products"},
	} {
		t.Run(surface.method+surface.path, func(t *testing.T) {
			calls, checks := 0, 0
			h := AuthWithOptions("consumer-security-test", []string{"/api/v1/products"}, AuthOptions{ValidateAccess: func(context.Context, string, *common.CustomClaims) error { checks++; return common.ErrSessionRevoked }})(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { calls++ }))
			req := httptest.NewRequest(surface.method, surface.path, nil)
			req.Header.Set("Authorization", "Bearer "+token)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, req)
			var body struct {
				Code int `json:"code"`
			}
			_ = json.Unmarshal(w.Body.Bytes(), &body)
			if calls != 0 || checks != 1 || body.Code != 40105 {
				t.Fatalf("revoked consumer reached %s checks=%d calls=%d code=%d", surface.path, checks, calls, body.Code)
			}
		})
	}
}

func TestGuestAndInternalServiceRequestsDoNotAcquireAConsumerIdentity(t *testing.T) {
	checks, calls := 0, 0
	h := AuthWithOptions("consumer-security-test", []string{"/api/v1/products"}, AuthOptions{ValidateAccess: func(context.Context, string, *common.CustomClaims) error { checks++; return common.ErrSessionRevoked }})(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		calls++
		if r.Header.Get("X-User-Id") == "77" {
			t.Fatal("untrusted identity forwarded")
		}
	}))
	guest := httptest.NewRequest("GET", "/api/v1/products", nil)
	guest.Header.Set("X-User-Id", "77")
	h.ServeHTTP(httptest.NewRecorder(), guest)
	service, _ := common.SignServiceToken("consumer-security-test", "order-service")
	req := httptest.NewRequest("POST", "/api/v1/admin/finance/settlements", nil)
	req.Header.Set("Authorization", "Bearer "+service)
	h.ServeHTTP(httptest.NewRecorder(), req)
	if checks != 0 || calls != 2 {
		t.Fatalf("guest/service boundary checks=%d calls=%d", checks, calls)
	}
}

func TestConsumerIntrospectionDistinguishesRevocationFromDependencyOutage(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		status     int
		want       error
	}{
		{"current", `{"code":0}`, 200, nil}, {"revoked", `{"code":40105}`, 200, common.ErrSessionRevoked},
		{"db unavailable", `{"code":50001}`, 200, common.ErrDependencyUnavailable},
		{"bad response", `<html>error</html>`, 502, common.ErrDependencyUnavailable},
		{"missing code", `{}`, 200, common.ErrDependencyUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			s := &SecurityClient{AuthURL: "http://auth.internal:8081", Client: &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				calls++
				return &http.Response{StatusCode: tc.status, Body: io.NopCloser(strings.NewReader(tc.body)), Header: make(http.Header)}, nil
			})}}
			err := s.ValidateAccess(context.Background(), "signed-consumer-token", &common.CustomClaims{UserType: "user"})
			if !errors.Is(err, tc.want) || calls != 1 {
				t.Fatalf("want=%v got=%v calls=%d", tc.want, err, calls)
			}
		})
	}
}

// The response is already streaming when authority changes. Cancellation must
// close the stream, never mix a JSON error envelope into the SSE protocol.
func TestEstablishedHumanStreamCancelsWithoutAppendingJSON(t *testing.T) {
	for _, mode := range []string{"ban", "dependency unavailable", "session revoked"} {
		t.Run(mode, func(t *testing.T) {
			var checks atomic.Int32
			options := AuthOptions{RecheckInterval: 10 * time.Millisecond, ValidateAccess: func(context.Context, string, *common.CustomClaims) error {
				if checks.Add(1) > 1 {
					if mode == "ban" {
						return common.ErrSessionRevoked
					}
					if mode == "dependency unavailable" {
						return common.ErrDependencyUnavailable
					}
				}
				return nil
			}}
			if mode == "session revoked" {
				var sessionChecks atomic.Int32
				options.SessionChecks = []func(context.Context, *common.CustomClaims) error{func(context.Context, *common.CustomClaims) error {
					if sessionChecks.Add(1) > 1 {
						return common.ErrSessionRevoked
					}
					return nil
				}}
			}
			h := AuthWithOptions("consumer-stream-test", nil, options)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "text/event-stream")
				_, _ = io.WriteString(w, "data: started\n\n")
				w.(http.Flusher).Flush()
				select {
				case <-r.Context().Done():
				case <-time.After(time.Second):
					t.Error("stream was not canceled")
				}
			}))
			token, _ := common.GenAccessToken("consumer-stream-test", common.TokenInfo{UserId: 7, UserType: "user", Roles: []string{"customer"}, ClientID: "customer"}, 60)
			req := httptest.NewRequest("POST", "/api/v1/ai/sessions/1/messages", nil)
			req.Header.Set("Authorization", "Bearer "+token)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, req)
			if w.Body.String() != "data: started\n\n" {
				t.Fatal("stream was polluted with a JSON error", w.Body.String())
			}
		})
	}
}

func TestStreamAuthorityTimeoutIsBounded(t *testing.T) {
	var checks atomic.Int32
	h := AuthWithOptions("consumer-stream-test", nil, AuthOptions{RecheckInterval: time.Millisecond, ValidateAccess: func(ctx context.Context, _ string, _ *common.CustomClaims) error {
		if checks.Add(1) == 1 {
			return nil
		}
		<-ctx.Done()
		return ctx.Err()
	}})(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(3 * time.Second):
			t.Error("authority lookup had no deadline")
		}
	}))
	token, _ := common.GenAccessToken("consumer-stream-test", common.TokenInfo{UserId: 7, UserType: "user", Roles: []string{"customer"}, ClientID: "customer"}, 60)
	req := httptest.NewRequest("GET", "/api/v1/users/export", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	start := time.Now()
	h.ServeHTTP(httptest.NewRecorder(), req)
	if time.Since(start) > 2500*time.Millisecond {
		t.Fatal("authority timeout exceeded two-second bound")
	}
}

func TestShortRequestsStopMonitoringAndInternalStreamsSkipIt(t *testing.T) {
	var checks atomic.Int32
	h := AuthWithOptions("consumer-stream-test", nil, AuthOptions{RecheckInterval: 30 * time.Millisecond, ValidateAccess: func(context.Context, string, *common.CustomClaims) error { checks.Add(1); return nil }})(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	token, _ := common.GenAccessToken("consumer-stream-test", common.TokenInfo{UserId: 7, UserType: "user", Roles: []string{"customer"}, ClientID: "customer"}, 60)
	req := httptest.NewRequest("GET", "/api/v1/users/profile", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	h.ServeHTTP(httptest.NewRecorder(), req)
	time.Sleep(60 * time.Millisecond)
	if checks.Load() != 1 {
		t.Fatal("finished request continued querying authority")
	}
	service, _ := common.SignServiceToken("consumer-stream-test", "order-service")
	req = httptest.NewRequest("POST", "/api/v1/admin/orders", nil)
	req.Header.Set("Authorization", "Bearer "+service)
	h.ServeHTTP(httptest.NewRecorder(), req)
	time.Sleep(60 * time.Millisecond)
	if checks.Load() != 1 {
		t.Fatal("internal service acquired human stream monitoring")
	}
}

func TestRealProxyClosesEstablishedSSEOnConsumerRevocation(t *testing.T) {
	var revoked atomic.Bool
	authority := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if revoked.Load() {
			_, _ = io.WriteString(w, `{"code":40105}`)
		} else {
			_, _ = io.WriteString(w, `{"code":0}`)
		}
	}))
	defer authority.Close()
	upstreamCanceled := make(chan struct{})
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "data: first\n\n")
		w.(http.Flusher).Flush()
		<-r.Context().Done()
		close(upstreamCanceled)
	}))
	defer upstream.Close()
	security := &SecurityClient{AuthURL: authority.URL}
	gateway := httptest.NewServer(AuthWithOptions("consumer-proxy-test", nil, AuthOptions{ValidateAccess: security.ValidateAccess, RecheckInterval: 10 * time.Millisecond})(proxy.New([]config.Upstream{{Prefix: "/api/v1/ai", Target: strings.TrimPrefix(upstream.URL, "http://")}}, nil, http.DefaultTransport)))
	defer gateway.Close()
	token, _ := common.GenAccessToken("consumer-proxy-test", common.TokenInfo{UserId: 7, UserType: "user", Roles: []string{"customer"}, ClientID: "customer"}, 60)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", gateway.URL+"/api/v1/ai/stream", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	first := make([]byte, len("data: first\n\n"))
	if _, err = io.ReadFull(res.Body, first); err != nil {
		t.Fatal("SSE did not begin", err)
	}
	revoked.Store(true)
	tail, readErr := io.ReadAll(res.Body)
	if readErr != nil && !errors.Is(readErr, io.ErrUnexpectedEOF) {
		t.Fatal("SSE ended for an unexpected reason", readErr)
	}
	if len(tail) != 0 || strings.Contains(string(first), "code") {
		t.Fatal("JSON error appended into an existing SSE stream")
	}
	select {
	case <-upstreamCanceled:
	case <-ctx.Done():
		t.Fatal("proxy left the upstream request running after revocation")
	}
	if ctx.Err() != nil {
		t.Fatal("stream only stopped at client timeout")
	}
}

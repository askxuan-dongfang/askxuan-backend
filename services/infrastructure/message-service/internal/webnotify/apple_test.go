package webnotify

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"database/sql"
	"encoding/json"
	"encoding/pem"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"
	"github.com/askxuan/common/mqoutbox"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

// Capture the statements submitted to the caller's transaction. Tests never
// connect to MySQL, APNs or a browser notification provider.
type notificationDB struct {
	sqlx.SqlConn
	queries   []string
	args      [][]any
	device    appleDevice
	lookupErr error
}

func (db *notificationDB) ExecCtx(_ context.Context, q string, args ...any) (sql.Result, error) {
	db.queries = append(db.queries, q)
	db.args = append(db.args, args)
	return nil, nil
}
func (db *notificationDB) QueryRowCtx(ctx context.Context, value any, q string, args ...any) error {
	_, _ = db.ExecCtx(ctx, q, args...)
	*value.(*appleDevice) = db.device
	return db.lookupErr
}

func TestIndependentChannels(t *testing.T) {
	for _, key := range []string{"APNS_KEY_FILE", "APNS_KEY_ID", "APNS_TEAM_ID", "WEB_PUSH_VAPID_PUBLIC_KEY", "WEB_PUSH_VAPID_PRIVATE_KEY", "WEB_PUSH_VAPID_SUBJECT"} {
		t.Setenv(key, "")
	}
	s, err := FromEnv(nil)
	if err != nil || s != nil {
		t.Fatal("unconfigured channels must stay inactive")
	}
	if s.QueueMessage(t.Context(), nil, "1", 1) != nil || s.QueueAnnouncement(t.Context(), nil, 1) != nil {
		t.Fatal("disabled push changed inbox behavior")
	}

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "fixture.p8")
	if err := os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("APNS_KEY_FILE", path)
	t.Setenv("APNS_KEY_ID", "fixture")
	t.Setenv("APNS_TEAM_ID", "fixture")
	s, err = FromEnv(nil)
	if err != nil || s == nil || s.apple == nil || s.PublicKey() != "" {
		t.Fatal("APNs-only configuration failed")
	}
	t.Setenv("WEB_PUSH_VAPID_SUBJECT", "incomplete")
	s, err = FromEnv(nil)
	if err == nil || s == nil || s.apple == nil {
		t.Fatal("invalid web settings disabled APNs")
	}

	private, public, err := webpush.GenerateVAPIDKeys()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("WEB_PUSH_VAPID_SUBJECT", "https://notify.example.invalid/")
	t.Setenv("WEB_PUSH_VAPID_PUBLIC_KEY", public)
	t.Setenv("WEB_PUSH_VAPID_PRIVATE_KEY", private)
	t.Setenv("APNS_KEY_FILE", "")
	s, err = FromEnv(nil)
	if err == nil || s == nil || s.apple != nil || s.PublicKey() != public {
		t.Fatal("invalid APNs settings disabled web notifications")
	}
}

func TestAppleOutboxRouting(t *testing.T) {
	s := &Service{apple: func(context.Context, string, string, string, string, any, time.Time) (bool, error) {
		t.Fatal("provider called inside transaction")
		return false, nil
	}}
	for recipient, identity := range map[string]string{"12": "u_12", "m_12": "m_12", "0": "", "u_12": "", "m_bad": ""} {
		db := &notificationDB{}
		if err := s.QueueMessage(t.Context(), db, recipient, 41); err != nil {
			t.Fatal(err)
		}
		if identity == "" {
			if len(db.queries) != 0 {
				t.Fatal("invalid recipient scheduled a job")
			}
			continue
		}
		if len(db.queries) != 1 || !strings.Contains(db.queries[0], "INSERT IGNORE") || !strings.Contains(db.queries[0], "'apns:message:'") ||
			!strings.Contains(db.queries[0], activeIOS) || !reflect.DeepEqual(db.args[0], []any{int64(41), int64(41), int64(41), identity}) {
			t.Fatalf("wrong outbox recipient %s", recipient)
		}
	}
	s.options.VAPIDPublicKey = "fixture"
	db := &notificationDB{}
	if err := s.QueueAnnouncement(t.Context(), db, 42); err != nil {
		t.Fatal(err)
	}
	if len(db.queries) != 2 || !strings.Contains(db.queries[1], "web_push_subscription") {
		t.Fatal("expected both delivery channels")
	}
	for _, term := range []string{"INSERT IGNORE", "'apns:announcement:'", "UNIX_TIMESTAMP(a.publish_time)", "a.target_audience='all' OR a.target_audience=d.client_type", "a.status='published'", activeIOS} {
		if !strings.Contains(db.queries[0], term) {
			t.Fatalf("missing announcement constraint %q", term)
		}
	}
}

func TestAppleDelivery(t *testing.T) {
	for _, tc := range []struct{ kind, owner, role, bundle string }{
		{"message", "u_15", "customer", "com.dongfang.customer"},
		{"announcement", "m_15", "master", "com.askxuan.master"},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			const published = "2026-12-01 12:00:00"
			db := &notificationDB{device: appleDevice{Role: tc.role, Bundle: tc.bundle, Token: "synthetic", Environment: "sandbox", Expires: 5000}}
			s := &Service{db: db}
			job := mqoutbox.Message{Exchange: "apns", EventType: tc.kind,
				Payload: `{"deviceId":1,"owner":"` + tc.owner + `","sourceId":2,"publishedAt":"` + published + `"}`}
			calls := 0
			s.apple = func(_ context.Context, token, bundle, environment, collapse string, data any, expires time.Time) (bool, error) {
				calls++
				if token != "synthetic" || bundle != tc.bundle || environment != "sandbox" || collapse != "askxuan-"+tc.kind || expires.Unix() != 5000 {
					t.Fatal("device route changed")
				}
				body, _ := json.Marshal(data)
				payload := data.(map[string]any)
				if len(payload) != 3 || payload["audience"] != tc.role || payload["kind"] != tc.kind || payload["aps"] == nil ||
					strings.Contains(string(body), token) || strings.Contains(string(body), tc.owner) {
					t.Fatal("lock-screen payload exposed identity or lacked routing")
				}
				return false, nil
			}
			if err := s.deliver(t.Context(), job); err != nil || calls != 1 {
				t.Fatalf("delivery failed: %v", err)
			}
			expected := []any{int64(2), int64(1), tc.owner}
			checks := []string{activeIOS, "d.chat_identity=?", "INTERVAL 1 HOUR"}
			if tc.kind == "announcement" {
				expected = append(expected, published)
				checks = append(checks, "a.target_audience=d.client_type", "a.publish_time=?", "a.status='published'")
			} else {
				checks = append(checks, "m.is_read=0", "m.user_id=IF(")
			}
			if !reflect.DeepEqual(db.args[0], expected) {
				t.Fatal("wrong delivery owner or source version")
			}
			for _, term := range checks {
				if !strings.Contains(db.queries[0], term) {
					t.Fatalf("missing delivery constraint %q", term)
				}
			}
			db.lookupErr = sqlx.ErrNotFound
			if err := s.deliver(t.Context(), job); err != nil || calls != 1 {
				t.Fatal("stale or read record retried")
			}
		})
	}
}

func TestAppleFailurePolicy(t *testing.T) {
	db := &notificationDB{device: appleDevice{Token: "synthetic"}}
	permanent := false
	s := &Service{db: db, apple: func(context.Context, string, string, string, string, any, time.Time) (bool, error) {
		return permanent, errors.New("provider failed at /device/synthetic")
	}}
	job := mqoutbox.Message{Exchange: "apns", EventType: "message", Payload: `{"deviceId":1,"owner":"u_7","sourceId":2}`}
	if err := s.deliver(t.Context(), job); err == nil || strings.Contains(err.Error(), "synthetic") || len(db.queries) != 1 {
		t.Fatal("temporary provider failure not retried safely")
	}
	permanent = true
	if err := s.deliver(t.Context(), job); err != nil || len(db.queries) != 3 || !strings.HasPrefix(db.queries[2], "UPDATE device_token") ||
		!reflect.DeepEqual(db.args[2], []any{int64(1), "u_7"}) {
		t.Fatal("permanent failure did not deactivate only this account's device")
	}
}

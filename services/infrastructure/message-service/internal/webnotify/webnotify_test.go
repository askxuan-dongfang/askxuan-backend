package webnotify

import (
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"io"
	"net/http"
	"strings"
	"testing"

	webpush "github.com/SherClockHolmes/webpush-go"
)

type providerFunc func(*http.Request) (*http.Response, error)

func (f providerFunc) Do(req *http.Request) (*http.Response, error) { return f(req) }

func TestChromiumStagingEndpoint(t *testing.T) {
	for _, endpoint := range []string{
		"https://jmt17.google.com/",
		"https://jmt17.google.com/fcm/send/",
		"https://jmt17.google.com/fcm/send/../unrelated",
		"https://jmt17.google.com.example.test/fcm/send/test",
	} {
		if validEndpoint(endpoint) {
			t.Errorf("accepted unrelated endpoint %s", endpoint)
		}
	}
	if !validEndpoint("https://jmt17.google.com/fcm/send/test:APA91bG-test_123") {
		t.Error("rejected Chromium staging endpoint")
	}
}

func TestProviderRequestUsesEncryptedNotification(t *testing.T) {
	private, public, err := webpush.GenerateVAPIDKeys()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("WEB_PUSH_VAPID_PRIVATE_KEY", private)
	t.Setenv("WEB_PUSH_VAPID_PUBLIC_KEY", public)
	const subject = "https://notify.example.test:8443/"
	t.Setenv("WEB_PUSH_VAPID_SUBJECT", subject)
	service, err := browserFromEnv(nil)
	if err != nil {
		t.Fatal(err)
	}
	if service.options.Subscriber != subject {
		t.Fatalf("expected HTTPS VAPID contact, got %q", service.options.Subscriber)
	}
	key, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	const endpoint = "https://fcm.googleapis.com/fcm/send/local-test"
	sub := webpush.Subscription{Endpoint: endpoint, Keys: webpush.Keys{
		P256dh: base64.RawURLEncoding.EncodeToString(key.PublicKey().Bytes()),
		Auth:   base64.RawURLEncoding.EncodeToString(make([]byte, 16)),
	}}
	calls := 0
	service.options.HTTPClient = providerFunc(func(req *http.Request) (*http.Response, error) {
		calls++
		if req.URL.String() != endpoint || req.Header.Get("Content-Encoding") != "aes128gcm" || req.Header.Get("Topic") != "askxuan-message" || !strings.HasPrefix(req.Header.Get("Authorization"), "vapid ") {
			t.Fatalf("invalid Web Push request: method=%s URL=%s", req.Method, req.URL)
		}
		body, err := io.ReadAll(req.Body)
		if err != nil || len(body) < 100 || strings.Contains(string(body), "audience") {
			t.Fatalf("expected encrypted payload, length=%d err=%v", len(body), err)
		}
		return &http.Response{StatusCode: http.StatusCreated, Body: io.NopCloser(strings.NewReader(""))}, nil
	})
	if err := service.send(context.Background(), 1, "7", "message", "customer", sub); err != nil || calls != 1 {
		t.Fatalf("provider call count %d: %v", calls, err)
	}
	for _, endpoint := range []string{"http://fcm.googleapis.com/fcm/send/a", "https://127.0.0.1/a", "https://fcm.googleapis.com.example.test/a", "https://fcm.googleapis.com@localhost/a"} {
		sub.Endpoint = endpoint
		if err := service.send(context.Background(), 1, "7", "message", "customer", sub); err == nil {
			t.Errorf("accepted untrusted endpoint %s", endpoint)
		}
	}
	if calls != 1 {
		t.Fatalf("disallowed endpoint caused a provider call")
	}
}

package handler

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestValidCallbackToken(t *testing.T) {
	req := httptest.NewRequest("POST", "/api/v1/media/callback/transcode", nil)
	token := strings.Repeat("t", 32)
	req.Header.Set("X-Media-Callback-Token", token)
	if !validCallbackToken(req, token) {
		t.Fatal("expected callback token to be accepted")
	}
	if validCallbackToken(req, strings.Repeat("z", 32)) || validCallbackToken(req, "") {
		t.Fatal("expected callback token to be rejected")
	}
	req.Header.Set("X-Media-Callback-Token", "short")
	if validCallbackToken(req, "short") {
		t.Fatal("accepted weak callback token")
	}
}

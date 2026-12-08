package medialink

import (
	"net/url"
	"testing"
	"time"
)

func TestGrantBindsAccountObjectMethodAndExpiry(t *testing.T) {
	now := time.Now()
	key := Key("fixture", "GET")
	u, _ := url.Parse(URL(key, "GET", 4, "user", "7", now))
	q := u.Query()
	if !Valid(key, "GET", 4, "user", "7", q, now) || Valid(key, "PUT", 4, "user", "7", q, now) || Valid(key, "GET", 5, "user", "7", q, now) || Valid(key, "GET", 4, "admin", "7", q, now) || Valid(key, "GET", 4, "user", "8", q, now) || Valid(key, "GET", 4, "user", "7", q, now.Add(6*time.Minute)) {
		t.Fatal("incorrect media grant scope")
	}
}

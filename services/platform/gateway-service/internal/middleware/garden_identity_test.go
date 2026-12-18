package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGardenLoginMethods(t *testing.T) {
	for _, name := range []string{"email/login", "google/start", "google/finish", "google/unlink"} {
		path := "/api/v1/auth/" + name
		for _, req := range []*http.Request{httptest.NewRequest("POST", path, nil), httptest.NewRequest("GET", path, nil), httptest.NewRequest("POST", path+"/other", nil)} {
			called := false
			h := Auth("local-test-only", nil)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { called = true }))
			h.ServeHTTP(httptest.NewRecorder(), req)
			if called != (req.Method == "POST" && req.URL.Path == path) {
				t.Fatal(req.Method, req.URL.Path, called)
			}
		}
	}
}

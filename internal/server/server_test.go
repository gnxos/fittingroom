package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func request(t *testing.T, host, origin, path string) *httptest.ResponseRecorder {
	t.Helper()
	s := &Server{Project: t.TempDir(), Version: "test", port: 8787}
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.Host = host
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	return rec
}

// get makes a local GET request against s, which must already have a port.
func get(t *testing.T, s *Server, path string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.Host = "127.0.0.1:8787"
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	return rec
}

func TestLocalRequestsAreServed(t *testing.T) {
	for _, host := range []string{"127.0.0.1:8787", "localhost:8787"} {
		if rec := request(t, host, "", "/"); rec.Code != http.StatusOK {
			t.Errorf("host %s: got %d, want 200", host, rec.Code)
		}
	}
	if rec := request(t, "127.0.0.1:8787", "http://127.0.0.1:8787", "/api/status"); rec.Code != http.StatusOK {
		t.Errorf("status with local origin: got %d, want 200", rec.Code)
	}
}

func TestForeignHostIsRefused(t *testing.T) {
	if rec := request(t, "evil.example:8787", "", "/api/status"); rec.Code != http.StatusForbidden {
		t.Errorf("foreign host: got %d, want 403", rec.Code)
	}
}

func TestForeignOriginIsRefused(t *testing.T) {
	if rec := request(t, "127.0.0.1:8787", "https://evil.example", "/api/status"); rec.Code != http.StatusForbidden {
		t.Errorf("foreign origin: got %d, want 403", rec.Code)
	}
}

func TestSecurityHeaders(t *testing.T) {
	rec := request(t, "127.0.0.1:8787", "", "/")
	if rec.Header().Get("Content-Security-Policy") == "" || rec.Header().Get("X-Content-Type-Options") != "nosniff" || !strings.Contains(rec.Header().Get("Content-Security-Policy"), "img-src 'self' data:") {
		t.Error("missing security headers")
	}
}

func TestFontIsServedFromTheBinary(t *testing.T) {
	s := &Server{Project: t.TempDir(), Version: "test", port: 8787}
	if rec := get(t, s, "/fonts/atkinson-400.woff2"); rec.Code != 200 || rec.Header().Get("Content-Type") != "font/woff2" || rec.Body.Len() < 1000 {
		t.Fatalf("font not served: %d %s", rec.Code, rec.Header().Get("Content-Type"))
	}
	for _, bad := range []string{"/fonts/missing.woff2", "/fonts/..%2Findex.html", "/fonts/.."} {
		if rec := get(t, s, bad); rec.Code == 200 {
			t.Errorf("%s must not be served", bad)
		}
	}
}

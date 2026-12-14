package httpedge

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestListenerRouteIsolation(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		h        http.Handler
		path     string
		code     int
		contains string
	}{
		{"public liveness", PublicHandler(), "/livez", 200, "alive"},
		{"private readiness", PrivateHandler(), "/readyz", 200, "http-ready"},
		{"private not public", PublicHandler(), "/readyz", 404, ""},
		{"no fictional financial route", PublicHandler(), "/v1/payments", 404, ""},
		{"login remains unmounted", PublicHandler(), "/v1/identity/login", 404, ""},
		{"session remains unmounted", PublicHandler(), "/v1/identity/session", 404, ""},
		{"csrf remains unmounted", PublicHandler(), "/v1/identity/csrf", 404, ""},
		{"logout remains unmounted", PublicHandler(), "/v1/identity/logout", 404, ""},
		{"login not on private listener", PrivateHandler(), "/v1/identity/login", 404, ""},
		{"session not on private listener", PrivateHandler(), "/v1/identity/session", 404, ""},
		{"csrf not on private listener", PrivateHandler(), "/v1/identity/csrf", 404, ""},
		{"logout not on private listener", PrivateHandler(), "/v1/identity/logout", 404, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			recorder := httptest.NewRecorder()
			tc.h.ServeHTTP(recorder, req)
			if recorder.Code != tc.code {
				t.Fatalf("status=%d want=%d", recorder.Code, tc.code)
			}
			if tc.contains != "" && !strings.Contains(recorder.Body.String(), tc.contains) {
				t.Fatalf("body=%s does not contain %s", recorder.Body.String(), tc.contains)
			}
		})
	}
}

// TestIdentitySessionCandidateMethodsRemainUnmounted checks the intended
// HTTP methods, not just GET. A future accidental POST login/logout mount
// would otherwise evade a GET-only 404 regression test.
func TestIdentitySessionCandidateMethodsRemainUnmounted(t *testing.T) {
	paths := []struct {
		method string
		path   string
	}{
		{http.MethodPost, "/v1/identity/login"},
		{http.MethodGet, "/v1/identity/session"},
		{http.MethodGet, "/v1/identity/csrf"},
		{http.MethodPost, "/v1/identity/logout"},
		// No passkey self-enrollment before a reviewed independent binding
		// authority, durable WebAuthn ceremony and RP/origin verification.
		{http.MethodPost, "/v1/identity/passkeys/register/begin"},
		{http.MethodPost, "/v1/identity/passkeys/register/finish"},
		// The bounded possession candidate must remain unmounted too.
		{http.MethodPost, "/v1/identity/passkeys/activate/begin"},
		{http.MethodPost, "/v1/identity/passkeys/activate/finish"},
		{http.MethodPost, "/v1/identity/passkeys/authenticate/begin"},
		{http.MethodPost, "/v1/identity/passkeys/authenticate/finish"},
	}
	for _, listener := range []struct {
		name string
		h    http.Handler
	}{
		{"public", PublicHandler()},
		{"private", PrivateHandler()},
	} {
		for _, target := range paths {
			t.Run(listener.name+" "+target.method+" "+target.path, func(t *testing.T) {
				req := httptest.NewRequest(target.method, target.path, nil)
				out := httptest.NewRecorder()
				listener.h.ServeHTTP(out, req)
				if out.Code != http.StatusNotFound {
					t.Fatalf("unapproved Identity route was mounted: %s %s (%d)", target.method, target.path, out.Code)
				}
			})
		}
	}
}

func TestHealthResponseContract(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		handler http.Handler
		path    string
		status  string
	}{
		{"public liveness", PublicHandler(), "/livez", "alive"},
		{"private liveness", PrivateHandler(), "/livez", "alive"},
		{"private readiness", PrivateHandler(), "/readyz", "http-ready"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			out := httptest.NewRecorder()
			tc.handler.ServeHTTP(out, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if out.Code != http.StatusOK {
				t.Fatalf("status=%d want=%d", out.Code, http.StatusOK)
			}
			if got := out.Header().Get("Content-Type"); got != "application/json" {
				t.Errorf("Content-Type=%q", got)
			}
			if got := out.Header().Get("Cache-Control"); got != "no-store" {
				t.Errorf("Cache-Control=%q", got)
			}
			var body map[string]string
			if err := json.Unmarshal(out.Body.Bytes(), &body); err != nil {
				t.Fatalf("invalid JSON: %v", err)
			}
			if len(body) != 1 || body["status"] != tc.status {
				t.Errorf("body=%v want status=%q only", body, tc.status)
			}
		})
	}
}

func TestHealthMethodContract(t *testing.T) {
	t.Parallel()
	for _, listener := range []struct {
		name    string
		handler http.Handler
		private bool
	}{
		{"public", PublicHandler(), false}, {"private", PrivateHandler(), true},
	} {
		t.Run(listener.name, func(t *testing.T) {
			t.Parallel()
			server := httptest.NewServer(listener.handler)
			defer server.Close()
			client := server.Client()
			client.Timeout = 5 * time.Second
			for _, path := range []string{"/livez", "/readyz"} {
				for _, method := range []string{http.MethodHead, http.MethodPost, http.MethodPut, http.MethodDelete} {
					t.Run(method+" "+path, func(t *testing.T) {
						want := http.StatusMethodNotAllowed
						if method == http.MethodHead {
							want = http.StatusOK
						}
						if path == "/readyz" && !listener.private {
							want = http.StatusNotFound
						}
						req, err := http.NewRequest(method, server.URL+path, nil)
						if err != nil {
							t.Fatal(err)
						}
						resp, err := client.Do(req)
						if err != nil {
							t.Fatal(err)
						}
						defer func() {
							if err := resp.Body.Close(); err != nil {
								t.Errorf("close response body: %v", err)
							}
						}()
						if resp.StatusCode != want {
							t.Errorf("status=%d want=%d", resp.StatusCode, want)
						}
						if method == http.MethodHead {
							body, err := io.ReadAll(resp.Body)
							if err != nil {
								t.Fatal(err)
							}
							if len(body) != 0 {
								t.Errorf("HEAD body=%q want empty", body)
							}
							if want == http.StatusOK {
								if got := resp.Header.Get("Content-Type"); got != "application/json" {
									t.Errorf("Content-Type=%q", got)
								}
								if got := resp.Header.Get("Cache-Control"); got != "no-store" {
									t.Errorf("Cache-Control=%q", got)
								}
							}
						}
					})
				}
			}
		})
	}
}

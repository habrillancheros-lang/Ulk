package dashboard

import (
	"net/http/httptest"
	"testing"
)

// TestSameOriginGuard covers the CSRF / DNS-rebinding defense on /api/action.
// The dashboard binds to 127.0.0.1, but a malicious browser page can still POST
// to the loopback port (CSRF) and a rebound hostname can bypass the bind (DNS
// rebinding). The guard must accept only loopback Host + loopback-or-absent
// Origin.
func TestSameOriginGuard(t *testing.T) {
	const port = 4711

	cases := []struct {
		name   string
		host   string
		origin string
		want   bool
	}{
		{"loopback host, no origin (curl/local script)", "127.0.0.1:4711", "", true},
		{"localhost host, no origin", "localhost:4711", "", true},
		{"loopback host + matching loopback origin", "127.0.0.1:4711", "http://127.0.0.1:4711", true},
		{"localhost host + matching localhost origin", "localhost:4711", "http://localhost:4711", true},
		{"loopback host + cross-origin (CSRF)", "127.0.0.1:4711", "http://evil.example", false},
		{"loopback host + https loopback origin mismatch", "127.0.0.1:4711", "https://127.0.0.1:4711", false},
		{"loopback host + wrong port origin", "127.0.0.1:4711", "http://127.0.0.1:9999", false},
		{"rebound host (DNS rebinding)", "evil.example:4711", "http://evil.example:4711", false},
		{"rebound host, no origin", "attacker.test:4711", "", false},
		{"bare loopback host without port", "127.0.0.1", "", false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest("POST", "/api/action", nil)
			r.Host = tc.host
			if tc.origin != "" {
				r.Header.Set("Origin", tc.origin)
			}
			if got := sameOriginGuard(r, port); got != tc.want {
				t.Fatalf("sameOriginGuard(host=%q, origin=%q) = %v, want %v",
					tc.host, tc.origin, got, tc.want)
			}
		})
	}
}

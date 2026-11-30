package httpserver

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestParseInboxMessageID(t *testing.T) {
	cases := []struct {
		name   string
		path   string
		pathID string
		want   int64
		ok     bool
	}{
		{"path value set", "/api/v1/email/inbox/42/read", "42", 42, true},
		{"fallback read path", "/api/v1/email/inbox/17/read", "", 17, true},
		{"fallback get/delete path", "/api/v1/email/inbox/99", "", 99, true},
		{"invalid non-numeric", "/api/v1/email/inbox/abc/read", "abc", 0, false},
		{"zero rejected", "/api/v1/email/inbox/0/read", "0", 0, false},
		{"negative rejected", "/api/v1/email/inbox/-5/read", "-5", 0, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, tc.path, nil)
			if tc.pathID != "" {
				req.SetPathValue("id", tc.pathID)
			}
			got, ok := parseInboxMessageID(req)
			if ok != tc.ok || got != tc.want {
				t.Fatalf("parseInboxMessageID(%q, pathID=%q) = (%d, %v), want (%d, %v)", tc.path, tc.pathID, got, ok, tc.want, tc.ok)
			}
		})
	}
}

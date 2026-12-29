package httpserver

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/friskipradana/panel-desktop-ui/internal/config"
)

func TestDbxMCPProxyAuthAndForwarding(t *testing.T) {
	t.Setenv("PANEL_DBX_MCP_TOKEN", "test-static-mcp-secret")

	var gotAuth, gotCookie, gotPath, gotQuery string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotCookie = r.Header.Get("Cookie")
		gotPath = r.URL.Path
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","result":{"ok":true}}`))
	}))
	defer upstream.Close()

	s := &Server{cfg: config.Config{EncryptionKey: "0123456789abcdef0123456789abcdef"}}
	handler := s.newDbxMCPHandler(func() string { return upstream.URL }, false)

	// 1. OPTIONS preflight returns 204 with CORS headers
	optReq := httptest.NewRequest(http.MethodOptions, "/dbx/mcp", nil)
	optRec := httptest.NewRecorder()
	handler.ServeHTTP(optRec, optReq)
	if optRec.Code != http.StatusNoContent {
		t.Fatalf("expected 204 on OPTIONS, got %d", optRec.Code)
	}
	if !strings.Contains(optRec.Header().Get("Access-Control-Allow-Headers"), "Mcp-Session-Id") {
		t.Fatalf("missing Mcp-Session-Id in CORS allow headers: %q", optRec.Header().Get("Access-Control-Allow-Headers"))
	}

	// 2. Unauthenticated request returns 401
	unauthReq := httptest.NewRequest(http.MethodPost, "/dbx/mcp", strings.NewReader(`{}`))
	unauthRec := httptest.NewRecorder()
	handler.ServeHTTP(unauthRec, unauthReq)
	if unauthRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without auth, got %d", unauthRec.Code)
	}

	// 3. Valid PANEL_DBX_MCP_TOKEN via Authorization Bearer forwards with internal token & strips Cookie
	authReq := httptest.NewRequest(http.MethodPost, "/dbx/mcp?foo=bar", strings.NewReader(`{"method":"tools/list"}`))
	authReq.Header.Set("Authorization", "Bearer test-static-mcp-secret")
	authReq.Header.Set("Cookie", "reneo_session=secret-cookie")
	authRec := httptest.NewRecorder()
	handler.ServeHTTP(authRec, authReq)
	if authRec.Code != http.StatusOK {
		body, _ := io.ReadAll(authRec.Body)
		t.Fatalf("expected 200 with valid Bearer token, got %d: %s", authRec.Code, body)
	}
	if gotAuth != "Bearer "+s.dbxMcpToken() {
		t.Fatalf("expected upstream internal Bearer token, got %q", gotAuth)
	}
	if gotCookie != "" {
		t.Fatalf("expected client Cookie stripped upstream, got %q", gotCookie)
	}
	if gotPath != "/dbx/mcp" || gotQuery != "foo=bar" {
		t.Fatalf("unexpected upstream path/query: %q %q", gotPath, gotQuery)
	}

	// 4. Valid PANEL_DBX_MCP_TOKEN via ?token= strips token query param upstream
	qReq := httptest.NewRequest(http.MethodPost, "/dbx/mcp?token=test-static-mcp-secret&foo=baz", strings.NewReader(`{}`))
	qRec := httptest.NewRecorder()
	handler.ServeHTTP(qRec, qReq)
	if qRec.Code != http.StatusOK {
		t.Fatalf("expected 200 with valid ?token=, got %d", qRec.Code)
	}
	if gotQuery != "foo=baz" {
		t.Fatalf("expected token query param stripped, got %q", gotQuery)
	}
}

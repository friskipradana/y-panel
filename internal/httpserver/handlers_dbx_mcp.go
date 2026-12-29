package httpserver

import (
	"crypto/subtle"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"path"
	"strconv"
	"strings"

	"github.com/friskipradana/panel-desktop-ui/internal/auth"
)

// handleDbxMCP proxies DBX's native Streamable HTTP MCP endpoint (/dbx/mcp)
// behind Reneo authentication: superadmin API token (ypat_...), PANEL_DBX_MCP_TOKEN,
// or an active superadmin browser session.
func (s *Server) handleDbxMCP(w http.ResponseWriter, r *http.Request) {
	base := "http://" + net.JoinHostPort("127.0.0.1", strconv.Itoa(dbxPort()))
	s.newDbxMCPHandler(func() string { return base }, true).ServeHTTP(w, r)
}

func (s *Server) authorizeDbxMCP(r *http.Request) (status int, msg string) {
	candidates := make([]string, 0, 3)
	if authHeader := strings.TrimSpace(r.Header.Get("Authorization")); len(authHeader) > 7 && strings.EqualFold(authHeader[:7], "Bearer ") {
		candidates = append(candidates, strings.TrimSpace(authHeader[7:]))
	}
	if qToken := strings.TrimSpace(r.URL.Query().Get("token")); qToken != "" {
		candidates = append(candidates, qToken)
	}
	if qKey := strings.TrimSpace(r.URL.Query().Get("key")); qKey != "" {
		candidates = append(candidates, qKey)
	}

	staticToken := strings.TrimSpace(os.Getenv("PANEL_DBX_MCP_TOKEN"))
	for _, token := range candidates {
		if token == "" {
			continue
		}
		if staticToken != "" && subtle.ConstantTimeCompare([]byte(token), []byte(staticToken)) == 1 {
			return http.StatusOK, ""
		}
		if strings.HasPrefix(token, "ypat_") && s.database != nil {
			u, _, ok := s.database.GetAPITokenUser(hashAPIToken(token))
			if ok && u != nil {
				if auth.HasRole(u.Role, auth.SuperadminRole) {
					return http.StatusOK, ""
				}
				return http.StatusForbidden, "DBX MCP hanya tersedia untuk superadmin"
			}
		}
	}

	// Fallback: active superadmin panel session cookie
	if u := s.currentUserRecord(r); u != nil && auth.HasRole(u.Role, auth.SuperadminRole) {
		return http.StatusOK, ""
	}

	return http.StatusUnauthorized, "unauthorized: gunakan Bearer API token superadmin (ypat_...), ?token=..., atau PANEL_DBX_MCP_TOKEN"
}

func (s *Server) newDbxMCPHandler(baseURL func() string, ensure bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, Accept, X-Requested-With, Mcp-Session-Id")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		if status, msg := s.authorizeDbxMCP(r); status != http.StatusOK {
			s.writeJSON(w, status, jsonResponse{"error": msg})
			return
		}

		if ensure && !dbxReachable() {
			if err := s.ensureDbx(r.Context()); err != nil {
				s.writeJSON(w, http.StatusBadGateway, jsonResponse{"error": "DBX could not be started: " + err.Error()})
				return
			}
		}

		target, err := url.Parse(baseURL())
		if err != nil {
			s.writeJSON(w, http.StatusBadGateway, jsonResponse{"error": "invalid DBX upstream URL"})
			return
		}

		cleanPath := path.Clean(r.URL.Path)
		if !strings.HasPrefix(cleanPath, "/dbx/mcp") {
			s.writeJSON(w, http.StatusNotFound, jsonResponse{"error": "not found"})
			return
		}
		if strings.HasSuffix(r.URL.Path, "/") && !strings.HasSuffix(cleanPath, "/") {
			cleanPath += "/"
		}

		mcpToken := s.dbxMcpToken()
		proxy := &httputil.ReverseProxy{
			Rewrite: func(pr *httputil.ProxyRequest) {
				pr.Out.URL.Scheme = target.Scheme
				pr.Out.URL.Host = target.Host
				pr.Out.Host = target.Host
				pr.Out.URL.Path = cleanPath
				pr.Out.URL.RawPath = ""

				// Strip client auth query params before forwarding upstream.
				q := pr.In.URL.Query()
				q.Del("token")
				q.Del("key")
				pr.Out.URL.RawQuery = q.Encode()

				pr.SetXForwarded()
				pr.Out.Header.Del("Cookie")
				pr.Out.Header.Del("Authorization")
				pr.Out.Header.Set("Authorization", "Bearer "+mcpToken)
			},
			FlushInterval: -1,
			ErrorHandler: func(rw http.ResponseWriter, _ *http.Request, _ error) {
				s.writeJSON(rw, http.StatusBadGateway, jsonResponse{"error": "DBX MCP endpoint could not be reached"})
			},
		}
		proxy.ServeHTTP(w, r)
	})
}

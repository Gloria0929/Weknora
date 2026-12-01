package handler

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Tencent/WeKnora/internal/application/service"
	"github.com/Tencent/WeKnora/internal/sandbox"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/require"
)

func previewBaseFor(t *testing.T, envValue, origin, host string) (string, error) {
	t.Helper()
	t.Setenv("WEKNORA_PREVIEW_BASE_URL", envValue)
	request := httptest.NewRequest("POST", "http://app/api/v1/sessions/x/programming/web-preview", nil)
	request.Host = host
	if origin != "" {
		request.Header.Set("Origin", origin)
	}
	base, err := previewPublicBase(request)
	if err != nil {
		return "", err
	}
	return base.String(), nil
}

type webPreviewRecoveryManager struct {
	sandbox.Manager
	status    int
	onRequest func(*http.Request) *http.Response
}

func (m *webPreviewRecoveryManager) Resolve(context.Context, uint64, string) (sandbox.Manager, error) {
	return m, nil
}
func (m *webPreviewRecoveryManager) BoundSandboxID(context.Context, string) (string, bool) {
	return "preview-sandbox", true
}
func (m *webPreviewRecoveryManager) SessionWorkspaceLayout(context.Context, string) (sandbox.WorkspaceLayout, error) {
	return sandbox.WorkspaceLayout{Root: "/workspace"}, nil
}
func (m *webPreviewRecoveryManager) ExecShellCommandWithOptions(context.Context, string, string, sandbox.ShellExecOptions) (*sandbox.ExecuteResult, error) {
	return &sandbox.ExecuteResult{Stdout: `{"status":"ready","port":5173,"relay_port":45678,"secret":"` + strings.Repeat("a", 64) + `"}`}, nil
}
func (m *webPreviewRecoveryManager) RoundTripSessionPreview(_ context.Context, _, _ string, _ int, request *http.Request) (*http.Response, error) {
	if m.onRequest != nil {
		return m.onRequest(request), nil
	}
	return &http.Response{StatusCode: m.status, Header: http.Header{"Content-Type": {"text/html"}}, Body: io.NopCloser(strings.NewReader("<html>project</html>"))}, nil
}

type previewAuthTokenRepo struct{ interfaces.AuthTokenRepository }

func (*previewAuthTokenRepo) CreateToken(context.Context, *types.AuthToken) error { return nil }

func TestWebPreviewPreservesProjectAuthAndFiltersPlatformCredentials(t *testing.T) {
	projectToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": "project-user", "tenant_id": 1, "type": "access", "exp": time.Now().Add(time.Hour).Unix(),
	}).SignedString([]byte("independent-project-signing-key"))
	require.NoError(t, err)
	users := service.NewUserService(nil, nil, &previewAuthTokenRepo{}, nil, nil, nil)
	access, refresh, err := users.GenerateTokens(t.Context(), &types.User{ID: "platform-user", TenantID: 1})
	require.NoError(t, err)
	for _, tc := range []struct {
		name string
		auth []string
		want string
	}{
		{"project bearer", []string{"Bearer " + projectToken}, "Bearer " + projectToken},
		{"project basic", []string{"Basic cHJvamVjdDp0ZXN0"}, "Basic cHJvamVjdDp0ZXN0"},
		{"opaque bearer", []string{"Bearer project-session-token"}, "Bearer project-session-token"},
		{"combined credentials", []string{"Basic cHJvamVjdDp0ZXN0, Bearer " + access}, ""},
		{"platform access", []string{"Bearer " + access}, ""},
		{"platform refresh", []string{"bearer " + refresh}, ""},
		{"platform token in second header", []string{"Bearer " + projectToken, "Bearer " + access}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := &webPreviewRecoveryManager{status: 200}
			m.onRequest = func(request *http.Request) *http.Response {
				require.True(t, request.Header.Get("Authorization") == tc.want, "only the project's authentication may reach its backend")
				for _, name := range []string{"X-API-Key", "X-Tenant-ID", "X-Embed-Session", "X-External-User-Token", sandbox.InboundTokenHeader} {
					require.Empty(t, request.Header.Get(name), "platform header %s leaked", name)
				}
				require.Equal(t, strings.Repeat("a", 64), request.Header.Get("X-WeKnora-Preview-Relay"))
				status := http.StatusUnauthorized
				if request.Header.Get("Authorization") != "" {
					status = http.StatusOK
				}
				return &http.Response{StatusCode: status, Header: make(http.Header), Body: http.NoBody}
			}
			h := NewProgrammingHandler(programmingGitSession{}, service.NewPinnedSessionSandbox(programmingGitPin{}, m, nil, nil))
			router := gin.New()
			router.Use(h.WebPreviewMiddleware(nil))
			token := strings.Repeat("b", 32)
			host := "wkpreview-" + token + ".localhost:8080"
			require.NoError(t, h.previewLeases.put(t.Context(), token, previewLease{UserID: "user", TenantID: 1, SessionID: "git-test", SandboxID: "preview-sandbox", Port: 5173, RelayPort: 45678, Secret: strings.Repeat("a", 64), Host: host, AppOrigin: "http://localhost:5173"}))
			request := httptest.NewRequest("GET", "http://"+host+"/api/auth/me", nil)
			for _, value := range tc.auth {
				request.Header.Add("Authorization", value)
			}
			for _, name := range []string{"X-API-Key", "X-Tenant-ID", "X-Embed-Session", "X-External-User-Token", sandbox.InboundTokenHeader} {
				request.Header.Set(name, "platform-credential")
			}
			request.Header.Set("X-WeKnora-Preview-Relay", "untrusted-client-value")
			ctx, cancel := context.WithCancel(request.Context())
			defer cancel()
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request.WithContext(ctx))
			if tc.want == "" {
				require.Equal(t, http.StatusUnauthorized, response.Code)
			} else {
				require.Equal(t, http.StatusOK, response.Code)
			}
		})
	}
}

func TestWebPreviewRenewsIframeURLAfterUpstreamGatewayFailure(t *testing.T) {
	t.Setenv("WEKNORA_PREVIEW_BASE_URL", "")
	for _, status := range []int{200, 400, 500, 502, 503, 504} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			m := &webPreviewRecoveryManager{status: status}
			h := NewProgrammingHandler(programmingGitSession{}, service.NewPinnedSessionSandbox(programmingGitPin{}, m, nil, nil))
			router := gin.New()
			router.Use(h.WebPreviewMiddleware(nil))
			router.POST("/sessions/:session_id/web-preview", h.DiscoverWebPreview)
			token := strings.Repeat("b", 32)
			host := "wkpreview-" + token + ".localhost:8080"
			lease := previewLease{UserID: "user", TenantID: 1, SessionID: "git-test", SandboxID: "preview-sandbox", Port: 5173, RelayPort: 45678, Secret: strings.Repeat("a", 64), Host: host, AppOrigin: "http://localhost:5173"}
			require.NoError(t, h.previewLeases.put(context.Background(), token, lease))
			// A failed JS module load can leave the document blank even when
			// subsequent discovery finds the frontend's HTML responding again.
			pageRequest := httptest.NewRequest("GET", "http://"+host+"/src/main.js", nil)
			pageCtx, cancel := context.WithCancel(pageRequest.Context())
			defer cancel()
			pageResponse := httptest.NewRecorder()
			router.ServeHTTP(pageResponse, pageRequest.WithContext(pageCtx))
			require.Equal(t, status, pageResponse.Code, "preserve the project's response status")
			m.status = 200
			request := httptest.NewRequest("POST", "http://localhost:8080/sessions/git-test/web-preview", strings.NewReader(`{"preview_id":"`+token+`"}`))
			request.Header.Set("Origin", "http://localhost:5173")
			request.Header.Set("Content-Type", "application/json")
			ctx := context.WithValue(request.Context(), types.UserIDContextKey, "user")
			ctx = context.WithValue(ctx, types.TenantIDContextKey, uint64(1))
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request.WithContext(ctx))
			require.Equal(t, 200, response.Code)
			var result struct {
				Data struct {
					Status string `json:"status"`
					ID     string `json:"preview_id"`
					URL    string `json:"url"`
				} `json:"data"`
			}
			require.NoError(t, json.Unmarshal(response.Body.Bytes(), &result))
			require.Equal(t, "ready", result.Data.Status)
			if status == 502 || status == 503 || status == 504 {
				require.NotEqual(t, token, result.Data.ID, "the iframe must navigate again after a gateway failure")
				require.NotContains(t, result.Data.URL, token)
			} else {
				require.Equal(t, token, result.Data.ID, "normal responses and project compilation errors keep the current frame")
			}
		})
	}
}

func TestWebPreviewBrowserProbeRestrictsCORSAndDoesNotExposeSecrets(t *testing.T) {
	m := &webPreviewRecoveryManager{status: 200}
	h := NewProgrammingHandler(programmingGitSession{}, service.NewPinnedSessionSandbox(programmingGitPin{}, m, nil, nil))
	router := gin.New()
	router.Use(h.WebPreviewMiddleware(nil))
	token := strings.Repeat("b", 32)
	host := "wkpreview-" + token + ".localhost:8080"
	lease := previewLease{UserID: "user", TenantID: 1, SessionID: "git-test", SandboxID: "preview-sandbox", Port: 5173, RelayPort: 45678, Secret: strings.Repeat("a", 64), Host: host, AppOrigin: "http://localhost:5173"}
	require.NoError(t, h.previewLeases.put(context.Background(), token, lease))
	for _, origin := range []string{lease.AppOrigin, "http://other.example"} {
		r := httptest.NewRequest("GET", "http://"+host+"/.weknora/preview-health", nil)
		r.Header.Set("Origin", origin)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, r)
		if origin == lease.AppOrigin {
			require.Equal(t, 200, w.Code)
			require.Equal(t, origin, w.Header().Get("Access-Control-Allow-Origin"))
			require.Contains(t, w.Body.String(), "ready")
		} else {
			require.Equal(t, 403, w.Code)
			require.Empty(t, w.Header().Get("Access-Control-Allow-Origin"))
		}
		require.NotContains(t, w.Body.String(), lease.Secret)
	}
}

func TestWebPreviewAllowsSameOriginNestedFrames(t *testing.T) {
	m := &webPreviewRecoveryManager{status: http.StatusOK}
	h := NewProgrammingHandler(programmingGitSession{}, service.NewPinnedSessionSandbox(programmingGitPin{}, m, nil, nil))
	router := gin.New()
	router.Use(h.WebPreviewMiddleware(nil))
	token := strings.Repeat("b", 32)
	host := "wkpreview-" + token + ".localhost:8080"
	lease := previewLease{UserID: "user", TenantID: 1, SessionID: "git-test", SandboxID: "preview-sandbox", Port: 8080, RelayPort: 45678, Secret: strings.Repeat("a", 64), Host: host, AppOrigin: "http://localhost:5173"}
	require.NoError(t, h.previewLeases.put(context.Background(), token, lease))
	for _, path := range []string{"/", "/code-server/", "/vnc/index.html"} {
		t.Run(path, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			response := httptest.NewRecorder()
			router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "http://"+host+path, nil).WithContext(ctx))
			require.Equal(t, http.StatusOK, response.Code)
			// Nested frames have both the application and the preview itself
			// as ancestors. Keep every other origin excluded and retain sandboxing.
			require.Equal(t, "frame-ancestors 'self' "+lease.AppOrigin+"; sandbox allow-scripts allow-same-origin allow-forms allow-downloads", response.Header().Get("Content-Security-Policy"))
		})
	}
}

// The hostname must come from the origin (the address the browser used) and the
// port from this request (the listener that serves the relay). Swapping them
// breaks one of the two cases below.
func TestPreviewPublicBaseFollowsOriginAddress(t *testing.T) {
	cases := []struct {
		name, origin, host, want string
	}{
		{"dev app on another port", "http://localhost:5173", "localhost:8080", "http://localhost:8080"},
		// A colleague's browser loads the page from this machine, but the dev
		// server proxies /api and rewrites Host to localhost. Taking the name from
		// the request would hand them *.localhost — their own loopback.
		{"lan browser behind a dev proxy", "http://192.168.3.178:5173", "localhost:8080", "http://192-168-3-178.nip.io:8080"},
		{"loopback ip", "http://127.0.0.1:5173", "127.0.0.1:8080", "http://localhost:8080"},
		{"same origin", "http://192.168.3.178:8080", "192.168.3.178:8080", "http://192-168-3-178.nip.io:8080"},
		{"default port", "http://10.0.0.5", "10.0.0.5", "http://10-0-0-5.nip.io:80"},
		{"tls address", "https://192.168.3.178", "192.168.3.178", "https://192-168-3-178.nip.io:443"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := previewBaseFor(t, "", tc.origin, tc.host)
			if err != nil {
				t.Fatalf("previewPublicBase(origin %q, host %q) = %v", tc.origin, tc.host, err)
			}
			if got != tc.want {
				t.Fatalf("base = %q, want %q", got, tc.want)
			}
		})
	}
}

// A named host owns DNS we do not control, so it still needs the variable.
func TestPreviewPublicBaseRequiresDomainForNamedOrigin(t *testing.T) {
	cases := []struct{ origin, host string }{
		{"http://weknora.example.com", "weknora.example.com:8080"},
		{"", "192.168.3.178:8080"},
		{"null", "192.168.3.178:8080"},
	}
	for _, tc := range cases {
		if got, err := previewBaseFor(t, "", tc.origin, tc.host); err == nil {
			t.Fatalf("origin %q host %q must not resolve a preview base, got %q", tc.origin, tc.host, got)
		}
	}
}

// An explicit base always wins, so a deployment behind wildcard DNS can pin it.
func TestPreviewPublicBasePrefersConfiguredBase(t *testing.T) {
	got, err := previewBaseFor(t, "https://preview.example.com", "http://192.168.3.178:5173", "192.168.3.178:8080")
	if err != nil || got != "https://preview.example.com" {
		t.Fatalf("configured base ignored: %q, %v", got, err)
	}
	// A base carrying a path, query or credentials is not a host to route.
	for _, bad := range []string{"preview.example.com", "https://preview.example.com/x", "https://u@preview.example.com", "https://preview.example.com/?a=1"} {
		if got, err := previewBaseFor(t, bad, "http://192.168.3.178:5173", "192.168.3.178:8080"); err == nil {
			t.Fatalf("base %q must be rejected, got %q", bad, got)
		}
	}
}

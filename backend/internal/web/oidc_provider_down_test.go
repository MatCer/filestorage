package web

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/gtsteffaniak/filebrowser/backend/pkg/settings"
)

func TestOidcLoginRecoversWhenProviderComesUpLate(t *testing.T) {
	setupTestEnv(t)
	oldMethods := settings.Config.Auth.Methods
	t.Cleanup(func() { settings.Config.Auth.Methods = oldMethods })

	var up atomic.Bool
	var provider *httptest.Server
	provider = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if !up.Load() {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"issuer":%q,"authorization_endpoint":%q,"token_endpoint":%q,"jwks_uri":%q}`,
			provider.URL, provider.URL+"/authorize", provider.URL+"/token", provider.URL+"/jwks")
	}))
	t.Cleanup(provider.Close)
	settings.Config.Auth.Methods.OidcAuth = settings.OidcConfig{
		AuthCommon: settings.AuthCommon{Enabled: true},
		ClientID:   "files",
		IssuerUrl:  provider.URL,
	}

	login := func() *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		wrapHandler(oidcLoginHandler)(w, httptest.NewRequest(http.MethodGet, "/auth/oidc/login", http.NoBody))
		return w
	}
	if w := login(); w.Code != http.StatusServiceUnavailable {
		t.Fatalf("provider down = %d, want 503: %s", w.Code, w.Body)
	}
	up.Store(true)
	w := login()
	if w.Code != http.StatusFound || !strings.HasPrefix(w.Header().Get("Location"), provider.URL+"/authorize?") {
		t.Fatalf("provider back = %d to %q, want a redirect to the provider", w.Code, w.Header().Get("Location"))
	}
}

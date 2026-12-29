package web

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gtsteffaniak/filebrowser/backend/internal/database/users"
	"github.com/gtsteffaniak/filebrowser/backend/internal/state"
	"github.com/gtsteffaniak/filebrowser/backend/pkg/settings"
)

func TestOidcLoginOpensAnAccountCreatedBeforehand(t *testing.T) {
	setupTestEnv(t)
	oldMethods := settings.Config.Auth.Methods
	t.Cleanup(func() { settings.Config.Auth.Methods = oldMethods })
	settings.Config.Auth.Methods.OidcAuth = settings.OidcConfig{AuthCommon: settings.AuthCommon{Enabled: true, AdminGroup: "files-admins"}}

	imported := &users.User{FrontendUser: users.FrontendUser{
		Username: "katka", LoginMethod: users.LoginMethodOidc, Permissions: users.Permissions{Share: true},
	}}
	if err := state.CreateUser(imported, ""); err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/api/auth/oidc/callback", http.NoBody)
	if status, err := loginWithOidcUser(w, r, "katka", nil, "/"); err != nil || status >= http.StatusBadRequest {
		t.Fatalf("login = %d, %v", status, err)
	}
	if len(w.Result().Cookies()) == 0 {
		t.Error("login did not start a session")
	}
	all, err := state.GetAllUsers()
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for i := range all {
		if all[i].Username == "katka" {
			count++
		}
	}
	if count != 1 {
		t.Errorf("katka exists %d times, want 1", count)
	}
}

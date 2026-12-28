package web

import (
	"html/template"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/gtsteffaniak/filebrowser/backend/internal/database/share"
	"github.com/gtsteffaniak/filebrowser/backend/internal/database/users"
	"github.com/gtsteffaniak/filebrowser/backend/internal/state"
	"github.com/gtsteffaniak/filebrowser/backend/internal/utils"
	"github.com/gtsteffaniak/filebrowser/backend/pkg/settings"
)

const publicListenerShareHash = "public_listener_share"

func newListenerPair(t *testing.T) (private, public http.Handler, admin *users.User) {
	t.Helper()
	sourceRoot, sourceName, owner, admin := setupOwnerPermsShareTest(t)
	oldHTTP := settings.Config.Http
	t.Cleanup(func() { settings.Config.Http = oldHTTP })
	settings.Config.Http.BaseURL = "/"

	createListenerShare(t, sourceRoot, sourceName, owner.ID, func(*share.Share) {})
	private, public = newHandlers()
	return private, public, admin
}

func createListenerShare(t *testing.T, sourceRoot, sourceName string, ownerID uint64, edit func(*share.Share)) {
	t.Helper()
	sh := &share.Share{
		ShareSettings: share.ShareSettings{
			FrontendShareInfo: share.FrontendShareInfo{ShareType: "normal"},
			ShareLimits:       share.ShareLimits{SourceName: sourceName},
		},
		ShareColumns: share.ShareColumns{Hash: publicListenerShareHash, Path: "/shared"},
		SourcePath:   sourceRoot,
		UserID:       ownerID,
		Version:      1,
	}
	edit(sh)
	if err := state.CreateShare(sh); err != nil {
		t.Fatalf("CreateShare: %v", err)
	}
}

func serve(h http.Handler, r *http.Request) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestPublicListenerServesOnlyShareRoutes(t *testing.T) {
	private, public, admin := newListenerPair(t)
	token := testSessionToken(t, admin, 0)

	withSession := func(path string) *http.Request {
		r := httptest.NewRequest(http.MethodGet, path, http.NoBody)
		r.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
		return r
	}

	for _, path := range []string{
		"/", "/files/", "/login", "/settings", "/swagger/index.html", "/api/users", "/api/settings",
		"/api/resources?path=/&source=data", "/api/auth/login", "/dav/data/", "/wopi/files/x",
		"/public/../api/users", "/public/%2e%2e/api/users",
	} {
		if w := serve(public, withSession(path)); w.Code == http.StatusOK {
			t.Errorf("public listener served %s", path)
		}
	}

	if w := serve(public, httptest.NewRequest(http.MethodGet, "/health", http.NoBody)); w.Code != http.StatusOK {
		t.Errorf("/health = %d, want 200", w.Code)
	}
	shareList := "/public/api/resources?path=/&hash=" + publicListenerShareHash
	if w := serve(public, httptest.NewRequest(http.MethodGet, shareList, http.NoBody)); w.Code != http.StatusOK {
		t.Errorf("share listing = %d, want 200: %s", w.Code, w.Body)
	}
	if w := serve(private, withSession("/api/users")); w.Code != http.StatusOK {
		t.Errorf("private /api/users = %d, want 200", w.Code)
	}
}

func TestPublicListenerIgnoresEveryLoginCredential(t *testing.T) {
	private, public, admin := newListenerPair(t)
	token := testSessionToken(t, admin, 0)
	proxyUser := &users.User{
		FrontendUser: users.FrontendUser{Username: "proxied", LoginMethod: users.LoginMethodProxy},
	}
	if err := state.CreateUser(proxyUser, ""); err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	const usersPath = "/public/api/users"

	credentials := map[string]func(*http.Request){
		"cookie":        func(r *http.Request) { r.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token}) },
		"bearer":        func(r *http.Request) { r.Header.Set("Authorization", "Bearer "+token) },
		"basic":         func(r *http.Request) { r.SetBasicAuth("x", token) },
		"auth query":    func(r *http.Request) { r.URL.RawQuery = url.Values{"auth": {token}}.Encode() },
		"proxy header":  func(r *http.Request) { r.Header.Set("X-Remote-User", proxyUser.Username) },
		"noauth config": func(*http.Request) {},
	}
	oldAuth := settings.Config.Auth
	t.Cleanup(func() { settings.Config.Auth = oldAuth })

	for name, apply := range credentials {
		t.Run(name, func(t *testing.T) {
			settings.Config.Auth = oldAuth
			settings.Config.Auth.Methods.ProxyAuth.Enabled = name == "proxy header"
			settings.Config.Auth.Methods.ProxyAuth.Header = "X-Remote-User"
			settings.Config.Auth.Methods.NoAuth = name == "noauth config"

			r := httptest.NewRequest(http.MethodGet, usersPath, http.NoBody)
			apply(r)
			w := serve(public, r)
			if w.Code != http.StatusUnauthorized {
				t.Errorf("public listener = %d, want 401: %s", w.Code, w.Body)
			}
			if len(w.Result().Cookies()) != 0 {
				t.Errorf("public listener set cookies: %v", w.Result().Cookies())
			}
			if name == "noauth config" {
				return
			}
			r = httptest.NewRequest(http.MethodGet, usersPath, http.NoBody)
			apply(r)
			if w := serve(private, r); w.Code != http.StatusOK {
				t.Errorf("private listener = %d, want 200: %s", w.Code, w.Body)
			}
		})
	}
}

func TestPublicListenerRefusesSharesThatNeedALogin(t *testing.T) {
	for name, edit := range map[string]func(*share.Share){
		"named users":              func(s *share.Share) { s.AllowedUsernames = []string{"share_perms_admin"} },
		"signed-in users":          func(s *share.Share) { s.DisableAnonymous = true },
		"per-user download limits": func(s *share.Share) { s.PerUserDownloadLimit = true },
	} {
		t.Run(name, func(t *testing.T) {
			sourceRoot, sourceName, owner, admin := setupOwnerPermsShareTest(t)
			settings.Config.Http.BaseURL = "/"
			createListenerShare(t, sourceRoot, sourceName, owner.ID, func(s *share.Share) {
				s.Title = "Private title"
				edit(s)
			})
			private, public := newHandlers()
			token := testSessionToken(t, admin, 0)
			get := func(h http.Handler, path string) *httptest.ResponseRecorder {
				r := httptest.NewRequest(http.MethodGet, path, http.NoBody)
				r.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
				return serve(h, r)
			}

			files := "/public/api/resources?path=/&hash=" + publicListenerShareHash
			if w := get(private, files); w.Code != http.StatusOK {
				t.Errorf("private listener = %d, want 200: %s", w.Code, w.Body)
			}
			for _, path := range []string{
				files,
				"/public/api/share/info?hash=" + publicListenerShareHash,
				"/public/share/" + publicListenerShareHash,
			} {
				if w := get(public, path); w.Code != http.StatusForbidden || strings.Contains(w.Body.String(), "Private title") {
					t.Errorf("public listener %s = %d, want 403 without the title: %s", path, w.Code, w.Body)
				}
			}
		})
	}
}

func TestSharePasswordGuessingIsLockedOut(t *testing.T) {
	sourceRoot, sourceName, owner, _ := setupOwnerPermsShareTest(t)
	settings.Config.Http.BaseURL = "/"
	hashed, err := utils.HashPwd("correct horse")
	if err != nil {
		t.Fatal(err)
	}
	createListenerShare(t, sourceRoot, sourceName, owner.ID, func(s *share.Share) { s.PasswordHash = hashed })
	_, public := newHandlers()

	attempt := func(ip, password string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, "/public/api/resources?path=/&hash="+publicListenerShareHash, http.NoBody)
		r.RemoteAddr = ip + ":1234"
		if password != "" {
			r.Header.Set("X-SHARE-PASSWORD", url.QueryEscape(password))
		}
		return serve(public, r)
	}
	const guesser, visitor = "203.0.113.7", "203.0.113.8"
	t.Cleanup(func() { clearAuthLockout(guesser, sharePasswordLockKey(publicListenerShareHash)) })

	for range authFailedLoginMaxAttempts * 2 {
		if w := attempt(guesser, ""); w.Code != http.StatusUnauthorized {
			t.Fatalf("no password = %d, want 401", w.Code)
		}
	}
	for i := range authFailedLoginMaxAttempts {
		if w := attempt(guesser, "wrong"); w.Code != http.StatusUnauthorized {
			t.Fatalf("wrong attempt %d = %d, want 401", i, w.Code)
		}
	}
	if w := attempt(guesser, "correct horse"); w.Code != http.StatusTooManyRequests || w.Header().Get("Retry-After") == "" {
		t.Errorf("locked out attempt = %d (Retry-After %q), want 429", w.Code, w.Header().Get("Retry-After"))
	}
	if w := attempt(visitor, "correct horse"); w.Code != http.StatusOK {
		t.Errorf("other visitor = %d, want 200: %s", w.Code, w.Body)
	}
}

func TestShareInfoUsesPublicURLOnlyForAnonymousShares(t *testing.T) {
	for name, tc := range map[string]struct {
		edit func(*share.Share)
		want string
	}{
		"anonymous":       {func(*share.Share) {}, "https://share.example.com/public/share/"},
		"restricted":      {func(s *share.Share) { s.AllowedUsernames = []string{"bob"} }, "https://files.example.com/public/share/"},
		"login necessary": {func(s *share.Share) { s.DisableAnonymous = true }, "https://files.example.com/public/share/"},
		"per-user limit":  {func(s *share.Share) { s.PerUserDownloadLimit = true }, "https://files.example.com/public/share/"},
	} {
		t.Run(name, func(t *testing.T) {
			sourceRoot, sourceName, owner, _ := setupOwnerPermsShareTest(t)
			oldHTTP := settings.Config.Http
			t.Cleanup(func() { settings.Config.Http = oldHTTP })
			settings.Config.Http.BaseURL = "/"
			settings.Config.Http.ExternalUrl = "https://files.example.com"
			settings.Config.Http.PublicUrl = "https://share.example.com"
			createListenerShare(t, sourceRoot, sourceName, owner.ID, tc.edit)
			private, _ := newHandlers()
			w := serve(private, httptest.NewRequest(http.MethodGet, "/public/api/share/info?hash="+publicListenerShareHash, http.NoBody))
			if !strings.Contains(w.Body.String(), `"shareURL":"`+tc.want+publicListenerShareHash+`"`) {
				t.Errorf("share info = %s, want shareURL on %s", w.Body, tc.want)
			}
		})
	}
}

func TestPublicListenerHidesPrivateURLAndLogin(t *testing.T) {
	private, public, _ := newListenerPair(t)
	settings.Config.Http.ExternalUrl = "https://files.internal.example"
	settings.Config.Http.PublicUrl = "https://share.example.com"
	oldRenderer := templateRenderer
	templateRenderer = &TemplateRenderer{templates: template.Must(
		template.New("index.html").Parse(`{{ .globalVars }}{{ .htmlVars.url }}`),
	)}
	t.Cleanup(func() { templateRenderer = oldRenderer })
	oldAssets := assetFs
	assetFs = fstest.MapFS{}
	t.Cleanup(func() { assetFs = oldAssets })

	const page = "/public/share/" + publicListenerShareHash
	if w := serve(public, httptest.NewRequest(http.MethodGet, page, http.NoBody)); w.Code != http.StatusOK ||
		strings.Contains(w.Body.String(), "files.internal.example") {
		t.Errorf("public share page = %d and mentions the private URL: %s", w.Code, w.Body)
	}
	if w := serve(private, httptest.NewRequest(http.MethodGet, page, http.NoBody)); !strings.Contains(w.Body.String(), "files.internal.example") {
		t.Errorf("private share page lost externalUrl: %s", w.Body)
	}

	const info = "/public/api/share/info?hash=" + publicListenerShareHash
	if w := serve(public, httptest.NewRequest(http.MethodGet, info, http.NoBody)); !strings.Contains(w.Body.String(), `"disableLoginOption":true`) {
		t.Errorf("public share info offers a login: %s", w.Body)
	}
	if w := serve(private, httptest.NewRequest(http.MethodGet, info, http.NoBody)); !strings.Contains(w.Body.String(), `"disableLoginOption":false`) {
		t.Errorf("private share info hides the login: %s", w.Body)
	}
}

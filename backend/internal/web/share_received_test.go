package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/gtsteffaniak/filebrowser/backend/internal/database/share"
	"github.com/gtsteffaniak/filebrowser/backend/internal/database/users"
	"github.com/gtsteffaniak/filebrowser/backend/internal/state"
	"github.com/gtsteffaniak/filebrowser/backend/pkg/settings"
)

func createReceivedTestUser(t *testing.T, name string, canShare bool) *users.User {
	t.Helper()
	if err := state.CreateUser(&users.User{
		FrontendUser: users.FrontendUser{Username: name, Permissions: users.Permissions{Share: canShare}},
	}, ""); err != nil {
		t.Fatalf("CreateUser %s: %v", name, err)
	}
	u, err := state.GetUserByUsername(name)
	if err != nil {
		t.Fatal(err)
	}
	return &u
}

func getAs(t *testing.T, h http.Handler, u *users.User, path string, out any) int {
	t.Helper()
	r := httptest.NewRequest(http.MethodGet, path, http.NoBody)
	r.AddCookie(&http.Cookie{Name: sessionCookieName, Value: testSessionToken(t, u, 0)})
	w := serve(h, r)
	if w.Code == http.StatusOK {
		if err := json.Unmarshal(w.Body.Bytes(), out); err != nil {
			t.Fatalf("decode %s: %v", w.Body, err)
		}
	}
	return w.Code
}

func TestReceivedSharesListsOnlySharesAddressedToTheUser(t *testing.T) {
	sourceRoot, sourceName, owner, admin := setupOwnerPermsShareTest(t)
	settings.Config.Http.BaseURL = "/"
	bob := createReceivedTestUser(t, "bob", false)
	createListenerShare(t, sourceRoot, sourceName, owner.ID, func(s *share.Share) {
		s.AllowedUsernames = []string{"bob", owner.Username}
	})
	createListenerShare(t, sourceRoot, sourceName, owner.ID, func(s *share.Share) {
		s.Hash = "expired_share_for_bob"
		s.AllowedUsernames = []string{"bob"}
		s.Expire = 1
		s.KeepAfterExpiration = true
	})
	private, public := newHandlers()

	var got []ReceivedShare
	if code := getAs(t, private, bob, "/api/share/received", &got); code != http.StatusOK {
		t.Fatalf("bob = %d, want 200", code)
	}
	want := []ReceivedShare{{Hash: publicListenerShareHash, Name: "shared", Owner: owner.Username, ShareType: "normal"}}
	if !slices.Equal(got, want) {
		t.Errorf("bob received %+v, want %+v", got, want)
	}
	for _, u := range []*users.User{owner, admin} {
		var none []ReceivedShare
		if code := getAs(t, private, u, "/api/share/received", &none); code != http.StatusOK || len(none) != 0 {
			t.Errorf("%s = %d %+v, want an empty list", u.Username, code, none)
		}
	}
	if code := getAs(t, public, bob, "/api/share/received", &got); code == http.StatusOK {
		t.Error("public listener served received shares")
	}
}

func TestShareRecipientsNeedsSharePermission(t *testing.T) {
	_, _, owner, admin := setupOwnerPermsShareTest(t)
	settings.Config.Http.BaseURL = "/"
	bob := createReceivedTestUser(t, "bob", false)
	private, _ := newHandlers()

	var got []string
	if code := getAs(t, private, owner, "/api/share/recipients", &got); code != http.StatusOK {
		t.Fatalf("owner = %d, want 200", code)
	}
	for _, name := range []string{"bob", admin.Username} {
		if !slices.Contains(got, name) {
			t.Errorf("recipients %v miss %s", got, name)
		}
	}
	if slices.Contains(got, owner.Username) || slices.Contains(got, users.AnonymousUserName) {
		t.Errorf("recipients %v contain the caller or anonymous", got)
	}
	if code := getAs(t, private, bob, "/api/share/recipients", &got); code != http.StatusForbidden {
		t.Errorf("bob without share permission = %d, want 403", code)
	}
}

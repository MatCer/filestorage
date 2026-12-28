package web

import (
	"cmp"
	"net/http"
	"path"
	"slices"

	"github.com/gtsteffaniak/filebrowser/backend/internal/database/share"
	"github.com/gtsteffaniak/filebrowser/backend/internal/database/users"
	"github.com/gtsteffaniak/filebrowser/backend/internal/state"
)

// ReceivedShare is what a recipient may know about a share addressed to them.
type ReceivedShare struct {
	Hash      string `json:"hash"`
	Name      string `json:"name"`
	Owner     string `json:"owner"`
	ShareType string `json:"shareType"`
}

// shareReceivedHandler lists active shares that name the current user as a recipient.
// @Summary List shares addressed to the current user
// @Description Returns active shares of other users that list the current user in allowedUsernames.
// @Tags Shares
// @Produce json
// @Success 200 {array} ReceivedShare
// @Router /api/share/received [get]
func shareReceivedHandler(w http.ResponseWriter, r *http.Request, d *Context) (int, error) {
	shares, err := state.GetAllShares()
	if err != nil {
		return http.StatusInternalServerError, err
	}
	received := []ReceivedShare{}
	for i := range shares {
		s := &shares[i]
		if s.UserID == d.User.ID || !slices.Contains(s.AllowedUsernames, d.User.Username) || s.IsDisabled() {
			continue
		}
		owner, err := state.GetUserByID(s.UserID)
		if err != nil {
			continue
		}
		received = append(received, ReceivedShare{
			Hash:      share.PresentedHash(s),
			Name:      cmp.Or(s.Title, path.Base(s.Path)),
			Owner:     owner.Username,
			ShareType: s.ShareType,
		})
	}
	slices.SortFunc(received, func(a, b ReceivedShare) int {
		return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.Hash, b.Hash))
	})
	return RenderJSON(w, r, received)
}

// shareRecipientsHandler lists usernames a share can be addressed to.
// @Summary List possible share recipients
// @Description Returns the usernames of all other users. Requires share permission.
// @Tags Shares
// @Produce json
// @Success 200 {array} string
// @Router /api/share/recipients [get]
func shareRecipientsHandler(w http.ResponseWriter, r *http.Request, d *Context) (int, error) {
	all, err := state.GetAllUsers()
	if err != nil {
		return http.StatusInternalServerError, err
	}
	names := []string{}
	for i := range all {
		if name := all[i].Username; name != d.User.Username && name != users.AnonymousUserName {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return RenderJSON(w, r, names)
}

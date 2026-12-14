package web

import (
	"net/http"
	"slices"

	"github.com/a-h/templ"
	"github.com/assessgap/assessgap/internal/county"
	"github.com/assessgap/assessgap/internal/signup"
	"github.com/assessgap/assessgap/internal/web/views"
)

// renderNotify writes a signup's result: the bare result for flow.js or
// htmx to swap in, or without JavaScript a whole page whose language links
// lead to the page the form was on (notifyFrom), since POST /notify has no
// page to switch to.
func (s *Server) renderNotify(w http.ResponseWriter, r *http.Request, c templ.Component) {
	s.renderSwitch(w, r, s.notifyResult(r, c), s.notifyFrom(r))
}

// notifyFrom is the page a signup form was posted from, by the hidden
// fields every form sends: a home's File step (pin, if the home is still in
// the data), a Lake township's page (the Lake list), a Cook township's page
// (township), else the home page.
func (s *Server) notifyFrom(r *http.Request) string {
	f := r.PostForm
	if pin := f.Get("pin"); county.Cook.PIN.Valid(pin) {
		var one int
		if s.Cook.QueryRowContext(r.Context(), `SELECT 1 FROM parcel WHERE pin = ?`, pin).Scan(&one) == nil {
			return county.Cook.Path("/check/") + pin + "/file"
		}
	}
	if s.lake != nil && (slices.Contains(f["reason"], signup.LakeTownshipOpens) || slices.Contains(f["offer"], signup.LakeTownshipOpens)) {
		if t, ok := county.LakeTownship(f.Get("township")); ok {
			return county.Lake.Path("/townships/") + county.Slug(t)
		}
		return county.Lake.Path("")
	}
	if t, _, ok := resolveTownship(f.Get("township")); ok {
		return county.Cook.Path("/townships/") + townshipSlug(t)
	}
	return "/"
}

// notifyResult is the signup form's response: the bare result for htmx to
// swap in, or a whole page when the form was posted without JavaScript, in
// Lake's frame for a Lake township's list.
func (s *Server) notifyResult(r *http.Request, c templ.Component) templ.Component {
	if r.Header.Get("HX-Request") == "true" {
		return c
	}
	if s.lake != nil && (slices.Contains(r.PostForm["reason"], signup.LakeTownshipOpens) || slices.Contains(r.PostForm["offer"], signup.LakeTownshipOpens)) {
		return views.LakeNotifyPage(s.site, c)
	}
	return views.NotifyPage(s.site, c)
}

package web

import (
	"net/http"
	"slices"

	"github.com/a-h/templ"
	"github.com/assessgap/assessgap/internal/signup"
	"github.com/assessgap/assessgap/internal/web/views"
)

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

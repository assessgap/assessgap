package web

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"maps"
	"net/http"

	"github.com/assessgap/assessgap/core"
	"github.com/assessgap/assessgap/core/county"
	"github.com/assessgap/assessgap/core/store"
)

// version is /version's answer: the core this binary was built from
// (core.Version) and the build of each county database it serves
// (store.BuildInfo), so another app on the core can tell whether it computes
// with the same code and the same data. Nothing in it is about a home or a
// visitor. A county appears only while the site serves it publicly.
type version struct {
	Core core.Info                   `json:"core"`
	Data map[string]*store.BuildInfo `json:"data"`
}

// handleVersion answers from what startup read: no database work.
func (s *Server) handleVersion(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	data := maps.Clone(s.builds)
	if !s.lakePublic {
		// Hidden until launch: /version doesn't announce Lake before the
		// site-wide search does (PublishLake).
		delete(data, county.Lake.Key())
	}
	if err := json.NewEncoder(w).Encode(version{Core: core.Version(), Data: data}); err != nil {
		s.Log.Warn("/version not written", "err", err)
	}
}

// readBuild is db's build record, or nil (logged) when it has none or it
// can't be read: /version then says null for the county, and the site serves
// as before.
func readBuild(db *sql.DB, log *slog.Logger) *store.BuildInfo {
	b, err := store.ReadBuildInfo(context.Background(), db)
	switch {
	case errors.Is(err, store.ErrNoBuildInfo):
		log.Info("the county database records no build; /version says null")
		return nil
	case err != nil:
		log.Error("build record not read; /version says null", "err", err)
		return nil
	}
	return &b
}

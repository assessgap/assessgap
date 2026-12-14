package cli

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/assessgap/assessgap/core/store"
	"github.com/assessgap/assessgap/internal/appdb"
	"github.com/assessgap/assessgap/internal/i18n"
	"github.com/assessgap/assessgap/internal/mail"
	"github.com/assessgap/assessgap/internal/web"
)

func runServe(ctx context.Context, env *Env, args []string) error {
	fl := newFlags(env, "serve", "[-addr host:port] [-db path] [-app path] [-dev=false]")
	addr := fl.String("addr", "127.0.0.1:8080", "listen address")
	var cookPath string
	fl.StringVar(&cookPath, "db", "", "county database, opened read-only (default $ASSESSGAP_DB, else "+DefaultDB+")")
	fl.StringVar(&cookPath, "cook", "", "same as -db")
	appPath := fl.String("app", "data/app.db", "app database (email signups), created if missing")
	dev := fl.Bool("dev", true, "dev mode (noindex)")
	// The one switch for Lake County's hidden pages (docs/design/multi-county.md).
	lakePath := fl.String("lake", env.Getenv("ASSESSGAP_LAKE_DB"), "Lake County database: turns on the hidden /il/lake pages (default $ASSESSGAP_LAKE_DB; empty, off)")
	// Lake in the site-wide search, beside Cook (docs/dev/county-urls.md).
	lakePublic := fl.Bool("lake-public", env.Getenv("ASSESSGAP_LAKE_PUBLIC") == "1", "with -lake, put Lake County homes in the site-wide search (default $ASSESSGAP_LAKE_PUBLIC=1; off)")
	// The switch for the translated pages under /es and /pl (docs/design/i18n.md).
	langList := fl.String("langs", env.Getenv("ASSESSGAP_LANGS"), "languages besides English to serve, e.g. es,pl (default $ASSESSGAP_LANGS; empty, none)")
	if _, err := parseArgs(fl, args); err != nil {
		return err
	}
	log := slog.New(slog.NewTextHandler(env.Stderr, nil))

	cook, err := openCounty(dbPath(env, cookPath))
	if err != nil {
		return err
	}
	defer cook.Close()
	app, err := appdb.OpenApp(*appPath)
	if errors.Is(err, appdb.ErrVacuumPending) {
		log.Warn("app.db vacuum pending; the next start retries it", "err", err)
		err = nil
	}
	if err != nil {
		return fmt.Errorf("app database %s: %w", *appPath, err)
	}
	defer app.Close()
	site, err := web.New(cook, app, *dev, log)
	if err != nil {
		return err
	}
	// The ops side's re-check date for the schedules, beside app.db
	// (ops/deploy/assessgap.service says who writes it).
	site.WatchScheduleChecked(filepath.Dir(*appPath))
	langs, err := i18n.ParseList(*langList)
	if err != nil {
		return fmt.Errorf("-langs: %w", err)
	}
	if len(langs) > 0 {
		site.EnableLangs(langs)
		log.Info("translated pages are on", "langs", fmt.Sprint(langs))
	}
	if *lakePath != "" {
		// A Lake file that is missing or incomplete never takes Cook down:
		// Lake stays off (its paths 404) and /healthz answers 503 saying why,
		// so the deploy and sync health checks stop on it.
		lake, err := openLake(*lakePath)
		if err == nil {
			defer lake.Close()
			err = site.EnableLake(lake)
		}
		if err != nil {
			log.Error("Lake County stays off", "err", err)
			site.LakeUnavailable(err.Error())
		} else {
			log.Warn("Lake County pages are on (hidden: noindex, unlinked)", "db", *lakePath)
		}
	}
	if *lakePublic {
		// Without Lake on, the switch does nothing: the search stays Cook's.
		if err := site.PublishLake(); err != nil {
			log.Warn("Lake County stays out of the search", "err", err)
		} else {
			log.Warn("Lake County homes are in the site-wide search (pages still noindex)")
		}
	}
	// Email: links need the signing secret; prompt confirmations need the
	// Resend key too. Without them signups are stored and nothing is sent.
	if keys, err := mail.NewKeys(env.Getenv("ASSESSGAP_MAIL_SECRET")); err == nil {
		job, err := mail.FromEnv(env.Getenv, app, log)
		if err != nil {
			job = nil
			log.Warn("mail not configured: signups are stored, confirmations wait for the sender")
		} else {
			// The languages this site serves, which -langs may set apart
			// from ASSESSGAP_LANGS: a confirmation's links must open here.
			job.Langs = langs
		}
		site.SetMail(&keys, job)
	} else {
		log.Warn("mail not configured: signups are stored, nothing is sent, and email links don't work")
	}

	srv := &http.Server{
		Addr: *addr, Handler: site.Handler(),
		ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second,
		WriteTimeout: 30 * time.Second, IdleTimeout: 120 * time.Second,
	}
	// ListenAndServe returns as soon as Shutdown starts, so wait for in-flight
	// requests to finish before the deferred database closes run.
	drained := make(chan struct{})
	go func() {
		defer close(drained)
		<-ctx.Done()
		shut, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shut); err != nil {
			log.Error("shutdown", "err", err)
		}
		site.Close(shut) // confirmations still sending record their outcome first
	}()
	// Bind before logging "listening", so the line means the port is taken
	// (a bad -addr fails here instead of after a misleading log line).
	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		return err
	}
	log.Info("listening", "addr", ln.Addr().String(), "dev", *dev)
	if err := srv.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	<-drained
	return nil
}

// openLake opens Lake County's database read-only, with a small pool
// (docs/design/multi-county.md), or says why it can't.
func openLake(path string) (*sql.DB, error) {
	if _, err := os.Stat(path); err != nil {
		return nil, fmt.Errorf("lake database: %w", err)
	}
	db, err := store.OpenReadOnlySmall(path)
	if err != nil {
		return nil, fmt.Errorf("lake database %s: %w", path, err)
	}
	return db, nil
}

package cli

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/assessgap/assessgap/core/store"
	"github.com/assessgap/assessgap/internal/appdb"
	"github.com/assessgap/assessgap/internal/mail"
	"github.com/assessgap/assessgap/internal/signup"
)

const mailUsage = `usage: assessgap mail <step> [-app path]

Steps:
  send   send the emails that are due (a timer runs it hourly on the server)
  stats  count signups, sends and unsubscribes (counts only)

send needs RESEND_API_KEY and ASSESSGAP_MAIL_SECRET in the environment.`

func runMail(ctx context.Context, env *Env, args []string) error {
	if len(args) == 0 || args[0] == "-h" || args[0] == "-help" || args[0] == "--help" {
		fmt.Fprintln(env.Stderr, mailUsage)
		if len(args) == 0 {
			return errUsage
		}
		return nil
	}
	step, args := args[0], args[1:]
	fl := newFlags(env, "mail "+step, "[-app path]")
	appPath := fl.String("app", "data/app.db", "app database (email signups)")
	if _, err := parseArgs(fl, args); err != nil {
		return err
	}
	switch step {
	case "send":
		return mailSend(ctx, env, *appPath)
	case "stats":
		return mailStats(ctx, env, *appPath)
	}
	fmt.Fprintf(env.Stderr, "unknown step %q\n\n%s\n", step, mailUsage)
	return errUsage
}

// mailSend runs the sender once. It logs counts only: never an address or a
// link. Without the key or the secret it sends nothing and exits 1, but
// still deletes unconfirmed signups past 30 days, as Privacy says.
func mailSend(ctx context.Context, env *Env, appPath string) error {
	log := slog.New(slog.NewTextHandler(env.Stderr, nil))
	db, err := appdb.OpenAppCurrent(appPath)
	if err != nil {
		return err
	}
	defer db.Close()
	if _, err := mail.FromEnv(env.Getenv, nil, log); err != nil {
		n, perr := signup.Purge(ctx, db, time.Now())
		log.Error("mail not configured; nothing sent", "purged", n)
		if perr != nil {
			return perr
		}
		return &exitError{code: 1}
	}
	job, err := mail.FromEnv(env.Getenv, db, log)
	if err != nil {
		return err
	}
	// A hung provider can't hold the timer's unit forever.
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	counts, err := job.Run(ctx)
	log.Info("mail send", counts.LogAttrs()...)
	// The error is a SendError (a status and a name) or a database error:
	// neither holds an address.
	return err
}

func mailStats(ctx context.Context, env *Env, appPath string) error {
	db, err := store.OpenReadOnly(appPath)
	if err != nil {
		return err
	}
	defer db.Close()
	counts, err := signup.Stats(ctx, db, time.Now())
	if err != nil {
		return err
	}
	for _, c := range counts {
		fmt.Fprintf(env.Stdout, "%6d  %s\n", c.N, c.Label)
	}
	return nil
}

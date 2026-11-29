// Package e2e holds end-to-end tests only. They run the assessgap command as
// a separate process and drive it the way people do: commands and their exit
// codes on the frozen fixture, and "serve" on a random port with a walk of
// every route. Unit tests call cli.Run and the web handler in-process; these
// catch what only a running program shows (flag wiring, embedded files,
// process exit codes, startup and shutdown).
//
// The process is this package's own test binary, which runs cli.Main (the
// whole of cmd/assessgap's main) when ASSESSGAP_E2E_AS_COMMAND=1. So go test
// reruns these tests whenever the command's code changes, and there is no
// second build to wait for. Run them with go test ./internal/e2e;
// scripts/check.sh includes them.
package e2e

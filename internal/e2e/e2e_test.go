package e2e

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/assessgap/assessgap/internal/cli"
	"github.com/assessgap/assessgap/internal/fixture"
)

// asCommand, set to 1 in a child's environment, makes this test binary run
// as the assessgap command (TestMain). The tests run it as a subprocess.
//
// This used to "go build ./cmd/assessgap" in TestMain instead. That had two
// problems: go test cached this package's result even after cli, comps or
// web changed, because the test binary didn't link them (so a broken exit
// code passed locally as "ok (cached)"); and the extra build and first run
// of a fresh binary was where the package stalled on a loaded machine
// (docs/dev/2026-11-28-tests.md). cmd/assessgap/main.go is the same one
// line as below.
const asCommand = "ASSESSGAP_E2E_AS_COMMAND"

// bin is this test binary, run as the command.
var bin string

// repoRoot is the module root, two levels up from this file.
var repoRoot = func() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..")
}()

func TestMain(m *testing.M) {
	if os.Getenv(asCommand) == "1" {
		os.Exit(cli.Main(os.Args[1:]))
	}
	exe, err := os.Executable()
	if err != nil {
		fmt.Fprintln(os.Stderr, "e2e:", err)
		os.Exit(1)
	}
	bin = exe
	os.Exit(fixture.Main(m))
}

// commandEnv is the environment for a run of the command: this process's,
// without ASSESSGAP_* variables, plus env.
func commandEnv(env []string) []string {
	var out []string
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "ASSESSGAP_") {
			out = append(out, kv)
		}
	}
	return append(append(out, asCommand+"=1"), env...)
}

// budget is how long one step (a command, the server starting or stopping,
// a request) may take: the time left before go test's -timeout, less a
// minute to report the failure. Fixed limits of 15 to 60 seconds failed on a
// loaded machine where nothing was wrong; a real hang still fails, by name,
// before go test kills the package.
func budget(t *testing.T) time.Duration {
	d, ok := t.Deadline()
	if !ok {
		return 10 * time.Minute // -timeout 0
	}
	return max(time.Until(d)-time.Minute, time.Second)
}

// result is one finished run of the binary.
type result struct {
	code           int
	stdout, stderr string
}

// assessgap runs the binary with args in dir (the repository root if
// empty). ASSESSGAP_* variables are dropped from the environment, then env
// is added.
func assessgap(t *testing.T, dir string, env []string, args ...string) result {
	t.Helper()
	limit := budget(t)
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = dir
	if dir == "" {
		cmd.Dir = repoRoot
	}
	cmd.Env = commandEnv(env)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	start := time.Now()
	err := cmd.Run()
	if ctx.Err() != nil {
		t.Fatalf("assessgap %s: killed, still running after %s\nstderr: %s", strings.Join(args, " "), limit.Round(time.Second), errb.String())
	}
	if took := time.Since(start); took > 10*time.Second {
		t.Logf("assessgap %s took %s (a loaded machine?)", strings.Join(args, " "), took.Round(time.Millisecond))
	}
	code := 0
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		code = ee.ExitCode()
	} else if err != nil {
		t.Fatalf("assessgap %s: %v", strings.Join(args, " "), err)
	}
	return result{code, out.String(), errb.String()}
}

// server is a running "assessgap serve".
type server struct {
	base   string
	cmd    *exec.Cmd
	done   chan error // the process's exit
	exited bool

	mu  sync.Mutex
	log bytes.Buffer // everything the server wrote to stderr
}

// logText returns the server's stderr so far.
func (s *server) logText() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.log.String()
}

// startServe runs "assessgap serve" on a random local port and waits until
// it logs the address it bound.
func startServe(t *testing.T, args ...string) *server {
	t.Helper()
	args = append([]string{"serve", "-addr", "127.0.0.1:0"}, args...)
	cmd := exec.Command(bin, args...)
	cmd.Dir = repoRoot
	cmd.Env = commandEnv(nil)
	stderr, err := cmd.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	s := &server{cmd: cmd, done: make(chan error, 1)}
	addr := make(chan string, 1)
	go func() {
		const marker = "msg=listening addr="
		sc := bufio.NewScanner(stderr)
		for sc.Scan() {
			line := sc.Text()
			s.mu.Lock()
			s.log.WriteString(line + "\n")
			s.mu.Unlock()
			if _, rest, ok := strings.Cut(line, marker); ok {
				a, _, _ := strings.Cut(rest, " ")
				select {
				case addr <- a:
				default:
				}
			}
		}
		close(addr)
		s.done <- cmd.Wait()
	}()
	t.Cleanup(func() {
		if !s.exited {
			_ = cmd.Process.Kill()
			if err := <-s.done; err != nil {
				t.Logf("serve killed at cleanup: %v", err)
			}
		}
	})
	select {
	case a, ok := <-addr:
		if !ok {
			t.Fatalf("serve exited before listening:\n%s", s.logText())
		}
		s.base = "http://" + a
	case <-time.After(budget(t)):
		t.Fatalf("serve did not start in %s:\n%s", budget(t).Round(time.Second), s.logText())
	}
	return s
}

// stop sends SIGINT and returns how the server exited.
func (s *server) stop(t *testing.T) error {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("no SIGINT on Windows")
	}
	if err := s.cmd.Process.Signal(os.Interrupt); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-s.done:
		s.exited = true
		return err
	case <-time.After(budget(t)):
		t.Fatalf("serve did not exit %s after SIGINT", budget(t).Round(time.Second))
		return nil
	}
}

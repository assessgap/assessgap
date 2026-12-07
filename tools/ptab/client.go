package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// The collection rules for ptab.illinois.gov: GET only, at most one request
// per second, at most maxRequests in all (counted across runs in the request
// log), and stop at the first sign of being rate-limited or blocked. The
// paths used (/asi/, /web/Decisions/) are not disallowed by its robots.txt.
const (
	maxRequests = 6000
	minGap      = 1100 * time.Millisecond
	userAgent   = "assessgap-research/1.0 (+https://github.com/assessgap/assessgap)"
)

// errBlocked stops a run: the server refused or throttled us.
var errBlocked = errors.New("ptab: server refused or throttled requests; stopping")

// errBudget stops a run that would go past maxRequests.
var errBudget = fmt.Errorf("ptab: the %d-request budget is used up", maxRequests)

// client makes polite GET requests and logs each one (time, status, URL) to
// a file, so the budget holds across runs.
type client struct {
	http    *http.Client
	logPath string
	used    int
	last    time.Time
	fails   int // consecutive network or server errors
}

func newClient(logPath string) (*client, error) {
	c := &client{http: &http.Client{Timeout: 60 * time.Second}, logPath: logPath}
	f, err := os.Open(logPath)
	if errors.Is(err, os.ErrNotExist) {
		return c, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	s := bufio.NewScanner(f)
	for s.Scan() {
		if strings.TrimSpace(s.Text()) != "" {
			c.used++
		}
	}
	return c, s.Err()
}

// get fetches url and returns the status and body. A 404 is returned, not an
// error. 403, 429 and 503 return errBlocked; so do three failures in a row.
func (c *client) get(url string) (int, []byte, error) {
	if c.used >= maxRequests {
		return 0, nil, errBudget
	}
	if wait := minGap - time.Since(c.last); wait > 0 {
		time.Sleep(wait)
	}
	c.last = time.Now()
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := c.http.Do(req)
	c.used++
	status := 0
	var body []byte
	if err == nil {
		status = resp.StatusCode
		body, err = io.ReadAll(io.LimitReader(resp.Body, 20<<20))
		resp.Body.Close()
	}
	if logErr := c.log(status, url); logErr != nil {
		return status, nil, logErr
	}
	switch {
	case status == http.StatusForbidden || status == http.StatusTooManyRequests || status == http.StatusServiceUnavailable:
		return status, nil, fmt.Errorf("%w (HTTP %d on %s)", errBlocked, status, url)
	case err != nil || status >= 500:
		c.fails++
		if err == nil {
			err = fmt.Errorf("HTTP %d", status)
		}
		if c.fails >= 3 {
			return status, nil, fmt.Errorf("%w (3 failures in a row): %w", errBlocked, err)
		}
		return status, nil, fmt.Errorf("get %s: %w", url, err)
	}
	c.fails = 0
	return status, body, nil
}

func (c *client) log(status int, url string) error {
	if err := os.MkdirAll(filepath.Dir(c.logPath), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(c.logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(f, "%s\t%d\t%s\n", time.Now().UTC().Format(time.RFC3339), status, url)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}

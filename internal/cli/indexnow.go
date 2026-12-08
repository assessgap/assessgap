package cli

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/assessgap/assessgap/internal/web"
)

// IndexNow tells Bing, Yandex and the other IndexNow engines which pages
// changed, so a township's new dates are crawled in hours, not weeks (growth
// plan §5 item 1). The key is public by design: the site serves it at
// /<key>.txt, which proves the submitter controls the host.

const (
	indexNowEndpoint = "https://api.indexnow.org/indexnow"
	// indexNowBatch is the protocol's limit of URLs per request.
	indexNowBatch = 10000
)

// indexNowBody is the protocol's JSON request.
type indexNowBody struct {
	Host        string   `json:"host"`
	Key         string   `json:"key"`
	KeyLocation string   `json:"keyLocation"`
	URLList     []string `json:"urlList"`
}

func runIndexNow(ctx context.Context, env *Env, args []string) error {
	fs := newFlags(env, "indexnow", "[flags] [URL...]")
	host := fs.String("host", "assessgap.com", "the site's host; every URL must be on it")
	from := fs.String("from", "", "read URLs from this file, one per line")
	sitemap := fs.String("sitemap", "", "take URLs from this sitemap (a file or an http(s) URL)")
	since := fs.String("since", "", "with -sitemap, only URLs whose <lastmod> is on or after this date (YYYY-MM-DD)")
	endpoint := fs.String("endpoint", indexNowEndpoint, "the IndexNow endpoint")
	dry := fs.Bool("n", false, "print the URLs and the request instead of sending it")
	pos, err := parseArgs(fs, args)
	if err != nil {
		return err
	}
	urls := pos
	if *from != "" {
		b, err := os.ReadFile(*from)
		if err != nil {
			return err
		}
		urls = append(urls, urlLines(string(b))...)
	}
	if *sitemap != "" {
		got, err := sitemapURLs(ctx, *sitemap, *since)
		if err != nil {
			return err
		}
		urls = append(urls, got...)
	} else if *since != "" {
		return &exitError{code: 2, msg: "-since needs -sitemap"}
	}
	urls, err = checkURLs(urls, *host)
	if err != nil {
		return &exitError{code: 2, msg: err.Error()}
	}
	if len(urls) == 0 {
		fmt.Fprintln(env.Stderr, "assessgap indexnow: no URLs to submit")
		return nil
	}
	for start := 0; start < len(urls); start += indexNowBatch {
		body := indexNowBody{Host: *host, Key: web.IndexNowKey, KeyLocation: "https://" + *host + web.IndexNowKeyPath,
			URLList: urls[start:min(len(urls), start+indexNowBatch)]}
		if *dry {
			b, err := json.MarshalIndent(body, "", "  ")
			if err != nil {
				return err
			}
			fmt.Fprintf(env.Stdout, "POST %s\n%s\n", *endpoint, b)
			continue
		}
		if err := submitIndexNow(ctx, *endpoint, body); err != nil {
			return err
		}
		fmt.Fprintf(env.Stdout, "submitted %d URLs to %s\n", len(body.URLList), *endpoint)
	}
	return nil
}

// urlLines is a file's non-blank lines, trimmed, without # comments.
func urlLines(s string) []string {
	var out []string
	sc := bufio.NewScanner(strings.NewReader(s))
	for sc.Scan() {
		if l := strings.TrimSpace(sc.Text()); l != "" && !strings.HasPrefix(l, "#") {
			out = append(out, l)
		}
	}
	return out
}

// checkURLs keeps each URL once, in order, and rejects any that isn't an
// https URL on host: the protocol drops a whole request over one stray URL.
func checkURLs(urls []string, host string) ([]string, error) {
	var out []string
	for _, s := range urls {
		u, err := url.Parse(s)
		if err != nil || u.Scheme != "https" || u.Host != host {
			return nil, fmt.Errorf("%q isn't an https URL on %s", s, host)
		}
		if !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	return out, nil
}

// sitemapURLs reads a sitemap from a file or URL, and returns its URLs whose
// lastmod is on or after since ("" for all). A URL without a lastmod counts as
// changed only when since is "".
func sitemapURLs(ctx context.Context, src, since string) ([]string, error) {
	if since != "" {
		if _, err := time.Parse(time.DateOnly, since); err != nil {
			return nil, &exitError{code: 2, msg: "-since: want YYYY-MM-DD"}
		}
	}
	var b []byte
	var err error
	if strings.HasPrefix(src, "http://") || strings.HasPrefix(src, "https://") {
		b, err = fetchURL(ctx, src)
	} else {
		b, err = os.ReadFile(src)
	}
	if err != nil {
		return nil, err
	}
	var sm struct {
		URLs []struct {
			Loc     string `xml:"loc"`
			LastMod string `xml:"lastmod"`
		} `xml:"url"`
	}
	if err := xml.Unmarshal(b, &sm); err != nil {
		return nil, fmt.Errorf("sitemap %s: %w", src, err)
	}
	var out []string
	for _, u := range sm.URLs {
		// lastmod may carry a time; its first 10 characters are the date.
		if since == "" || (len(u.LastMod) >= 10 && u.LastMod[:10] >= since) {
			out = append(out, strings.TrimSpace(u.Loc))
		}
	}
	return out, nil
}

func fetchURL(ctx context.Context, u string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: %s", u, resp.Status)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 10<<20))
}

// submitIndexNow posts one batch. 200 and 202 are success (202: the key is
// still being checked); anything else is an error with the engine's reply.
func submitIndexNow(ctx context.Context, endpoint string, body indexNowBody) error {
	b, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusAccepted {
		return nil
	}
	msg, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
	return fmt.Errorf("POST %s: %s %s", endpoint, resp.Status, strings.TrimSpace(string(msg)))
}

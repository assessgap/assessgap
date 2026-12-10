// Package arcgis reads a public ArcGIS REST map layer page by page and writes
// each page as CSV, the format store.LoadRaw loads. It asks only for the
// fields it is given, pauses between requests, and stops at a request cap.
package arcgis

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

// ErrCap means a fetch would need more requests than its cap allows.
var ErrCap = errors.New("arcgis: request cap reached")

// Client queries one layer, for example
// https://maps.lakecountyil.gov/arcgis/rest/services/GISMapping/WABParcels/MapServer/12.
type Client struct {
	Layer     string
	HTTP      *http.Client
	UserAgent string
	PageSize  int           // the layer's maxRecordCount, 1,000 for Lake's
	Delay     time.Duration // pause between requests
	// MaxRequests caps the requests this client makes in all; 0 means no cap.
	MaxRequests int
	Log         func(string, ...any)

	requests int
}

// Requests is how many requests the client has made.
func (c *Client) Requests() int { return c.requests }

func (c *Client) get(ctx context.Context, q url.Values, out any) error {
	if c.MaxRequests > 0 && c.requests >= c.MaxRequests {
		return ErrCap
	}
	if c.requests > 0 && c.Delay > 0 {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(c.Delay):
		}
	}
	c.requests++
	q.Set("f", "json")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.Layer+"/query?"+q.Encode(), nil)
	if err != nil {
		return err
	}
	if c.UserAgent != "" {
		req.Header.Set("User-Agent", c.UserAgent)
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("arcgis: %s: %s", resp.Status, b)
	}
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	// ArcGIS reports query errors with a 200 and an "error" object.
	var e struct {
		Error *struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if json.Unmarshal(b, &e) == nil && e.Error != nil {
		return fmt.Errorf("arcgis: error %d: %s", e.Error.Code, e.Error.Message)
	}
	return json.Unmarshal(b, out)
}

// Count is how many features match where.
func (c *Client) Count(ctx context.Context, where string) (int, error) {
	var r struct {
		Count *int `json:"count"`
	}
	if err := c.get(ctx, url.Values{"where": {where}, "returnCountOnly": {"true"}}, &r); err != nil {
		return 0, err
	}
	if r.Count == nil {
		return 0, errors.New("arcgis: no count in the response")
	}
	return *r.Count, nil
}

// Page is one page of features: each feature's attributes, by field name.
type Page struct {
	Features []struct {
		Attributes map[string]any `json:"attributes"`
	} `json:"features"`
	ExceededTransferLimit bool `json:"exceededTransferLimit"`
}

// Fetch writes every feature matching where, with only fields, to
// dir/page-NNNN.csv, ordered by orderBy (a unique field, so pages don't
// overlap). It counts first and refuses a fetch that would need more pages
// than the cap leaves. It returns the rows written.
func (c *Client) Fetch(ctx context.Context, where string, fields []string, orderBy, dir string) (int, error) {
	n, err := c.Count(ctx, where)
	if err != nil {
		return 0, err
	}
	pages := int(math.Ceil(float64(n)/float64(c.PageSize))) + 1 // one more to see the end
	if c.MaxRequests > 0 && c.requests+pages > c.MaxRequests {
		return 0, fmt.Errorf("%w: %d features need %d pages, %d requests left", ErrCap, n, pages, c.MaxRequests-c.requests)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return 0, err
	}
	rows := 0
	for page := 0; ; page++ {
		var p Page
		q := url.Values{
			"where": {where}, "outFields": {joinFields(fields)}, "returnGeometry": {"false"},
			"orderByFields": {orderBy}, "resultOffset": {strconv.Itoa(rows)}, "resultRecordCount": {strconv.Itoa(c.PageSize)},
		}
		if err := c.retry(ctx, q, &p); err != nil {
			return rows, fmt.Errorf("page %d: %w", page, err)
		}
		if len(p.Features) == 0 {
			break
		}
		if err := writePage(filepath.Join(dir, fmt.Sprintf("page-%04d.csv", page)), fields, p); err != nil {
			return rows, err
		}
		rows += len(p.Features)
		if c.Log != nil && page%25 == 24 {
			c.Log("arcgis: %d of %d rows, %d requests", rows, n, c.requests)
		}
		if !p.ExceededTransferLimit && len(p.Features) < c.PageSize {
			break
		}
	}
	if rows != n {
		return rows, fmt.Errorf("arcgis: fetched %d rows, the layer counted %d", rows, n)
	}
	return rows, nil
}

// retry makes one request, and once more after a pause if it fails.
func (c *Client) retry(ctx context.Context, q url.Values, out any) error {
	err := c.get(ctx, q, out)
	if err == nil || errors.Is(err, ErrCap) || ctx.Err() != nil {
		return err
	}
	if c.Log != nil {
		c.Log("arcgis: retrying after %v", err)
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(5 * time.Second):
	}
	return c.get(ctx, q, out)
}

func joinFields(fs []string) string {
	b := make([]byte, 0, 512)
	for i, f := range fs {
		if i > 0 {
			b = append(b, ',')
		}
		b = append(b, f...)
	}
	return string(b)
}

// writePage writes the features' fields as CSV, in fields' order. A field
// the layer didn't return is an error: a renamed field must not load as
// empty.
func writePage(path string, fields []string, p Page) error {
	f, err := os.Create(path + ".tmp")
	if err != nil {
		return err
	}
	w := csv.NewWriter(f)
	if err := w.Write(fields); err != nil {
		f.Close()
		return err
	}
	rec := make([]string, len(fields))
	for _, ft := range p.Features {
		for i, name := range fields {
			v, ok := ft.Attributes[name]
			if !ok {
				f.Close()
				return fmt.Errorf("arcgis: the layer returned no field %q", name)
			}
			rec[i] = Text(v)
		}
		if err := w.Write(rec); err != nil {
			f.Close()
			return err
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(path+".tmp", path)
}

// Text writes an attribute value as text: "" for null, whole numbers without
// a decimal point, strings as they are.
func Text(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case float64:
		if x == math.Trunc(x) && math.Abs(x) < 1e15 {
			return strconv.FormatInt(int64(x), 10)
		}
		return strconv.FormatFloat(x, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(x)
	}
	return fmt.Sprint(v)
}

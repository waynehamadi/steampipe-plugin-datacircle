package datacircle

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
	"golang.org/x/text/unicode/norm"
)

// BaseURL is the API's address.
const BaseURL = "https://api.datacircle.dev/v1"

// Version is this plugin's version, sent in each call's User-Agent.
const Version = "0.1.0"

var httpClient = &http.Client{Timeout: 30 * time.Second}

// pace keeps the plugin's calls a second apart: the API takes 60 calls a minute from one address, and a search of an
// API's plans pages through 50 at a time.
var pace struct {
	sync.Mutex
	next time.Time
}

func wait(ctx context.Context) error {
	pace.Lock()
	at := pace.next
	if now := time.Now(); at.Before(now) {
		at = now
	}
	pace.next = at.Add(time.Second)
	pace.Unlock()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(time.Until(at)):
		return nil
	}
}

func base(d *plugin.QueryData) string {
	config := GetConfig(d.Connection)
	if config.BaseURL != nil && *config.BaseURL != "" {
		return strings.TrimRight(*config.BaseURL, "/")
	}
	return BaseURL
}

// get calls one path of the connection's API and decodes its JSON into out. A 429 is waited for once, a minute at most. A refusal
// is an error in the API's own words, with every slug when a slug was unknown.
func get(ctx context.Context, d *plugin.QueryData, path string, q url.Values, out any) error {
	return call(ctx, base(d), path, q, out)
}

func call(ctx context.Context, baseURL, path string, q url.Values, out any) error {
	u := baseURL + path
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	for try := 0; ; try++ {
		if err := wait(ctx); err != nil {
			return err
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			return err
		}
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", "steampipe-plugin-datacircle/"+Version)
		res, err := httpClient.Do(req)
		if err != nil {
			return fmt.Errorf("Datacircle's API could not be reached: %w", err)
		}
		body, err := io.ReadAll(res.Body)
		res.Body.Close()
		if err != nil {
			return fmt.Errorf("Datacircle's API: %w", err)
		}
		if res.StatusCode == http.StatusTooManyRequests && try == 0 {
			after, _ := strconv.Atoi(res.Header.Get("Retry-After"))
			if after < 1 || after > 60 {
				after = 60
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Duration(after) * time.Second):
			}
			continue
		}
		if res.StatusCode != http.StatusOK {
			var refusal struct {
				Error string   `json:"error"`
				Slugs []string `json:"slugs"`
			}
			if json.Unmarshal(body, &refusal) != nil || refusal.Error == "" {
				refusal.Error = res.Status
			}
			if len(refusal.Slugs) > 0 {
				refusal.Error += "; the slugs: " + strings.Join(refusal.Slugs, ", ")
			}
			return fmt.Errorf("Datacircle's API answered %d: %s", res.StatusCode, refusal.Error)
		}
		if err := json.Unmarshal(body, out); err != nil {
			return fmt.Errorf("Datacircle's API gave no JSON: %w", err)
		}
		return nil
	}
}

// slugify is the API's rule for a slug: the name in lowercase letters and digits, the rest a hyphen.
func slugify(s string) string {
	var b strings.Builder
	dash := false
	for _, r := range norm.NFKD.String(strings.ToLower(strings.TrimSpace(s))) {
		switch {
		case unicode.Is(unicode.Mn, r):
		case r < 128 && (unicode.IsLetter(r) || unicode.IsDigit(r)):
			if dash && b.Len() > 0 {
				b.WriteByte('-')
			}
			dash = false
			b.WriteRune(r)
		default:
			dash = true
		}
	}
	return b.String()
}

// limit is the SQL query's limit, from 1 to high, or high when it has none.
func limit(d *plugin.QueryData, high int64) int64 {
	if d.QueryContext.Limit != nil && *d.QueryContext.Limit > 0 && *d.QueryContext.Limit < high {
		return *d.QueryContext.Limit
	}
	return high
}

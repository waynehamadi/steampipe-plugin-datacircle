package datacircle

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func stub(t *testing.T, handler http.HandlerFunc) string {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return server.URL + "/v1"
}

func TestCallDecodesAndSendsQuery(t *testing.T) {
	var seen string
	base := stub(t, func(w http.ResponseWriter, r *http.Request) {
		seen = r.URL.Path + "?" + r.URL.RawQuery + " " + r.Header.Get("User-Agent")
		w.Write([]byte(`{"total": 1, "plans": [{"provider": "Hunter", "rank": 1}]}`))
	})
	var answer struct {
		Total int              `json:"total"`
		Plans []map[string]any `json:"plans"`
	}
	if err := call(context.Background(), base, "/plans", url.Values{"api": {"email-finder"}, "limit": {"3"}}, &answer); err != nil {
		t.Fatal(err)
	}
	if answer.Total != 1 || answer.Plans[0]["provider"] != "Hunter" {
		t.Fatalf("answer %+v", answer)
	}
	if seen != "/v1/plans?api=email-finder&limit=3 steampipe-plugin-datacircle/"+Version {
		t.Fatalf("seen %q", seen)
	}
}

func TestRefusalInTheAPIsWords(t *testing.T) {
	base := stub(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error": "no API has the slug nope", "slugs": ["email-finder", "linkedin-profile"]}`))
	})
	err := call(context.Background(), base, "/apis/nope/best", nil, &struct{}{})
	want := "Datacircle's API answered 404: no API has the slug nope; the slugs: email-finder, linkedin-profile"
	if err == nil || err.Error() != want {
		t.Fatalf("err %v", err)
	}
	down := stub(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusServiceUnavailable) })
	if err := call(context.Background(), down, "/apis", nil, &struct{}{}); err == nil || !strings.Contains(err.Error(), "answered 503: 503 Service Unavailable") {
		t.Fatalf("err %v", err)
	}
	if err := call(context.Background(), "http://127.0.0.1:9/v1", "/apis", nil, &struct{}{}); err == nil || !strings.Contains(err.Error(), "could not be reached") {
		t.Fatalf("err %v", err)
	}
}

func TestOneWaitOn429(t *testing.T) {
	var calls atomic.Int32
	base := stub(t, func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 || strings.Contains(r.URL.RawQuery, "always") {
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(http.StatusTooManyRequests)
			w.Write([]byte(`{"error": "slow down"}`))
			return
		}
		w.Write([]byte(`[]`))
	})
	start := time.Now()
	var apis []map[string]any
	if err := call(context.Background(), base, "/apis", nil, &apis); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 2 || time.Since(start) < time.Second {
		t.Fatalf("calls %d in %s", calls.Load(), time.Since(start))
	}
	err := call(context.Background(), base, "/plans", url.Values{"query": {"always"}}, &apis)
	if err == nil || !strings.Contains(err.Error(), "answered 429: slow down") {
		t.Fatalf("err %v", err)
	}
}

func TestCallsASecondApart(t *testing.T) {
	base := stub(t, func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`[]`)) })
	var apis []map[string]any
	call(context.Background(), base, "/apis", nil, &apis)
	start := time.Now()
	for i := 0; i < 2; i++ {
		if err := call(context.Background(), base, "/apis", nil, &apis); err != nil {
			t.Fatal(err)
		}
	}
	if elapsed := time.Since(start); elapsed < 1900*time.Millisecond {
		t.Fatalf("two calls in %s", elapsed)
	}
}

func TestSlugify(t *testing.T) {
	for given, want := range map[string]string{"Bright Data": "bright-data", " Email  Finder ": "email-finder",
		"email-finder": "email-finder", "Société Générale": "societe-generale", "": "", "--": ""} {
		if got := slugify(given); got != want {
			t.Errorf("slugify(%q) = %q, want %q", given, got, want)
		}
	}
}

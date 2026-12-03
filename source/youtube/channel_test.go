package youtube

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestChannelFetch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Goog-Api-Key") != "k" {
			t.Errorf("missing api key header")
		}
		switch r.URL.Path + "?" + r.URL.Query().Get("playlistId") + r.URL.Query().Get("id") {
		case "/playlistItems?UUabc":
			w.Write([]byte(`{"items":[
			 {"contentDetails":{"videoId":"new1","videoPublishedAt":"2026-12-03T10:00:00Z"}},
			 {"contentDetails":{"videoId":"short1","videoPublishedAt":"2026-12-03T09:00:00Z"}},
			 {"contentDetails":{"videoId":"live1","videoPublishedAt":"2026-12-03T08:00:00Z"}},
			 {"contentDetails":{"videoId":"old1","videoPublishedAt":"2026-11-01T08:00:00Z"}}],
			 "nextPageToken":"never-read"}`))
		case "/playlistItems?UUSHabc":
			w.Write([]byte(`{"items":[{"contentDetails":{"videoId":"short1","videoPublishedAt":"2026-12-03T09:00:00Z"}}]}`))
		case "/videos?new1,live1":
			w.Write([]byte(`{"items":[
			 {"id":"new1","snippet":{"title":"Заглавие","publishedAt":"2026-12-03T10:00:00Z","liveBroadcastContent":"none",
			   "tags":["Бюджет"],"thumbnails":{"high":{"url":"h.jpg"}}},"contentDetails":{"duration":"PT1H2M3S"}},
			 {"id":"live1","snippet":{"title":"На живо","liveBroadcastContent":"live"},"contentDetails":{"duration":"P0D"}}]}`))
		default:
			t.Errorf("unexpected request %s", r.URL)
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	ch := &Channel{Client: &Client{HTTP: srv.Client(), BaseURL: srv.URL, APIKey: "k"}, ChannelID: "UCabc", Title: "Test"}
	items, err := ch.Fetch(context.Background(), time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].ExternalID != "new1" {
		t.Fatalf("got %+v, want only new1", items)
	}
	if got, want := items[0].Duration, time.Hour+2*time.Minute+3*time.Second; got != want {
		t.Errorf("duration %v, want %v", got, want)
	}
	if items[0].Thumbnail != "h.jpg" || items[0].Tags[0] != "Бюджет" {
		t.Errorf("thumbnail/tags wrong: %+v", items[0])
	}
}

func TestParseDuration(t *testing.T) {
	for in, want := range map[string]time.Duration{
		"PT45S": 45 * time.Second, "PT1H2M3S": time.Hour + 2*time.Minute + 3*time.Second,
		"P1DT2H": 26 * time.Hour, "P0D": 0, "PT10M": 10 * time.Minute,
	} {
		got, err := ParseDuration(in)
		if err != nil || got != want {
			t.Errorf("ParseDuration(%q) = %v, %v; want %v", in, got, err, want)
		}
	}
	for _, bad := range []string{"", "P", "PT", "1H", "PT1.5S"} {
		if _, err := ParseDuration(bad); err == nil {
			t.Errorf("ParseDuration(%q) should fail", bad)
		}
	}
}

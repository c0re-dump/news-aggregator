// Command fetch prints the new uploads of one YouTube channel as JSON.
// It is a manual test tool for the youtube source; nothing is stored.
//
//	YOUTUBE_API_KEY=... go run ./cmd/fetch -channel UCgGUFNM1VuzCSZlcJCTBZpA -since 24h
package main

import (
	"context"
	"encoding/json"
	"flag"
	"log"
	"os"
	"time"

	"github.com/c0re-dump/news-aggregator/source/youtube"
)

func main() {
	channelID := flag.String("channel", "", "YouTube channel id (starts with UC)")
	since := flag.Duration("since", 24*time.Hour, "how far back to read")
	flag.Parse()

	key := os.Getenv("YOUTUBE_API_KEY")
	if *channelID == "" || key == "" {
		log.Fatal("usage: YOUTUBE_API_KEY=... fetch -channel UC... [-since 24h]")
	}

	ctx := context.Background()
	ch := &youtube.Channel{Client: youtube.NewClient(key), ChannelID: *channelID, Title: *channelID}
	items, err := ch.Fetch(ctx, time.Now().Add(-*since))
	if err != nil {
		log.Fatal(err)
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(items); err != nil {
		log.Fatal(err)
	}
}

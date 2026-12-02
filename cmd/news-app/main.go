// Command news-app collects videos from Bulgarian TV news channels on
// YouTube, sorts them with Claude and shows them in a web page.
//
// It is one binary with subcommands, each run as its own process:
//
//	news-app serve     the web server (step 2)
//	news-app refresh   fetch new videos and classify them (step 3)
//	news-app segment   split long shows into timed parts (step 4)
//	news-app check     load the settings, channels and database, print a summary
//
// The Go version is being written in steps next to the Python one; see
// docs/go-rewrite.md. Until a step is done, its subcommand says so and exits.
package main

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/c0re-dump/news-aggregator/internal/config"
	"github.com/c0re-dump/news-aggregator/internal/db"
)

const usage = `usage: news-app <command> [flags]

commands:
  check      load settings, channels.toml and the database, and print a summary
  serve      run the web server                        (not ported yet: step 2)
  refresh    fetch new videos and classify them        (not ported yet: step 3)
  reclassify classify every video again                (not ported yet: step 3)
  segment    split long shows into timed parts         (not ported yet: step 4)
  resolve    find the channel ID for a @handle         (not ported yet: step 3)

Settings come from environment variables and an optional .env file in the
working directory. See README.md.
`

func main() {
	if err := run(context.Background(), os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "news-app:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, out io.Writer) error {
	if len(args) == 0 {
		fmt.Fprint(os.Stderr, usage)
		return errors.New("missing command")
	}
	cmd, args := args[0], args[1:]
	switch cmd {
	case "check":
		return runCheck(ctx, args, out)
	case "serve", "refresh", "reclassify", "segment", "resolve":
		return fmt.Errorf("%s is not ported to Go yet; use the Python version (uv run news-app %s)", cmd, cmd)
	case "-h", "-help", "--help", "help":
		fmt.Fprint(out, usage)
		return nil
	default:
		fmt.Fprint(os.Stderr, usage)
		return fmt.Errorf("unknown command %q", cmd)
	}
}

func runCheck(ctx context.Context, args []string, out io.Writer) error {
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	envFile := fs.String("env", ".env", "path of the .env file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	cfg, err := config.Load(*envFile)
	if err != nil {
		return err
	}
	channels, err := config.LoadChannels(cfg.ChannelsFile)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "channels (%s): %d enabled\n", cfg.ChannelsFile, len(channels))
	for _, c := range channels {
		fmt.Fprintf(out, "  %s  %s\n", c.ID, c.Name)
	}
	fmt.Fprintf(out, "model: %s  youtube key: %v  no llm: %v\n", cfg.Model, cfg.YouTubeAPIKey != "", cfg.NoLLM)

	conn, err := db.Open(cfg.DBPath)
	if err != nil {
		return err
	}
	defer conn.Close()
	fmt.Fprintf(out, "database: %s\n", cfg.DBPath)
	for _, q := range []struct{ label, sql string }{
		{"videos", `SELECT COUNT(*) FROM videos`},
		{"  shorts", `SELECT COUNT(*) FROM videos WHERE is_short = 1`},
		{"  not classified", `SELECT COUNT(*) FROM videos WHERE category IS NULL OR show IS NULL`},
		{"segments", `SELECT COUNT(*) FROM segments`},
		{"split shows", `SELECT COUNT(*) FROM show_jobs WHERE status = 'done'`},
	} {
		n, err := count(ctx, conn, q.sql)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "  %-18s %d\n", q.label+":", n)
	}
	return nil
}

func count(ctx context.Context, conn *sql.DB, query string) (int, error) {
	var n int
	err := conn.QueryRowContext(ctx, query).Scan(&n)
	return n, err
}

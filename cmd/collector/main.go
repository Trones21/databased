// Command databased-collector runs one collection pass over all configured
// sources, then exits. Run it from cron, a container, a CI job, or locally.
package main

import (
	"context"
	"flag"
	"log/slog"
	"os"

	"github.com/databased/databased/internal/collector"
	"github.com/databased/databased/internal/config"
	"github.com/databased/databased/internal/secrets"
	"github.com/databased/databased/internal/store"
)

func main() {
	configPath := flag.String("config", env("SOURCES_CONFIG_PATH", "examples/config.local.json"), "path to sources config JSON")
	centralURL := flag.String("central-db", os.Getenv("CENTRAL_DB_URL"), "central metrics database URL")
	validate := flag.Bool("validate", false, "validate the sources config and exit, without connecting to any database")
	flag.Parse()

	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	sources, err := config.Load(*configPath)
	if err != nil {
		log.Error("load config", "error", err)
		os.Exit(1)
	}

	// Pre-deploy check: config parses, required fields are present (config.Load
	// validated those), and every source has resolvable credentials. Connects to
	// nothing — safe to run anywhere before a deploy.
	if *validate {
		bad := 0
		for _, s := range sources {
			if s.SecretID == "" && s.Username == "" {
				log.Error("source has no credentials",
					"source", s.SourceName,
					"hint", "set secret_id (production) or username/password (local dev)")
				bad++
			}
		}
		if bad > 0 {
			log.Error("config invalid", "sources", len(sources), "problems", bad)
			os.Exit(1)
		}
		log.Info("config valid — all sources have required fields and credentials", "sources", len(sources))
		return
	}

	if *centralURL == "" {
		log.Error("CENTRAL_DB_URL (or -central-db) is required")
		os.Exit(1)
	}

	ctx := context.Background()
	st, err := store.Open(ctx, *centralURL)
	if err != nil {
		log.Error("open central db", "error", err)
		os.Exit(1)
	}
	defer st.Close()

	res, err := collector.Run(ctx, st, secrets.NewAWSResolver(), sources, log)
	if err != nil {
		log.Error("collection run failed", "error", err)
		os.Exit(1)
	}
	if res.Failed > 0 {
		os.Exit(2) // partial success: succeeded for some, failed for others
	}
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

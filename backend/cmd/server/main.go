// Command server is the pg_timetable Studio HTTP server (binary: pgtt_gui).
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/cybertec-postgresql/pg_timetable-studio/internal/alerts"
	"github.com/cybertec-postgresql/pg_timetable-studio/internal/api"
	"github.com/cybertec-postgresql/pg_timetable-studio/internal/auth"
	"github.com/cybertec-postgresql/pg_timetable-studio/internal/config"
	"github.com/cybertec-postgresql/pg_timetable-studio/internal/control"
	"github.com/cybertec-postgresql/pg_timetable-studio/internal/db"
	"github.com/cybertec-postgresql/pg_timetable-studio/internal/llm"
	"github.com/cybertec-postgresql/pg_timetable-studio/internal/timetable"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg := config.Load()
	log.Printf("pgtt_gui %s starting · addr=%s · control_db=%t", api.Version, cfg.Addr, cfg.ControlDSN != "")

	llmClient := llm.New(llm.Config{BaseURL: cfg.LLMBaseURL, Model: cfg.LLMModel, Key: cfg.LLMKey})
	log.Printf("AI assistant: enabled=%t · model=%s · gateway=%s", llmClient.Enabled(), cfg.LLMModel, cfg.LLMBaseURL)

	var deps api.Deps
	if cfg.ControlDSN == "" {
		log.Printf("warning: PGTT_GUI_CONTROL_DSN is empty — running the dev shell without the control database")
	} else {
		if cfg.Secret == "" {
			log.Fatalf("PGTT_GUI_SECRET must be set when a control database is configured (it encrypts stored DSNs)")
		}
		pool, err := db.NewPool(ctx, cfg.ControlDSN)
		if err != nil {
			log.Fatalf("control database: %v", err)
		}
		defer pool.Close()

		store := control.NewStore(pool, cfg.Secret)
		if err := store.Bootstrap(ctx); err != nil {
			log.Fatalf("bootstrap timetable_gui: %v", err)
		}

		users, err := store.CountUsers(ctx)
		if err != nil {
			log.Fatalf("control database: %v", err)
		}
		log.Printf("timetable_gui ready · %d user(s)", users)
		if users == 0 {
			if cfg.AdminEmail != "" && cfg.AdminPassword != "" {
				if _, err := store.CreateUser(ctx, cfg.AdminEmail, "Administrator", "admin", cfg.AdminPassword); err != nil {
					log.Fatalf("seed initial admin: %v", err)
				}
				log.Printf("created initial admin %q from PGTT_GUI_ADMIN_*", cfg.AdminEmail)
			} else {
				log.Printf("no users yet — create the first admin via POST /api/auth/setup, or set PGTT_GUI_ADMIN_EMAIL/PASSWORD")
			}
		}

		clients := timetable.NewClients(store)
		defer clients.Close()
		deps = api.Deps{
			Auth:    auth.NewManager(store, cfg.SessionTTL, cfg.CookieSecure),
			Store:   store,
			Clients: clients,
			LLM:     llmClient,
		}

		// Background failure-alerting poller (watches each installation for new failures).
		go alerts.New(store, clients).Run(ctx)
	}

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           api.NewRouter(cfg, deps),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("listening on http://localhost%s", cfg.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("listen: %v", err)
		}
	}()

	<-ctx.Done()
	log.Printf("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown: %v", err)
	}
}

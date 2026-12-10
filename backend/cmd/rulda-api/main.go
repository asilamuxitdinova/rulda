// Command rulda-api is Rulda's backend: one binary that serves the API and,
// optionally, the landing page.
//
//	rulda-api                  run the HTTP server
//	rulda-api export-signups   print all pilot sign-ups as CSV to stdout
package main

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"rulda/backend/internal/config"
	"rulda/backend/internal/httpapi"
	"rulda/backend/internal/store"
)

func main() {
	// JSON logs on stdout: journald stores them and `journalctl -u rulda-api` shows them.
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	var err error
	switch {
	case len(os.Args) == 1:
		err = serve(log)
	case len(os.Args) == 2 && os.Args[1] == "export-signups":
		err = exportSignups()
	default:
		fmt.Fprintln(os.Stderr, "usage: rulda-api [export-signups]")
		os.Exit(2)
	}
	if err != nil {
		log.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func serve(log *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	// Stop cleanly on Ctrl+C and on `systemctl stop` (SIGTERM).
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	st, err := store.Open(ctx, cfg.DBPath)
	if err != nil {
		return err
	}
	defer st.Close()

	srv := &http.Server{
		Addr: cfg.Addr,
		Handler: httpapi.NewHandler(httpapi.Options{
			Store:            st,
			Logger:           log,
			FrontendDir:      cfg.FrontendDir,
			TrustProxy:       cfg.TrustProxy,
			SignupsPerMinute: cfg.SignupsPerMinute,
		}),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Info("listening", "addr", cfg.Addr, "db", cfg.DBPath, "frontend", cfg.FrontendDir)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
		log.Info("shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown: %w", err)
		}
	}
	return nil
}

func exportSignups() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if _, err := os.Stat(cfg.DBPath); err != nil {
		return fmt.Errorf("database %s: %w", cfg.DBPath, err)
	}
	st, err := store.Open(context.Background(), cfg.DBPath)
	if err != nil {
		return err
	}
	defer st.Close()

	signups, err := st.ListSignups(context.Background())
	if err != nil {
		return err
	}

	w := csv.NewWriter(os.Stdout)
	_ = w.Write([]string{"id", "contact", "kind", "created_at"})
	for _, s := range signups {
		_ = w.Write([]string{
			strconv.FormatInt(s.ID, 10),
			s.Contact,
			s.Kind,
			s.CreatedAt.Format(time.RFC3339),
		})
	}
	w.Flush()
	return w.Error()
}

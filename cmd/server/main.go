// Command server runs the Maze API and serves the Play and Studio apps.
package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/mondial7/maze/engine"
	"github.com/mondial7/maze/server/ai"
	"github.com/mondial7/maze/server/ai/providers"
	"github.com/mondial7/maze/server/api"
	"github.com/mondial7/maze/server/store"
)

type config struct {
	Addr        string
	DB          string
	Token       string
	CORSOrigins []string
	PlayDir     string
	StudioDir   string
}

func loadConfig(getenv func(string) string) config {
	c := config{
		Addr:      getenv("MAZE_ADDR"),
		DB:        getenv("MAZE_DB"),
		Token:     getenv("MAZE_TOKEN"),
		PlayDir:   getenv("MAZE_PLAY_DIR"),
		StudioDir: getenv("MAZE_STUDIO_DIR"),
	}
	if c.Addr == "" {
		c.Addr = ":8080"
	}
	if c.DB == "" {
		c.DB = "maze.db"
	}
	for _, o := range strings.Split(getenv("MAZE_CORS_ORIGINS"), ",") {
		if o = strings.TrimSpace(o); o != "" {
			c.CORSOrigins = append(c.CORSOrigins, o)
		}
	}
	return c
}

// newID returns a random version 4 UUID, the same form the apps use for their ids.
func newID() string {
	var b [16]byte
	_, _ = rand.Read(b[:]) // crypto/rand.Read never fails
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// setup opens the store, builds the configured AI roles and starts the batch runner.
// stop closes everything setup opened.
func setup(ctx context.Context, cfg config, getenv func(string) string, log *slog.Logger) (http.Handler, func(), error) {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	roles, err := providers.RolesFromEnv(getenv, nil)
	if err != nil {
		return nil, nil, err
	}
	st, err := store.Open(cfg.DB)
	if err != nil {
		return nil, nil, err
	}
	d := api.Deps{
		Store: st, Token: cfg.Token, CORSOrigins: cfg.CORSOrigins,
		PlayDir: cfg.PlayDir, StudioDir: cfg.StudioDir,
		Now: time.Now, NewID: newID, Log: log,
	}
	// Roles are set only when configured, so a missing one stays a nil interface (503).
	if roles.Brief != nil {
		d.Briefer = ai.NewBriefer(roles.Brief, ai.GenerateCheck)
	}
	if roles.Design != nil {
		d.Designer = ai.NewDesigner(roles.Design)
	}
	var critic *ai.Critic
	if roles.Critic != nil {
		critic = ai.NewCritic(roles.Critic)
		d.Critic = critic
	}
	stop := func() { st.Close() }
	if roles.Batch != nil {
		deps := ai.BatchDeps{
			Queue: st, Briefer: ai.NewBriefer(roles.Batch, ai.GenerateCheck),
			Generate: engine.Generate, NewID: newID, Now: time.Now,
		}
		if critic != nil {
			deps.Critic = critic
		}
		batch := ai.NewBatch(deps)
		batch.Start(ctx)
		d.Batcher = batch
		stop = func() { batch.Stop(); st.Close() }
	}
	return api.New(d), stop, nil
}

func main() {
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	if err := run(log); err != nil {
		log.Error("server stopped", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	cfg := loadConfig(os.Getenv)
	if cfg.Token == "" {
		log.Warn("MAZE_TOKEN is not set: owner endpoints will refuse every request")
	}
	h, stop, err := setup(ctx, cfg, os.Getenv, log)
	if err != nil {
		return err
	}
	defer stop()

	srv := &http.Server{Addr: cfg.Addr, Handler: h, ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute}
	errc := make(chan error, 1)
	go func() {
		log.Info("listening", "addr", cfg.Addr, "db", cfg.DB)
		errc <- srv.ListenAndServe()
	}()
	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	log.Info("shutting down")
	shutdownCtx, done := context.WithTimeout(context.Background(), 15*time.Second)
	defer done()
	if err := srv.Shutdown(shutdownCtx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

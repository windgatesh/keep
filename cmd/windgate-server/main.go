package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/windgatesh/server/server"
	"github.com/windgatesh/server/server/db"
	"github.com/windgatesh/server/web"
)

const (
	databaseName = "windgate.db"
	dataMode     = 0o700
	readTimeout  = 90 * time.Second
	headTimeout  = 10 * time.Second
	stopTimeout  = 10 * time.Second
	askTimeout   = 3 * time.Second

	usage = `windgate-server syncs Windgate between devices.

  windgate-server                            run the server
  windgate-server user list                  list the accounts
  windgate-server user add <name>            add an account
  windgate-server user password <name>       change a password and sign out its devices
  windgate-server user code <name>           forget an authenticator app, to set up another
  windgate-server user remove <name>         delete an account and its vault
  windgate-server member list                list who signed in with a provider
  windgate-server member remove <id>         sign out a member and delete their vault
  windgate-server admin list                 list who can change everything
  windgate-server admin add <email>          make a person admin
  windgate-server admin remove <email>       take admin away from a person
  windgate-server health                     check that the server answers`
)

var (
	errUsage = errors.New(usage)
	version  = "dev"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		stop()
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	if len(args) > 0 && args[0] != "user" && args[0] != "member" && args[0] != "admin" && args[0] != "health" {
		return errUsage
	}

	config, err := server.LoadConfig(os.Getenv)

	if err != nil {
		return err
	}

	if len(args) > 0 && args[0] == "health" {
		return health(ctx, config.Listen)
	}

	if err := os.MkdirAll(config.Data, dataMode); err != nil {
		return fmt.Errorf("data: %w", err)
	}

	pool, err := db.Open(ctx, filepath.Join(config.Data, databaseName))

	if err != nil {
		return err
	}

	defer pool.Close()

	if len(args) > 0 && args[0] == "admin" {
		return manageAdmins(ctx, server.NewAdmins(pool), args[1:])
	}

	if len(args) > 0 && args[0] == "member" {
		return manageMembers(ctx, server.NewMembers(pool, config.URL), args[1:])
	}

	if len(args) > 0 {
		return manageUsers(ctx, server.NewAccounts(pool, config.URL), args[1:])
	}

	return serve(ctx, config, pool)
}

func serve(ctx context.Context, config server.Config, pool *sql.DB) error {
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	vaults, err := server.New(ctx, server.Options{Config: config, Pool: pool, Log: log, Web: web.Files(), Version: version})

	if err != nil {
		return err
	}

	listener := &http.Server{Addr: config.Listen, Handler: vaults.Handler(), ReadHeaderTimeout: headTimeout, ReadTimeout: readTimeout, WriteTimeout: readTimeout}
	failed := make(chan error, 1)

	go func() { failed <- listener.ListenAndServe() }()
	go vaults.CheckProviders()

	log.Info("server: ready", slog.String("address", config.URL), slog.String("listen", config.Listen))
	vaults.AnnounceSetup()

	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}

	stopping, cancel := context.WithTimeout(context.Background(), stopTimeout)
	defer cancel()
	return listener.Shutdown(stopping)
}

func health(ctx context.Context, listen string) error {
	_, port, err := net.SplitHostPort(listen)

	if err != nil {
		return fmt.Errorf("health: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, askTimeout)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://127.0.0.1:"+port+"/healthz", nil)

	if err != nil {
		return fmt.Errorf("health: %w", err)
	}

	response, err := http.DefaultClient.Do(request)

	if err != nil {
		return fmt.Errorf("health: %w", err)
	}

	defer response.Body.Close()

	if response.StatusCode != http.StatusNoContent {
		return fmt.Errorf("health: %s", response.Status)
	}

	return nil
}

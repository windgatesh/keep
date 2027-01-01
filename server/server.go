package server

import (
	"context"
	"crypto"
	"database/sql"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/go-jose/go-jose/v4"

	"github.com/windgatesh/server/server/db/gen"
)

const (
	pathInfo      = "/v1/info"
	pathVault     = "/v1/vault"
	pathHealth    = "/healthz"
	pathDiscovery = "/.well-known/openid-configuration"
	pathKeys      = "/oauth/keys"
	pathAuthorize = "/oauth/authorize"
	pathToken     = "/oauth/token"
	pathRevoke    = "/oauth/revoke"
	pathCallback  = "/oauth/callback"
)

type Options struct {
	Config Config
	Pool   *sql.DB
	Log    *slog.Logger
	Now    func() time.Time
}

type Server struct {
	config    Config
	policy    policy
	log       *slog.Logger
	now       func() time.Time
	queries   *gen.Queries
	accounts  *Accounts
	key       jose.JSONWebKey
	own       *oidc.IDTokenVerifier
	upstreams map[string]*upstream

	mu      sync.Mutex
	codes   map[string]grant
	pending map[string]pending
}

func New(ctx context.Context, options Options) (*Server, error) {
	if _, known := policies[options.Config.Mode]; !known {
		options.Config.Mode = Personal
	}

	server := &Server{
		config:    options.Config,
		policy:    policies[options.Config.Mode],
		log:       options.Log,
		now:       options.Now,
		queries:   gen.New(options.Pool),
		accounts:  NewAccounts(options.Pool, options.Config.URL),
		upstreams: map[string]*upstream{},
		codes:     map[string]grant{},
		pending:   map[string]pending{},
	}

	if server.now == nil {
		server.now = time.Now
	}

	server.accounts.now = server.now
	key, err := loadSigningKey(ctx, server.queries)

	if err != nil {
		return nil, err
	}

	public := key.Public()
	server.key = key
	server.own = oidc.NewVerifier(options.Config.URL, &oidc.StaticKeySet{PublicKeys: []crypto.PublicKey{public.Key}}, &oidc.Config{
		SkipClientIDCheck:    true,
		SupportedSigningAlgs: []string{oidc.ES256},
		Now:                  server.now,
	})

	for _, provider := range options.Config.Providers {
		server.upstreams[provider.client()] = newUpstream(provider, options.Config.URL+pathCallback, server.now)
	}

	return server, nil
}

func (server *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET "+pathHealth, func(writer http.ResponseWriter, _ *http.Request) { writer.WriteHeader(http.StatusNoContent) })
	mux.HandleFunc("GET "+pathInfo, server.info)
	mux.HandleFunc("GET "+pathVault, server.getVault)
	mux.HandleFunc("PUT "+pathVault, server.putVault)
	mux.HandleFunc("GET "+pathDiscovery, server.discovery)
	mux.HandleFunc("GET "+pathKeys, server.publicKeys)
	mux.HandleFunc("GET "+pathAuthorize, server.authorize)
	mux.HandleFunc("POST "+pathAuthorize, server.login)
	mux.HandleFunc("GET "+pathCallback, server.callback)
	mux.HandleFunc("POST "+pathToken, server.token)
	mux.HandleFunc("POST "+pathRevoke, server.revoke)
	return mux
}

func (server *Server) CheckProviders() {
	for _, provider := range server.config.Providers {
		log := server.log.With(slog.String("provider", provider.ID))

		if _, err := server.upstreams[provider.client()].connect(); err != nil {
			log.Warn("server: the provider isn't ready", slog.Any("error", err))
			continue
		}

		log.Info("server: the provider is ready")
	}
}

func (server *Server) info(writer http.ResponseWriter, _ *http.Request) {
	type choice struct {
		Name     string `json:"name"`
		Issuer   string `json:"issuer"`
		ClientID string `json:"clientId"`
	}

	choices := []choice{}

	for _, provider := range server.config.Providers {
		choices = append(choices, choice{Name: provider.Name, Issuer: server.config.URL, ClientID: provider.client()})
	}

	if server.config.Accounts {
		choices = append(choices, choice{Name: ownName, Issuer: server.config.URL, ClientID: ClientID})
	}

	respondJSON(writer, http.StatusOK, map[string]any{"service": "windgate-sync", "mode": server.config.Mode, "organization": server.config.Organization, "providers": choices})
}

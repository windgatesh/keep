package server

import (
	"context"
	"crypto"
	"database/sql"
	"io/fs"
	"log/slog"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/go-jose/go-jose/v4"

	"github.com/windgatesh/server/server/db/gen"
)

const (
	pathInfo      = "/v1/info"
	pathVault     = "/v1/vault"
	pathKey       = "/v1/key"
	pathTeams     = "/v1/teams"
	pathTeam      = pathTeams + "/{id}/vault"
	pathGrants    = pathTeams + "/{id}/grants"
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

	Web     fs.FS
	Version string
}

type Server struct {
	base     Config
	version  string
	web      fs.FS
	log      *slog.Logger
	now      func() time.Time
	pool     *sql.DB
	queries  *gen.Queries
	accounts *Accounts
	members  *Members
	key      jose.JSONWebKey
	own      *oidc.IDTokenVerifier
	live     atomic.Pointer[live]

	changing  sync.Mutex
	setupCode string

	mu      sync.Mutex
	codes   map[string]grant
	pending map[string]pending
	tickets map[string]ticket
}

func New(ctx context.Context, options Options) (*Server, error) {
	if options.Config.Mode == "" && (options.Config.Accounts || len(options.Config.Providers) > 0) {
		options.Config.Mode = Personal
	}

	server := &Server{
		base:     options.Config,
		version:  options.Version,
		web:      options.Web,
		log:      options.Log,
		now:      options.Now,
		pool:     options.Pool,
		queries:  gen.New(options.Pool),
		accounts: NewAccounts(options.Pool, options.Config.URL),
		members:  NewMembers(options.Pool, options.Config.URL),
		codes:    map[string]grant{},
		pending:  map[string]pending{},
		tickets:  map[string]ticket{},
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

	if err := server.reload(ctx); err != nil {
		return nil, err
	}

	if err := server.prepareSetup(ctx); err != nil {
		return nil, err
	}

	return server, nil
}

func (server *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET "+pathHealth, func(writer http.ResponseWriter, _ *http.Request) { writer.WriteHeader(http.StatusNoContent) })
	mux.HandleFunc("GET "+pathInfo, server.info)
	mux.HandleFunc("GET "+pathVault, server.getVault)
	mux.HandleFunc("PUT "+pathVault, server.putVault)
	mux.HandleFunc("PUT "+pathKey, server.savePersonKey)
	mux.HandleFunc("GET "+pathTeams, server.sharedTeams)
	mux.HandleFunc("GET "+pathTeam, server.getTeamVault)
	mux.HandleFunc("PUT "+pathTeam, server.putTeamVault)
	mux.HandleFunc("POST "+pathGrants, server.grantTeam)
	mux.HandleFunc("DELETE "+pathGrants, server.dropGrant)
	mux.HandleFunc("GET "+pathDiscovery, server.discovery)
	mux.HandleFunc("GET "+pathKeys, server.publicKeys)
	mux.HandleFunc("GET "+pathAuthorize, server.authorize)
	mux.HandleFunc("POST "+pathAuthorize, server.login)
	mux.HandleFunc("GET "+pathCallback, server.callback)
	mux.HandleFunc("POST "+pathToken, server.token)
	mux.HandleFunc("POST "+pathRevoke, server.revoke)
	mux.Handle(pathAPI, server.api())

	if server.web != nil {
		mux.Handle("/", newPages(server.web))
	}

	return mux
}

func (server *Server) CheckProviders() {
	for _, provider := range server.current().config.Providers {
		log := server.log.With(slog.String("provider", provider.ID))

		if _, err := server.current().upstreams[provider.client()].connect(); err != nil {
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

	for _, provider := range server.current().config.Providers {
		choices = append(choices, choice{Name: provider.Name, Issuer: server.base.URL, ClientID: provider.client()})
	}

	if server.current().config.Accounts {
		choices = append(choices, choice{Name: ownName, Issuer: server.base.URL, ClientID: ClientID})
	}

	respondJSON(writer, http.StatusOK, map[string]any{"service": "windgate-sync", "mode": server.current().config.Mode, "organization": server.current().config.Organization, "providers": choices})
}

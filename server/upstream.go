package server

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

const (
	upstreamTimeout = 10 * time.Second
	discoverRetry   = 5 * time.Second
	googleIssuer    = "https://accounts.google.com"
	authBasic       = "client_secret_basic"
	scopeProfile    = "profile"
	scopeEmail      = "email"
	scopeGroups     = "groups"
)

var (
	errUnavailable = errors.New("upstream: the identity provider can't be reached")
	errIdentity    = errors.New("upstream: the provider didn't say who signed in")
	errNotAllowed  = errors.New("upstream: that person isn't on the allowed list")
	errEnded       = errors.New("upstream: the provider ended the session")

	endedCodes = map[string]struct{}{
		errInvalidGrant:        {},
		"interaction_required": {},
		"login_required":       {},
		"consent_required":     {},
	}
)

type upstream struct {
	provider Provider
	callback string
	now      func() time.Time
	client   *http.Client

	mu     sync.Mutex
	loaded *connection
	tried  time.Time
}

type connection struct {
	provider *oidc.Provider
	verifier *oidc.IDTokenVerifier
	config   oauth2.Config
}

type person struct {
	issuer  string
	subject string
	name    string
	email   string
	refresh string
	groups  []string
}

type upstreamClaims struct {
	Name     string `json:"name"`
	Username string `json:"preferred_username"`
	Email    string `json:"email"`
	Verified any    `json:"email_verified"`
	Hosted   string `json:"hd"`
}

func newUpstream(provider Provider, callback string, now func() time.Time) *upstream {
	return &upstream{provider: provider, callback: callback, now: now, client: &http.Client{Timeout: upstreamTimeout}}
}

func (upstream *upstream) connect() (*connection, error) {
	upstream.mu.Lock()
	defer upstream.mu.Unlock()

	if upstream.loaded != nil {
		return upstream.loaded, nil
	}

	if time.Since(upstream.tried) < discoverRetry {
		return nil, errUnavailable
	}

	upstream.tried = time.Now()
	provider, err := oidc.NewProvider(oidc.ClientContext(context.Background(), upstream.client), upstream.provider.Issuer)

	if err != nil {
		return nil, errors.Join(errUnavailable, err)
	}

	var extra struct {
		Scopes  []string `json:"scopes_supported"`
		Methods []string `json:"token_endpoint_auth_methods_supported"`
	}

	if err := provider.Claims(&extra); err != nil {
		return nil, errors.Join(errUnavailable, err)
	}

	scopes := []string{oidc.ScopeOpenID, scopeProfile, scopeEmail}

	if slices.Contains(extra.Scopes, oidc.ScopeOfflineAccess) {
		scopes = append(scopes, oidc.ScopeOfflineAccess)
	}

	if slices.Contains(extra.Scopes, scopeGroups) {
		scopes = append(scopes, scopeGroups)
	}

	endpoint := provider.Endpoint()
	endpoint.AuthStyle = oauth2.AuthStyleInParams

	if upstream.provider.Secret != "" && (len(extra.Methods) == 0 || slices.Contains(extra.Methods, authBasic)) {
		endpoint.AuthStyle = oauth2.AuthStyleInHeader
	}

	upstream.loaded = &connection{
		provider: provider,
		verifier: provider.Verifier(&oidc.Config{ClientID: upstream.provider.ClientID, Now: upstream.now}),
		config: oauth2.Config{
			ClientID:     upstream.provider.ClientID,
			ClientSecret: upstream.provider.Secret,
			Endpoint:     endpoint,
			Scopes:       scopes,
			RedirectURL:  upstream.callback,
		},
	}

	return upstream.loaded, nil
}

func (upstream *upstream) signInLink(state, nonce, verifier string) (string, error) {
	conn, err := upstream.connect()

	if err != nil {
		return "", err
	}

	options := []oauth2.AuthCodeOption{oidc.Nonce(nonce), oauth2.S256ChallengeOption(verifier)}

	if upstream.provider.Issuer == googleIssuer {
		options = append(options, oauth2.AccessTypeOffline, oauth2.SetAuthURLParam("prompt", "consent"))
	}

	return conn.config.AuthCodeURL(state, options...), nil
}

func (upstream *upstream) finish(ctx context.Context, code, nonce, verifier string) (person, error) {
	conn, err := upstream.connect()

	if err != nil {
		return person{}, err
	}

	ctx = oidc.ClientContext(ctx, upstream.client)
	token, err := conn.config.Exchange(ctx, code, oauth2.VerifierOption(verifier))

	if err != nil {
		return person{}, fmt.Errorf("upstream: exchange: %w", err)
	}

	raw, sent := token.Extra("id_token").(string)

	if !sent {
		return person{}, errIdentity
	}

	identity, err := conn.verifier.Verify(ctx, raw)

	if err != nil {
		return person{}, fmt.Errorf("upstream: identity: %w", err)
	}

	if subtle.ConstantTimeCompare([]byte(identity.Nonce), []byte(nonce)) != 1 {
		return person{}, errIdentity
	}

	claims, err := conn.claims(ctx, identity, token)

	if err != nil {
		return person{}, err
	}

	if !upstream.allows(claims) {
		return person{name: claims.Name, email: claims.Email}, errNotAllowed
	}

	return person{
		issuer:  identity.Issuer,
		subject: identity.Subject,
		name:    firstOf(claims.Name, claims.Username, claims.Email, identity.Subject),
		email:   claims.Email,
		refresh: token.RefreshToken,
		groups:  conn.groups(ctx, identity, token),
	}, nil
}

func (upstream *upstream) renew(ctx context.Context, refresh, subject string) (person, error) {
	conn, err := upstream.connect()

	if err != nil {
		return person{}, err
	}

	ctx = oidc.ClientContext(ctx, upstream.client)
	token, err := conn.config.TokenSource(ctx, &oauth2.Token{RefreshToken: refresh}).Token()

	if answer, ok := errors.AsType[*oauth2.RetrieveError](err); ok {
		if _, ended := endedCodes[answer.ErrorCode]; ended {
			return person{}, errors.Join(errEnded, err)
		}
	}

	if err != nil {
		return person{}, errors.Join(errUnavailable, err)
	}

	renewed := person{refresh: token.RefreshToken}
	raw, sent := token.Extra("id_token").(string)

	if !sent {
		return renewed, nil
	}

	identity, err := conn.verifier.Verify(ctx, raw)

	if err != nil || identity.Subject != subject {
		return person{}, errors.Join(errUnavailable, errIdentity, err)
	}

	renewed.groups = conn.groups(ctx, identity, token)
	return renewed, nil
}

func (upstream *upstream) allows(claims upstreamClaims) bool {
	if len(upstream.provider.Allow) == 0 || (claims.Hosted != "" && slices.Contains(upstream.provider.Allow, strings.ToLower(claims.Hosted))) {
		return true
	}

	if claims.Verified != true && claims.Verified != "true" {
		return false
	}

	email := strings.ToLower(claims.Email)
	at := strings.LastIndexByte(email, '@')
	return at > 0 && (slices.Contains(upstream.provider.Allow, email) || slices.Contains(upstream.provider.Allow, email[at+1:]))
}

func (connection *connection) claims(ctx context.Context, identity *oidc.IDToken, token *oauth2.Token) (upstreamClaims, error) {
	var claims upstreamClaims

	if err := identity.Claims(&claims); err != nil {
		return upstreamClaims{}, fmt.Errorf("upstream: claims: %w", err)
	}

	if (claims.Name != "" && claims.Email != "") || connection.provider.UserInfoEndpoint() == "" {
		return claims, nil
	}

	info, err := connection.provider.UserInfo(ctx, oauth2.StaticTokenSource(token))

	if err != nil {
		return upstreamClaims{}, fmt.Errorf("upstream: profile: %w", err)
	}

	if info.Subject != identity.Subject {
		return upstreamClaims{}, errIdentity
	}

	if err := info.Claims(&claims); err != nil {
		return upstreamClaims{}, fmt.Errorf("upstream: profile: %w", err)
	}

	return claims, nil
}

func (connection *connection) groups(ctx context.Context, identity *oidc.IDToken, token *oauth2.Token) []string {
	var claims struct {
		Groups any `json:"groups"`
	}

	if err := identity.Claims(&claims); err != nil {
		return nil
	}

	if claims.Groups != nil || connection.provider.UserInfoEndpoint() == "" {
		return groupsFrom(claims.Groups)
	}

	info, err := connection.provider.UserInfo(ctx, oauth2.StaticTokenSource(token))

	if err != nil || info.Subject != identity.Subject || info.Claims(&claims) != nil {
		return nil
	}

	return groupsFrom(claims.Groups)
}

func firstOf(names ...string) string {
	for _, name := range names {
		if name != "" {
			return name
		}
	}

	return ""
}

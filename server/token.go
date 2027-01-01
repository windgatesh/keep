package server

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"

	"github.com/windgatesh/server/server/db/gen"
)

const (
	grantCode       = "authorization_code"
	grantRefresh    = "refresh_token"
	errInvalidGrant = "invalid_grant"
	tokenSeparator  = "."
)

type identity struct {
	Name     string `json:"name"`
	Username string `json:"preferred_username,omitempty"`
	Email    string `json:"email,omitempty"`
	Nonce    string `json:"nonce,omitempty"`
}

type tokenResponse struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int64  `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
	IDToken      string `json:"id_token"`
}

func (server *Server) discovery(writer http.ResponseWriter, _ *http.Request) {
	base := server.base.URL

	respondJSON(writer, http.StatusOK, map[string]any{
		"issuer":                                         base,
		"authorization_endpoint":                         base + pathAuthorize,
		"token_endpoint":                                 base + pathToken,
		"revocation_endpoint":                            base + pathRevoke,
		"jwks_uri":                                       base + pathKeys,
		"response_types_supported":                       []string{responseCode},
		"grant_types_supported":                          []string{grantCode, grantRefresh},
		"subject_types_supported":                        []string{"public"},
		"id_token_signing_alg_values_supported":          []string{string(jose.ES256)},
		"scopes_supported":                               []string{"openid", "profile", "email", "offline_access"},
		"token_endpoint_auth_methods_supported":          []string{"none"},
		"code_challenge_methods_supported":               []string{methodS256},
		"authorization_response_iss_parameter_supported": true,
	})
}

func (server *Server) publicKeys(writer http.ResponseWriter, _ *http.Request) {
	respondJSON(writer, http.StatusOK, jose.JSONWebKeySet{Keys: []jose.JSONWebKey{server.key.Public()}})
}

func (server *Server) token(writer http.ResponseWriter, request *http.Request) {
	request.Body = http.MaxBytesReader(writer, request.Body, maxForm)

	if !server.knows(request.PostFormValue("client_id")) {
		respondError(writer, http.StatusUnauthorized, "invalid_client")
		return
	}

	switch request.PostFormValue("grant_type") {
	case grantCode:
		server.exchange(writer, request)
	case grantRefresh:
		server.refresh(writer, request)
	default:
		respondError(writer, http.StatusBadRequest, "unsupported_grant_type")
	}
}

func (server *Server) exchange(writer http.ResponseWriter, request *http.Request) {
	issued, found := server.takeCode(request.PostFormValue("code"))

	if !found || issued.client != request.PostFormValue("client_id") || issued.redirect != request.PostFormValue("redirect_uri") || !provesChallenge(request.PostFormValue("code_verifier"), issued.challenge) {
		respondError(writer, http.StatusBadRequest, errInvalidGrant)
		return
	}

	ctx := request.Context()
	now := server.now()
	id, secret := rand.Text(), rand.Text()

	if err := server.queries.DeleteExpiredSessions(ctx, now.Unix()); err != nil {
		server.fail(writer, "token: sweep", err)
		return
	}

	err := server.queries.CreateSession(ctx, gen.CreateSessionParams{
		ID:       id,
		Client:   issued.client,
		Person:   issued.person,
		Secret:   digest(secret),
		Previous: digest(secret),
		Expires:  server.expiry(issued.client, issued.upstream, now.Add(server.current().policy.unchecked).Unix()),
		Upstream: issued.upstream,
		Checked:  now.Unix(),
		Device:   label(request.PostFormValue("device_name")),
		System:   label(request.PostFormValue("device_system")),
		Version:  label(request.PostFormValue("device_version")),
		Seen:     now.Unix(),
	})

	if err != nil {
		server.fail(writer, "token: session", err)
		return
	}

	server.noteSignIn(ctx, issued.client, issued.person, label(request.PostFormValue("device_name")))
	server.respondTokens(writer, ctx, issued.client, issued.person, issued.nonce, id+tokenSeparator+secret)
}

func (server *Server) refresh(writer http.ResponseWriter, request *http.Request) {
	ctx := request.Context()
	session, used, ok := server.session(writer, ctx, request.PostFormValue("refresh_token"))

	if !ok {
		return
	}

	if session.Client != request.PostFormValue("client_id") || server.now().Unix() > session.Expires {
		respondError(writer, http.StatusBadRequest, errInvalidGrant)
		return
	}

	if !server.stillAllowed(writer, context.WithoutCancel(ctx), session) {
		return
	}

	secret := rand.Text()
	rotated, err := server.queries.RotateSession(ctx, gen.RotateSessionParams{
		ID:      session.ID,
		Current: session.Secret,
		Used:    used,
		Next:    digest(secret),
		Seen:    server.now().Unix(),
		Expires: server.expiry(session.Client, session.Upstream, session.Expires),
	})

	if err != nil {
		server.fail(writer, "token: rotate", err)
		return
	}

	if rotated == 0 {
		respondError(writer, http.StatusConflict, errTemporary)
		return
	}

	server.respondTokens(writer, ctx, session.Client, session.Person, "", session.ID+tokenSeparator+secret)
}

func (server *Server) expiry(client, upstream string, unchecked int64) int64 {
	if client != ClientID && upstream == "" {
		return unchecked
	}

	return server.now().Add(server.current().policy.session).Unix()
}

func (server *Server) stillAllowed(writer http.ResponseWriter, ctx context.Context, session gen.Session) bool {
	now := server.now()

	if session.Client == ClientID || session.Upstream == "" || now.Sub(time.Unix(session.Checked, 0)) < server.current().policy.check {
		return true
	}

	claimed, err := server.queries.MoveCheck(ctx, gen.MoveCheckParams{ID: session.ID, Current: session.Checked, Next: now.Unix()})

	if err != nil {
		server.fail(writer, "token: claim", err)
		return false
	}

	if claimed == 0 {
		return true
	}

	upstream := server.current().upstreams[session.Client]

	if upstream == nil {
		respondError(writer, http.StatusUnauthorized, "invalid_client")
		return false
	}

	log := server.log.With(slog.String("provider", upstream.provider.ID))
	member, err := server.queries.MemberByID(ctx, session.Person)

	if err != nil {
		server.fail(writer, "token: member", err)
		return false
	}

	renewed, err := upstream.renew(ctx, session.Upstream, member.Subject)

	if errors.Is(err, errEnded) {
		log.Info("token: the provider ended a session", slog.Any("error", err))
		err = server.queries.DeleteSession(ctx, session.ID)

		if err != nil {
			server.fail(writer, "token: close", err)
			return false
		}

		respondError(writer, http.StatusBadRequest, errInvalidGrant)
		return false
	}

	if err != nil {
		log.Warn("token: provider", slog.Any("error", err))

		if _, err := server.queries.MoveCheck(ctx, gen.MoveCheckParams{ID: session.ID, Current: now.Unix(), Next: session.Checked}); err != nil {
			server.log.Error("token: release", slog.Any("error", err))
		}

		respondError(writer, http.StatusServiceUnavailable, errTemporary)
		return false
	}

	if err := server.queries.SaveUpstream(ctx, gen.SaveUpstreamParams{ID: session.ID, Upstream: renewed.refresh}); err != nil {
		server.fail(writer, "token: upstream", err)
		return false
	}

	if renewed.groups == nil {
		return true
	}

	if err := server.followGroups(ctx, upstream, session.Person, renewed.groups); err != nil {
		server.fail(writer, "token: groups", err)
		return false
	}

	return true
}

func (server *Server) session(writer http.ResponseWriter, ctx context.Context, token string) (gen.Session, []byte, bool) {
	id, secret, _ := strings.Cut(token, tokenSeparator)
	session, err := server.queries.Session(ctx, id)

	if errors.Is(err, sql.ErrNoRows) {
		respondError(writer, http.StatusBadRequest, errInvalidGrant)
		return gen.Session{}, nil, false
	}

	if err != nil {
		server.fail(writer, "token: find", err)
		return gen.Session{}, nil, false
	}

	used := digest(secret)

	if subtle.ConstantTimeCompare(used, session.Secret) == 1 || subtle.ConstantTimeCompare(used, session.Previous) == 1 {
		return session, used, true
	}

	server.log.Warn("token: an old refresh token was used again, closing its session")

	if err := server.queries.DeleteSession(ctx, session.ID); err != nil {
		server.fail(writer, "token: close", err)
		return gen.Session{}, nil, false
	}

	respondError(writer, http.StatusBadRequest, errInvalidGrant)
	return gen.Session{}, nil, false
}

func (server *Server) revoke(writer http.ResponseWriter, request *http.Request) {
	request.Body = http.MaxBytesReader(writer, request.Body, maxForm)
	id, secret, _ := strings.Cut(request.PostFormValue("token"), tokenSeparator)
	session, err := server.queries.Session(request.Context(), id)

	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		server.fail(writer, "token: find", err)
		return
	}

	used := digest(secret)
	mine := err == nil && (subtle.ConstantTimeCompare(used, session.Secret) == 1 || subtle.ConstantTimeCompare(used, session.Previous) == 1)

	if !mine {
		writer.WriteHeader(http.StatusOK)
		return
	}

	if err := server.queries.DeleteSession(request.Context(), session.ID); err != nil {
		server.fail(writer, "token: revoke", err)
		return
	}

	writer.WriteHeader(http.StatusOK)
}

func (server *Server) respondTokens(writer http.ResponseWriter, ctx context.Context, client, person, nonce, refresh string) {
	profile, err := server.profile(ctx, client, person)

	if errors.Is(err, sql.ErrNoRows) {
		respondError(writer, http.StatusBadRequest, errInvalidGrant)
		return
	}

	if err != nil {
		server.fail(writer, "token: person", err)
		return
	}

	profile.Nonce = nonce
	signed, err := server.sign(client, person, profile)

	if err != nil {
		server.fail(writer, "token: sign", err)
		return
	}

	respondJSON(writer, http.StatusOK, tokenResponse{
		AccessToken:  signed,
		TokenType:    strings.TrimSpace(bearerPrefix),
		ExpiresIn:    int64(server.base.TokenLifetime / time.Second),
		RefreshToken: refresh,
		IDToken:      signed,
	})
}

func (server *Server) sign(client, person string, profile identity) (string, error) {
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.ES256, Key: server.key}, (&jose.SignerOptions{}).WithType("JWT"))

	if err != nil {
		return "", err
	}

	now := server.now()

	return jwt.Signed(signer).Claims(jwt.Claims{
		Issuer:   server.base.URL,
		Subject:  person,
		Audience: jwt.Audience{client},
		IssuedAt: jwt.NewNumericDate(now),
		Expiry:   jwt.NewNumericDate(now.Add(server.base.TokenLifetime)),
	}).Claims(profile).Serialize()
}

func provesChallenge(verifier, challenge string) bool {
	sum := sha256.Sum256([]byte(verifier))
	return subtle.ConstantTimeCompare([]byte(base64.RawURLEncoding.EncodeToString(sum[:])), []byte(challenge)) == 1
}

func digest(secret string) []byte {
	sum := sha256.Sum256([]byte(secret))
	return sum[:]
}

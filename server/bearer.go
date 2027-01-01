package server

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"strings"
)

const bearerPrefix = "Bearer "

type owner struct {
	issuer  string
	subject string
}

func (server *Server) owner(writer http.ResponseWriter, request *http.Request) (owner, bool) {
	raw, sent := strings.CutPrefix(request.Header.Get("Authorization"), bearerPrefix)

	if !sent {
		respondUnauthorized(writer)
		return owner{}, false
	}

	token, err := server.own.Verify(request.Context(), raw)

	if err != nil || len(token.Audience) != 1 || !server.knows(token.Audience[0]) {
		server.log.Info("bearer: rejected", slog.Any("error", err))
		respondUnauthorized(writer)
		return owner{}, false
	}

	_, err = server.profile(request.Context(), token.Audience[0], token.Subject)

	if errors.Is(err, sql.ErrNoRows) {
		respondUnauthorized(writer)
		return owner{}, false
	}

	if err != nil {
		server.fail(writer, "bearer: person", err)
		return owner{}, false
	}

	return owner{issuer: token.Issuer, subject: token.Subject}, true
}

func (server *Server) knows(client string) bool {
	if client == ClientID {
		return server.current().config.Accounts
	}

	return server.current().upstreams[client] != nil
}

func (server *Server) profile(ctx context.Context, client, id string) (identity, error) {
	if client != ClientID {
		member, err := server.queries.MemberByID(ctx, id)
		return identity{Name: member.Name, Email: member.Email}, err
	}

	account, err := server.queries.AccountByID(ctx, id)
	return identity{Name: firstOf(account.Name, account.Username), Username: account.Username, Email: emailOf(account.Username)}, err
}

func respondUnauthorized(writer http.ResponseWriter) {
	writer.Header().Set("WWW-Authenticate", "Bearer")
	respondError(writer, http.StatusUnauthorized, "sign in again")
}

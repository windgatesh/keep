package server

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/windgatesh/server/server/db/gen"
)

const (
	linkInvite     = "invite"
	linkReset      = "reset"
	inviteLifetime = 3 * 24 * time.Hour
	resetLifetime  = 24 * time.Hour
)

func (server *Server) invite(writer http.ResponseWriter, request *http.Request, who visitor) {
	var input struct {
		Name  string `json:"name"`
		Email string `json:"email"`
		Role  string `json:"role"`
	}

	if !readJSON(writer, request, &input) {
		return
	}

	name, email := label(input.Name), strings.TrimSpace(input.Email)

	if name == "" || checkEmail(email) != nil {
		respondError(writer, http.StatusUnprocessableEntity, "write a name and a valid email")
		return
	}

	if input.Role != RoleAdmin {
		input.Role = RoleMember
	}

	if input.Role == RoleAdmin && who.Role != RoleOwner {
		respondError(writer, http.StatusForbidden, "only the owner can invite admins")
		return
	}

	if !server.current().config.Accounts {
		respondError(writer, http.StatusConflict, "accounts are off on this server, people enter with the SSO")
		return
	}

	ctx := request.Context()

	if !server.emailIsFree(writer, ctx, email) {
		return
	}

	link, ok := server.createLink(writer, ctx, gen.CreateLinkParams{ID: rand.Text(), Kind: linkInvite, Email: email, Name: name, Role: input.Role}, inviteLifetime)

	if !ok {
		return
	}

	server.note(ctx, who.Name, actionInvited, email)
	respondJSON(writer, http.StatusCreated, map[string]string{"link": link})
}

func (server *Server) emailIsFree(writer http.ResponseWriter, ctx context.Context, email string) bool {
	_, err := server.queries.AccountByName(ctx, email)

	if errors.Is(err, sql.ErrNoRows) {
		_, err = server.queries.LinkByEmail(ctx, gen.LinkByEmailParams{Email: email, Kind: linkInvite})
	}

	if err == nil {
		respondError(writer, http.StatusConflict, "that email is already here")
		return false
	}

	if !errors.Is(err, sql.ErrNoRows) {
		server.fail(writer, "links: email", err)
		return false
	}

	return true
}

func (server *Server) renewInvite(writer http.ResponseWriter, request *http.Request, who visitor) {
	invite, ok := server.findInvite(writer, request, who)

	if !ok {
		return
	}

	link, ok := server.createLink(writer, request.Context(), gen.CreateLinkParams{ID: invite.ID, Kind: linkInvite, Email: invite.Email, Name: invite.Name, Role: invite.Role}, inviteLifetime)

	if ok {
		respondJSON(writer, http.StatusCreated, map[string]string{"link": link})
	}
}

func (server *Server) cancelInvite(writer http.ResponseWriter, request *http.Request, who visitor) {
	invite, ok := server.findInvite(writer, request, who)

	if !ok {
		return
	}

	if _, err := server.queries.DeleteLink(request.Context(), gen.DeleteLinkParams{ID: invite.ID, Kind: linkInvite}); err != nil {
		server.fail(writer, "links: cancel", err)
		return
	}

	server.note(request.Context(), who.Name, actionRemoved, invite.Name)
	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) findInvite(writer http.ResponseWriter, request *http.Request, who visitor) (gen.Link, bool) {
	invite, err := server.queries.LinkByID(request.Context(), gen.LinkByIDParams{ID: request.PathValue("id"), Kind: linkInvite})

	if errors.Is(err, sql.ErrNoRows) {
		respondError(writer, http.StatusNotFound, "that invite isn't here anymore")
		return gen.Link{}, false
	}

	if err != nil {
		server.fail(writer, "links: find", err)
		return gen.Link{}, false
	}

	if !who.manages(visitor{Role: invite.Role}) {
		respondError(writer, http.StatusForbidden, "only the owner can do this")
		return gen.Link{}, false
	}

	return invite, true
}

func (server *Server) resetPassword(writer http.ResponseWriter, request *http.Request, who visitor) {
	target, ok := server.target(writer, request, who)

	if !ok {
		return
	}

	if target.client != ClientID {
		respondError(writer, http.StatusConflict, "this person signs in with the SSO")
		return
	}

	link, ok := server.createLink(writer, request.Context(), gen.CreateLinkParams{ID: rand.Text(), Kind: linkReset, Account: target.ID, Email: target.Email, Name: target.Name, Role: target.Role}, resetLifetime)

	if !ok {
		return
	}

	server.note(request.Context(), who.Name, actionReset, target.Name)
	respondJSON(writer, http.StatusCreated, map[string]string{"link": link})
}

func (server *Server) createLink(writer http.ResponseWriter, ctx context.Context, params gen.CreateLinkParams, lifetime time.Duration) (string, bool) {
	secret := rand.Text()
	params.Secret, params.Expires = digest(secret), expiresAt(server.now(), lifetime)

	if err := server.queries.CreateLink(ctx, params); err != nil {
		server.fail(writer, "links: create", err)
		return "", false
	}

	return server.base.URL + "/" + params.Kind + "#" + secret, true
}

func (server *Server) openLink(writer http.ResponseWriter, request *http.Request) {
	var input struct {
		Token string `json:"token"`
	}

	if !readJSON(writer, request, &input) {
		return
	}

	link, ok := server.link(writer, request.Context(), input.Token)

	if ok {
		respondJSON(writer, http.StatusOK, map[string]string{"kind": link.Kind, "name": link.Name, "email": link.Email})
	}
}

func (server *Server) link(writer http.ResponseWriter, ctx context.Context, token string) (gen.Link, bool) {
	link, err := server.queries.LinkBySecret(ctx, digest(token))

	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		server.fail(writer, "links: open", err)
		return gen.Link{}, false
	}

	if err != nil || server.now().Unix() > link.Expires {
		respondError(writer, http.StatusGone, "this link doesn't work anymore, ask for a new one")
		return gen.Link{}, false
	}

	return link, true
}

func (server *Server) acceptLink(writer http.ResponseWriter, request *http.Request) {
	var input struct {
		Token    string `json:"token"`
		Password string `json:"password"`
	}

	if !readJSON(writer, request, &input) {
		return
	}

	ctx := request.Context()
	link, ok := server.link(writer, ctx, input.Token)

	if !ok {
		return
	}

	if err := checkPassword(input.Password); err != nil {
		respondError(writer, http.StatusUnprocessableEntity, err.Error())
		return
	}

	taken, err := server.queries.TakeLink(ctx, gen.TakeLinkParams{ID: link.ID, Secret: link.Secret})

	if err != nil {
		server.fail(writer, "links: take", err)
		return
	}

	if taken == 0 {
		respondError(writer, http.StatusGone, "this link doesn't work anymore, ask for a new one")
		return
	}

	err = server.useLink(ctx, link, input.Password)

	if errors.Is(err, ErrAccountExists) || errors.Is(err, ErrNoAccount) {
		respondError(writer, http.StatusConflict, err.Error())
		return
	}

	if err != nil {
		server.fail(writer, "links: accept", err)
		return
	}

	account, err := server.queries.AccountByName(ctx, link.Email)

	if err != nil {
		server.fail(writer, "links: account", err)
		return
	}

	server.respondStep(writer, request, account)
}

func (server *Server) useLink(ctx context.Context, link gen.Link, password string) error {
	if link.Kind == linkInvite {
		if err := server.accounts.create(ctx, link.Email, link.Name, link.Role, password); err != nil {
			return err
		}

		server.note(ctx, link.Name, actionJoined, "")
		return nil
	}

	if err := server.accounts.ChangePassword(ctx, link.Email, password); err != nil {
		return err
	}

	return server.queries.ForgetCode(ctx, link.Account)
}

package server

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/windgatesh/server/server/db/gen"
)

const (
	RoleOwner  = "owner"
	RoleAdmin  = "admin"
	RoleMember = "member"

	pathAPI       = "/api/"
	pathLogin     = "/login"
	pathSetup     = "/setup"
	pathReady     = "/ready"
	visitLifetime = 12 * time.Hour
	visitCookie   = "windgate-panel"
	hostPrefix    = "__Host-"
)

var (
	ErrRole  = errors.New("the role must be owner, admin or member")
	errEmail = errors.New("that email isn't valid")

	roles = map[string]struct{}{RoleOwner: {}, RoleAdmin: {}, RoleMember: {}}
)

type visitor struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	client string
}

func (who visitor) runs() bool {
	return who.Role == RoleOwner || who.Role == RoleAdmin
}

func (who visitor) manages(target visitor) bool {
	return target.ID != who.ID && target.Role != RoleOwner && (who.Role == RoleOwner || (who.Role == RoleAdmin && target.Role == RoleMember))
}

func (server *Server) api() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/state", server.state)
	mux.HandleFunc("POST /api/setup/check", server.checkSetup)
	mux.HandleFunc("POST /api/setup/account", server.setupAccount)
	mux.HandleFunc("POST /api/setup/provider", server.setupProvider)
	mux.HandleFunc("POST /api/session", server.signIn)
	mux.HandleFunc("POST /api/session/code", server.signInCode)
	mux.HandleFunc("GET /api/session/provider/{id}", server.signInProvider)
	mux.HandleFunc("DELETE /api/session", server.signOut)
	mux.HandleFunc("POST /api/links/open", server.openLink)
	mux.HandleFunc("POST /api/links/accept", server.acceptLink)
	mux.HandleFunc("GET /api/overview", server.admin(server.overview))
	mux.HandleFunc("GET /api/people", server.admin(server.listPeople))
	mux.HandleFunc("PUT /api/people/{id}/role", server.admin(server.changeRole))
	mux.HandleFunc("POST /api/people/{id}/reset", server.admin(server.resetPassword))
	mux.HandleFunc("DELETE /api/people/{id}", server.admin(server.removePerson))
	mux.HandleFunc("DELETE /api/devices/{id}", server.admin(server.signOutDevice))
	mux.HandleFunc("POST /api/invites", server.admin(server.invite))
	mux.HandleFunc("POST /api/invites/{id}/link", server.admin(server.renewInvite))
	mux.HandleFunc("DELETE /api/invites/{id}", server.admin(server.cancelInvite))
	mux.HandleFunc("GET /api/events", server.admin(server.listEvents))
	mux.HandleFunc("PUT /api/organization", server.admin(server.renameOrganization))
	mux.HandleFunc("PUT /api/two-step", server.admin(server.changeTwoStep))
	mux.HandleFunc("POST /api/providers", server.admin(server.addProvider))
	mux.HandleFunc("PUT /api/providers/{id}/secret", server.admin(server.changeProviderSecret))
	mux.HandleFunc("DELETE /api/providers/{id}", server.admin(server.removeProvider))
	return http.NewCrossOriginProtection().Handler(mux)
}

func (server *Server) state(writer http.ResponseWriter, request *http.Request) {
	type choice struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}

	if err := server.recheckSetup(request.Context()); err != nil {
		server.fail(writer, "setup: recheck", err)
		return
	}

	config := server.current().config
	choices := make([]choice, len(config.Providers))

	for index, provider := range config.Providers {
		choices[index] = choice{ID: provider.ID, Name: provider.Name}
	}

	body := map[string]any{
		"setup": server.needsSetup(), "managed": server.managed(), "mode": config.Mode, "organization": config.Organization,
		"address": server.base.URL, "accounts": config.Accounts, "twoStep": config.TwoStep, "providers": choices, "version": server.version, "me": nil,
	}

	who, err := server.visitor(request)

	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		server.fail(writer, "panel: visitor", err)
		return
	}

	if err == nil {
		body["me"] = who
	}

	respondJSON(writer, http.StatusOK, body)
}

func (server *Server) admin(next func(writer http.ResponseWriter, request *http.Request, who visitor)) http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		who, err := server.visitor(request)

		if errors.Is(err, sql.ErrNoRows) {
			respondError(writer, http.StatusUnauthorized, "sign in again")
			return
		}

		if err != nil {
			server.fail(writer, "panel: visitor", err)
			return
		}

		if !who.runs() {
			respondError(writer, http.StatusForbidden, "only admins can do this")
			return
		}

		next(writer, request, who)
	}
}

func (server *Server) visitor(request *http.Request) (visitor, error) {
	cookie, err := request.Cookie(server.visitCookieName())

	if err != nil {
		return visitor{}, sql.ErrNoRows
	}

	visit, err := server.queries.Visit(request.Context(), digest(cookie.Value))

	if err != nil {
		return visitor{}, err
	}

	if server.now().Unix() > visit.Expires || !server.knows(visit.Client) {
		return visitor{}, sql.ErrNoRows
	}

	return server.person(request.Context(), visit.Person)
}

func (server *Server) person(ctx context.Context, id string) (visitor, error) {
	account, err := server.queries.AccountByID(ctx, id)

	if err == nil {
		return visitor{ID: account.ID, Name: firstOf(account.Name, account.Username), Email: account.Username, Role: account.Role, client: ClientID}, nil
	}

	if !errors.Is(err, sql.ErrNoRows) {
		return visitor{}, err
	}

	member, err := server.queries.MemberByID(ctx, id)

	if err != nil {
		return visitor{}, err
	}

	return visitor{ID: member.ID, Name: member.Name, Email: member.Email, Role: member.Role, client: Provider{ID: member.Provider}.client()}, nil
}

func (server *Server) signIn(writer http.ResponseWriter, request *http.Request) {
	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if !readJSON(writer, request, &input) {
		return
	}

	if !server.current().config.Accounts {
		respondError(writer, http.StatusConflict, "accounts are off on this server")
		return
	}

	account, err := server.accounts.verify(request.Context(), strings.TrimSpace(input.Email), input.Password)

	if errors.Is(err, errWrongPassword) {
		respondError(writer, http.StatusUnauthorized, "wrong email or password")
		return
	}

	if errors.Is(err, errTooMany) {
		respondError(writer, http.StatusTooManyRequests, "too many attempts, wait half a minute")
		return
	}

	if err != nil {
		server.fail(writer, "panel: verify", err)
		return
	}

	server.respondStep(writer, request, account)
}

func (server *Server) respondStep(writer http.ResponseWriter, request *http.Request, account gen.Account) {
	waiting, needed := server.secondStep(account)

	if needed {
		respondJSON(writer, http.StatusOK, map[string]string{"ticket": waiting.id, "picture": waiting.picture(), "secret": waiting.text()})
		return
	}

	if server.openVisit(writer, request, ClientID, account.ID) {
		respondJSON(writer, http.StatusOK, map[string]string{"ticket": ""})
	}
}

func (server *Server) signInCode(writer http.ResponseWriter, request *http.Request) {
	var input struct {
		Ticket string `json:"ticket"`
		Code   string `json:"code"`
	}

	if !readJSON(writer, request, &input) {
		return
	}

	account, _, err := server.checkCode(request.Context(), input.Ticket, input.Code)

	if errors.Is(err, errWrongCode) {
		respondError(writer, http.StatusUnauthorized, err.Error())
		return
	}

	if errors.Is(err, errNoTicket) {
		respondError(writer, http.StatusGone, "that took too long, sign in again")
		return
	}

	if errors.Is(err, errTooMany) {
		respondError(writer, http.StatusTooManyRequests, "too many attempts, wait half a minute")
		return
	}

	if err != nil {
		server.fail(writer, "panel: code", err)
		return
	}

	if server.openVisit(writer, request, ClientID, account.ID) {
		writer.WriteHeader(http.StatusNoContent)
	}
}

func (server *Server) signInProvider(writer http.ResponseWriter, request *http.Request) {
	upstream := server.current().upstreams[Provider{ID: request.PathValue("id")}.client()]

	if upstream == nil {
		http.Redirect(writer, request, pathLogin, http.StatusSeeOther)
		return
	}

	link, err := server.startUpstream(writer, upstream, pending{grant: grant{client: upstream.provider.client()}, panel: true})

	if err != nil {
		server.log.Warn("signin: provider", slog.String("provider", upstream.provider.ID), slog.Any("error", err))
		http.Redirect(writer, request, pathLogin+"?error="+errTemporary, http.StatusSeeOther)
		return
	}

	writer.Header().Set(headerCache, noStore)
	http.Redirect(writer, request, link, http.StatusSeeOther)
}

func (server *Server) signOut(writer http.ResponseWriter, request *http.Request) {
	cookie, err := request.Cookie(server.visitCookieName())

	if err == nil {
		err = server.queries.DeleteVisit(request.Context(), digest(cookie.Value))
	}

	if err != nil && !errors.Is(err, http.ErrNoCookie) {
		server.fail(writer, "panel: sign out", err)
		return
	}

	http.SetCookie(writer, server.visitCookie("", -1))
	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) openVisit(writer http.ResponseWriter, request *http.Request, client, person string) bool {
	ctx, now, secret := request.Context(), server.now(), rand.Text()

	if err := server.queries.DeleteExpiredVisits(ctx, now.Unix()); err != nil {
		server.fail(writer, "panel: sweep", err)
		return false
	}

	err := server.queries.CreateVisit(ctx, gen.CreateVisitParams{Secret: digest(secret), Client: client, Person: person, Expires: expiresAt(now, visitLifetime)})

	if err != nil {
		server.fail(writer, "panel: visit", err)
		return false
	}

	http.SetCookie(writer, server.visitCookie(secret, int(visitLifetime/time.Second)))
	return true
}

func (server *Server) visitCookie(value string, age int) *http.Cookie {
	return &http.Cookie{Name: server.visitCookieName(), Value: value, Path: "/", MaxAge: age, Secure: server.secure(), HttpOnly: true, SameSite: http.SameSiteStrictMode}
}

func (server *Server) visitCookieName() string {
	if server.secure() {
		return hostPrefix + visitCookie
	}

	return visitCookie
}

func (server *Server) secure() bool {
	return strings.HasPrefix(server.base.URL, schemeHTTPS+":")
}

func readJSON(writer http.ResponseWriter, request *http.Request, target any) bool {
	err := json.NewDecoder(http.MaxBytesReader(writer, request.Body, maxForm)).Decode(target)

	if err != nil {
		respondError(writer, http.StatusBadRequest, "the request didn't arrive whole")
	}

	return err == nil
}

func checkEmail(email string) error {
	if emailOf(email) == "" {
		return errEmail
	}

	return nil
}

func emailOf(username string) string {
	name, host, found := strings.Cut(username, "@")

	if !found || name == "" || host == "" || strings.Contains(host, "@") || checkUsername(username) != nil {
		return ""
	}

	return username
}

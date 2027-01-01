package server

import (
	"crypto/rand"
	"errors"
	"log/slog"
	"maps"
	"net/http"
	"net/url"
	"strings"
	"time"

	"golang.org/x/oauth2"

	"github.com/windgatesh/server/server/db/gen"
)

const (
	pendingLifetime = 10 * time.Minute
	cookiePrefix    = "windgate-"
	errDenied       = "access_denied"
	errTemporary    = "temporarily_unavailable"
	invalidLink     = "This sign-in link isn't valid. Start again from Windgate."
)

type pending struct {
	grant    grant
	panel    bool
	setup    bool
	state    string
	nonce    string
	verifier string
	expires  time.Time
}

func (server *Server) sendUpstream(writer http.ResponseWriter, request *http.Request, upstream *upstream) {
	query := request.URL.Query()
	link, err := server.startUpstream(writer, upstream, pending{grant: grantFrom(query), state: query.Get("state")})

	if err != nil {
		server.log.Warn("signin: provider", slog.String("provider", upstream.provider.ID), slog.Any("error", err))
		http.Error(writer, upstream.provider.Name+" can't be reached right now. Try again in a moment.", http.StatusServiceUnavailable)
		return
	}

	writer.Header().Set(headerCache, noStore)
	http.Redirect(writer, request, link, http.StatusSeeOther)
}

func (server *Server) startUpstream(writer http.ResponseWriter, upstream *upstream, started pending) (string, error) {
	state := rand.Text()
	started.nonce, started.verifier = rand.Text(), oauth2.GenerateVerifier()
	started.expires = server.now().Add(pendingLifetime)
	link, err := upstream.signInLink(state, started.nonce, started.verifier)

	if err != nil {
		return "", err
	}

	server.remember(state, started)
	http.SetCookie(writer, server.signInCookie(state, int(pendingLifetime/time.Second)))
	return link, nil
}

func (server *Server) callback(writer http.ResponseWriter, request *http.Request) {
	query := request.URL.Query()
	state := query.Get("state")
	_, err := request.Cookie(cookiePrefix + state)

	if state == "" || err != nil {
		http.Error(writer, invalidLink, http.StatusBadRequest)
		return
	}

	started, found := server.takePending(state)

	if !found {
		http.Error(writer, invalidLink, http.StatusBadRequest)
		return
	}

	http.SetCookie(writer, server.signInCookie(state, -1))
	upstream := server.current().upstreams[started.grant.client]

	if upstream == nil {
		http.Error(writer, invalidLink, http.StatusBadRequest)
		return
	}

	log := server.log.With(slog.String("provider", upstream.provider.ID))
	issuer := query.Get("iss")

	if query.Get("code") == "" || (issuer != "" && issuer != upstream.provider.Issuer) {
		log.Warn("signin: refused", slog.String("error", query.Get("error")), slog.String("description", query.Get("error_description")))
		server.returnToApp(writer, request, started, url.Values{"error": {errDenied}})
		return
	}

	signedIn, err := upstream.finish(request.Context(), query.Get("code"), started.nonce, started.verifier)

	if errors.Is(err, errNotAllowed) {
		log.Warn("signin: that person isn't on the allowed list")
		server.note(request.Context(), firstOf(signedIn.email, signedIn.name), actionRefused, upstream.provider.Name)
		server.returnToApp(writer, request, started, url.Values{"error": {errDenied}})
		return
	}

	if err != nil {
		log.Error("signin: provider", slog.Any("error", err))
		server.returnToApp(writer, request, started, url.Values{"error": {errTemporary}})
		return
	}

	if signedIn.refresh == "" {
		log.Warn("signin: the provider sent no refresh token, the device will have to sign in again soon")
	}

	started.grant.upstream = signedIn.refresh
	started.grant.person, err = server.queries.SaveMember(request.Context(), gen.SaveMemberParams{
		ID:       rand.Text(),
		Provider: upstream.provider.ID,
		Issuer:   signedIn.issuer,
		Subject:  signedIn.subject,
		Name:     signedIn.name,
		Email:    signedIn.email,
		Created:  server.now().Unix(),
	})

	if err != nil {
		server.fail(writer, "signin: member", err)
		return
	}

	if signedIn.groups != nil {
		err = server.followGroups(request.Context(), upstream, started.grant.person, signedIn.groups)
	}

	if err != nil {
		server.fail(writer, "signin: groups", err)
		return
	}

	if started.panel {
		server.finishPanel(writer, request, started)
		return
	}

	server.returnToApp(writer, request, started, url.Values{"code": {server.issueCode(started.grant)}})
}

func (server *Server) returnToApp(writer http.ResponseWriter, request *http.Request, started pending, answer url.Values) {
	if started.setup {
		http.Redirect(writer, request, pathSetup+"?"+answer.Encode(), http.StatusSeeOther)
		return
	}

	if started.panel {
		http.Redirect(writer, request, pathLogin+"?"+answer.Encode(), http.StatusSeeOther)
		return
	}

	answer.Set("state", started.state)
	answer.Set("iss", server.base.URL)
	target, _ := url.Parse(started.grant.redirect)
	target.RawQuery = answer.Encode()
	writer.Header().Set(headerCache, noStore)
	http.Redirect(writer, request, target.String(), http.StatusSeeOther)
}

func (server *Server) signInCookie(state string, age int) *http.Cookie {
	return &http.Cookie{
		Name:     cookiePrefix + state,
		Value:    "1",
		Path:     pathCallback,
		MaxAge:   age,
		Secure:   strings.HasPrefix(server.base.URL, schemeHTTPS+":"),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}
}

func (server *Server) remember(state string, started pending) {
	server.mu.Lock()
	defer server.mu.Unlock()

	now := server.now()
	maps.DeleteFunc(server.pending, func(_ string, waiting pending) bool { return now.After(waiting.expires) })

	if len(server.pending) >= maxCodes {
		clear(server.pending)
	}

	server.pending[state] = started
}

func (server *Server) takePending(state string) (pending, bool) {
	server.mu.Lock()
	defer server.mu.Unlock()

	started, found := server.pending[state]
	delete(server.pending, state)
	return started, found && !server.now().After(started.expires)
}

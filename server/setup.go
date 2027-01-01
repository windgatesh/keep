package server

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/windgatesh/server/server/db/gen"
)

const (
	setupCodeSize = 8
	setupAttempts = "setup:"
)

type setupInput struct {
	Code         string        `json:"code"`
	Mode         string        `json:"mode"`
	Organization string        `json:"organization"`
	Name         string        `json:"name"`
	Email        string        `json:"email"`
	Password     string        `json:"password"`
	ProviderID   string        `json:"providerId"`
	Provider     providerInput `json:"provider"`
}

func (server *Server) prepareSetup(ctx context.Context) error {
	owners, err := server.queries.CountOwners(ctx)

	if err != nil {
		return fmt.Errorf("setup: owners: %w", err)
	}

	if owners == 0 {
		server.setupCode = rand.Text()[:setupCodeSize]
	}

	return nil
}

func (server *Server) needsSetup() bool {
	server.mu.Lock()
	defer server.mu.Unlock()

	return server.setupCode != ""
}

func (server *Server) recheckSetup(ctx context.Context) error {
	if !server.needsSetup() {
		return nil
	}

	owners, err := server.queries.CountOwners(ctx)

	if err != nil {
		return fmt.Errorf("setup: owners: %w", err)
	}

	if owners > 0 {
		server.closeSetup()
	}

	return nil
}

func (server *Server) AnnounceSetup() {
	if !server.needsSetup() {
		return
	}

	half := setupCodeSize / 2
	server.log.Info("server: open the address in a browser to set it up", slog.String("address", server.base.URL), slog.String("code", server.setupCode[:half]+"-"+server.setupCode[half:]))
}

func (server *Server) closeSetup() {
	server.mu.Lock()
	defer server.mu.Unlock()

	server.setupCode = ""
}

func (server *Server) readSetup(writer http.ResponseWriter, request *http.Request) (setupInput, bool) {
	var input setupInput

	if !readJSON(writer, request, &input) {
		return setupInput{}, false
	}

	if !server.accounts.allowed(setupAttempts) {
		respondError(writer, http.StatusTooManyRequests, "too many attempts, wait half a minute")
		return setupInput{}, false
	}

	server.mu.Lock()
	code := server.setupCode
	server.mu.Unlock()
	typed := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(input.Code), "-", ""))

	if code == "" || subtle.ConstantTimeCompare([]byte(typed), []byte(code)) != 1 {
		server.accounts.recordFailure(setupAttempts)
		respondError(writer, http.StatusForbidden, "that code isn't right, look at the last one in the server log")
		return setupInput{}, false
	}

	server.accounts.forget(setupAttempts)
	return input, true
}

func (server *Server) checkSetup(writer http.ResponseWriter, request *http.Request) {
	if _, ok := server.readSetup(writer, request); ok {
		writer.WriteHeader(http.StatusNoContent)
	}
}

func (server *Server) setupAccount(writer http.ResponseWriter, request *http.Request) {
	server.changing.Lock()
	defer server.changing.Unlock()

	input, ok := server.readSetup(writer, request)

	if !ok {
		return
	}

	email, name := strings.TrimSpace(input.Email), label(input.Name)

	if err := errors.Join(checkEmail(email), checkPassword(input.Password)); err != nil {
		respondError(writer, http.StatusUnprocessableEntity, err.Error())
		return
	}

	if name == "" {
		respondError(writer, http.StatusUnprocessableEntity, "write your name")
		return
	}

	if !server.saveSetup(writer, request, input) {
		return
	}

	if !server.current().config.Accounts {
		respondError(writer, http.StatusConflict, "accounts are off on this server")
		return
	}

	ctx := request.Context()
	err := server.accounts.create(ctx, email, name, RoleOwner, input.Password)

	if errors.Is(err, ErrAccountExists) {
		respondError(writer, http.StatusConflict, err.Error())
		return
	}

	if err != nil {
		server.fail(writer, "setup: account", err)
		return
	}

	account, err := server.queries.AccountByName(ctx, email)

	if err != nil {
		server.fail(writer, "setup: owner", err)
		return
	}

	server.closeSetup()
	server.respondStep(writer, request, account)
}

func (server *Server) setupProvider(writer http.ResponseWriter, request *http.Request) {
	server.changing.Lock()
	defer server.changing.Unlock()

	input, ok := server.readSetup(writer, request)

	if !ok || !server.saveSetup(writer, request, input) {
		return
	}

	id := input.ProviderID

	if !server.managed() {
		if err := server.queries.DeleteProviders(request.Context()); err != nil {
			server.fail(writer, "setup: providers", err)
			return
		}

		if err := server.reload(request.Context()); err != nil {
			server.fail(writer, "setup: reload", err)
			return
		}

		if id, ok = server.saveProvider(writer, request, input.Provider); !ok {
			return
		}
	}

	upstream := server.current().upstreams[Provider{ID: id}.client()]

	if upstream == nil {
		respondError(writer, http.StatusNotFound, "there is no provider with that name")
		return
	}

	link, err := server.startUpstream(writer, upstream, pending{grant: grant{client: upstream.provider.client()}, panel: true, setup: true})

	if err != nil {
		respondError(writer, http.StatusBadGateway, upstream.provider.Name+" can't be reached")
		return
	}

	respondJSON(writer, http.StatusOK, map[string]string{"link": link})
}

func (server *Server) saveSetup(writer http.ResponseWriter, request *http.Request, input setupInput) bool {
	if server.managed() {
		return true
	}

	mode, err := modeFrom(input.Mode)
	organization := label(input.Organization)

	if err != nil || (mode == Business && organization == "") {
		respondError(writer, http.StatusUnprocessableEntity, "choose who the server is for")
		return false
	}

	twoStep := settingOff

	if mode == Business {
		twoStep = settingOn
	}

	if mode == Personal {
		organization = ""
	}

	return server.saveSettings(writer, request, map[string]string{settingMode: string(mode), settingOrganization: organization, settingTwoStep: twoStep})
}

func (server *Server) saveSettings(writer http.ResponseWriter, request *http.Request, values map[string]string) bool {
	for name, value := range values {
		if err := server.queries.SaveSetting(request.Context(), gen.SaveSettingParams{Name: name, Value: value}); err != nil {
			server.fail(writer, "settings: save", err)
			return false
		}
	}

	if err := server.reload(request.Context()); err != nil {
		server.fail(writer, "settings: reload", err)
		return false
	}

	return true
}

func (server *Server) finishPanel(writer http.ResponseWriter, request *http.Request, started pending) {
	ctx := request.Context()

	home := "/"

	if started.setup && server.needsSetup() {
		if _, err := server.queries.SetMemberRole(ctx, gen.SetMemberRoleParams{ID: started.grant.person, Role: RoleOwner}); err != nil {
			server.fail(writer, "setup: owner", err)
			return
		}

		server.closeSetup()
		home = pathReady
	}

	if !server.openVisit(writer, request, started.grant.client, started.grant.person) {
		return
	}

	writer.Header().Set(headerCache, noStore)
	http.Redirect(writer, request, home, http.StatusSeeOther)
}

func expiresAt(now time.Time, lifetime time.Duration) int64 {
	return now.Add(lifetime).Unix()
}

package server

import (
	"log/slog"
	"net/http"
	"strings"

	"github.com/windgatesh/server/server/db/gen"
)

type providerInput struct {
	Name     string   `json:"name"`
	Issuer   string   `json:"issuer"`
	ClientID string   `json:"clientId"`
	Secret   string   `json:"secret"`
	Allow    []string `json:"allow"`
}

func (server *Server) saveProvider(writer http.ResponseWriter, request *http.Request, input providerInput) (string, bool) {
	provider := Provider{Name: label(input.Name), Issuer: strings.TrimSpace(input.Issuer), ClientID: strings.TrimSpace(input.ClientID), Secret: strings.TrimSpace(input.Secret), Allow: listOf(strings.Join(input.Allow, allowSeparator))}

	if _, err := publicAddress("issuer", provider.Issuer); err != nil || provider.Name == "" || provider.ClientID == "" {
		respondError(writer, http.StatusUnprocessableEntity, "fill in the address, which must use https, and the client ID")
		return "", false
	}

	if provider.check("") != nil {
		respondError(writer, http.StatusUnprocessableEntity, "say who can enter, or anyone with a Google account could")
		return "", false
	}

	if _, err := newUpstream(provider, server.base.URL+pathCallback, server.now).connect(); err != nil {
		server.log.Warn("providers: connect", slog.Any("error", err))
		respondError(writer, http.StatusUnprocessableEntity, provider.Name+" doesn't answer at that address")
		return "", false
	}

	ctx := request.Context()
	provider.ID = server.freeProviderID(provider.Name)
	err := server.queries.SaveProvider(ctx, gen.SaveProviderParams{
		ID: provider.ID, Name: provider.Name, Issuer: provider.Issuer, ClientID: provider.ClientID, Secret: provider.Secret,
		Allow: strings.Join(provider.Allow, allowSeparator), Created: server.now().Unix(),
	})

	if err != nil {
		server.fail(writer, "providers: save", err)
		return "", false
	}

	if err := server.reload(ctx); err != nil {
		server.fail(writer, "providers: reload", err)
		return "", false
	}

	return provider.ID, true
}

func (server *Server) editable(writer http.ResponseWriter) bool {
	if server.managed() {
		respondError(writer, http.StatusConflict, "this is set in the settings file of the server")
		return false
	}

	return true
}

func (server *Server) addProvider(writer http.ResponseWriter, request *http.Request, who visitor) {
	server.changing.Lock()
	defer server.changing.Unlock()

	var input providerInput

	if !server.editable(writer) || !readJSON(writer, request, &input) {
		return
	}

	if _, ok := server.saveProvider(writer, request, input); !ok {
		return
	}

	server.note(request.Context(), who.Name, actionConnected, label(input.Name))
	writer.WriteHeader(http.StatusCreated)
}

func (server *Server) changeProviderSecret(writer http.ResponseWriter, request *http.Request, _ visitor) {
	server.changing.Lock()
	defer server.changing.Unlock()

	var input struct {
		Secret string `json:"secret"`
	}

	if !server.editable(writer) || !readJSON(writer, request, &input) {
		return
	}

	secret := strings.TrimSpace(input.Secret)

	if secret == "" {
		respondError(writer, http.StatusUnprocessableEntity, "write the new secret")
		return
	}

	changed, err := server.queries.SetProviderSecret(request.Context(), gen.SetProviderSecretParams{ID: request.PathValue("id"), Secret: secret})
	server.respondProvider(writer, request, changed, err)
}

func (server *Server) removeProvider(writer http.ResponseWriter, request *http.Request, who visitor) {
	server.changing.Lock()
	defer server.changing.Unlock()

	if !server.editable(writer) {
		return
	}

	id := request.PathValue("id")

	if who.client == (Provider{ID: id}).client() {
		respondError(writer, http.StatusConflict, "you entered with it, so you would be left outside")
		return
	}

	name := server.providerName(id)
	removed, err := server.queries.DeleteProvider(request.Context(), id)

	if server.respondProvider(writer, request, removed, err) {
		server.note(request.Context(), who.Name, actionDisconnected, name)
	}
}

func (server *Server) respondProvider(writer http.ResponseWriter, request *http.Request, changed int64, err error) bool {
	if err != nil {
		server.fail(writer, "providers: change", err)
		return false
	}

	if changed == 0 {
		respondError(writer, http.StatusNotFound, "there is no provider with that name")
		return false
	}

	if err := server.reload(request.Context()); err != nil {
		server.fail(writer, "providers: reload", err)
		return false
	}

	writer.WriteHeader(http.StatusNoContent)
	return true
}

func (server *Server) renameOrganization(writer http.ResponseWriter, request *http.Request, _ visitor) {
	server.changing.Lock()
	defer server.changing.Unlock()

	var input struct {
		Name string `json:"name"`
	}

	if !server.editable(writer) || !readJSON(writer, request, &input) {
		return
	}

	name := label(input.Name)

	if name == "" || server.current().config.Mode != Business {
		respondError(writer, http.StatusUnprocessableEntity, "write the name of the company")
		return
	}

	if server.saveSettings(writer, request, map[string]string{settingOrganization: name}) {
		writer.WriteHeader(http.StatusNoContent)
	}
}

func (server *Server) changeTwoStep(writer http.ResponseWriter, request *http.Request, who visitor) {
	server.changing.Lock()
	defer server.changing.Unlock()

	var input struct {
		On bool `json:"on"`
	}

	if !readJSON(writer, request, &input) {
		return
	}

	value := settingOff

	if input.On {
		value = settingOn
	}

	if !server.saveSettings(writer, request, map[string]string{settingTwoStep: value}) {
		return
	}

	server.note(request.Context(), who.Name, actionTwoStep+value, "")
	writer.WriteHeader(http.StatusNoContent)
}

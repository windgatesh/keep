package server

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"

	"github.com/windgatesh/server/server/db/gen"
)

type device struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	System  string `json:"system"`
	Version string `json:"version"`
	Seen    int64  `json:"seen"`
}

type listed struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Email    string   `json:"email"`
	Role     string   `json:"role"`
	Provider string   `json:"provider"`
	Managed  bool     `json:"managed"`
	Invited  bool     `json:"invited"`
	Expires  int64    `json:"expires"`
	Devices  []device `json:"devices"`
}

func (server *Server) listPeople(writer http.ResponseWriter, request *http.Request, who visitor) {
	people, err := server.everyone(request.Context(), who)

	if err != nil {
		server.fail(writer, "people: list", err)
		return
	}

	respondJSON(writer, http.StatusOK, map[string]any{"people": people})
}

func (server *Server) everyone(ctx context.Context, who visitor) ([]listed, error) {
	accounts, err := server.queries.ListAccounts(ctx)

	if err != nil {
		return nil, fmt.Errorf("accounts: %w", err)
	}

	members, err := server.queries.ListMembers(ctx)

	if err != nil {
		return nil, fmt.Errorf("members: %w", err)
	}

	invites, err := server.queries.ListLinks(ctx, linkInvite)

	if err != nil {
		return nil, fmt.Errorf("invites: %w", err)
	}

	devices, err := server.devices(ctx)

	if err != nil {
		return nil, err
	}

	people := []listed{}

	for _, account := range accounts {
		target := visitor{ID: account.ID, Role: account.Role}
		people = append(people, listed{ID: account.ID, Name: firstOf(account.Name, account.Username), Email: account.Username, Role: account.Role, Managed: who.manages(target), Devices: devices[account.ID]})
	}

	for _, member := range members {
		target := visitor{ID: member.ID, Role: member.Role}
		people = append(people, listed{ID: member.ID, Name: member.Name, Email: member.Email, Role: member.Role, Provider: server.providerName(member.Provider), Managed: who.manages(target), Devices: devices[member.ID]})
	}

	for _, invite := range invites {
		people = append(people, listed{ID: invite.ID, Name: invite.Name, Email: invite.Email, Role: invite.Role, Managed: who.manages(visitor{Role: invite.Role}), Invited: true, Expires: invite.Expires})
	}

	for index := range people {
		if people[index].Devices == nil {
			people[index].Devices = []device{}
		}
	}

	return people, nil
}

func (server *Server) devices(ctx context.Context) (map[string][]device, error) {
	rows, err := server.queries.ListSessions(ctx, server.now().Unix())

	if err != nil {
		return nil, fmt.Errorf("devices: %w", err)
	}

	devices := map[string][]device{}

	for _, row := range rows {
		devices[row.Person] = append(devices[row.Person], device{ID: row.ID, Name: row.Device, System: row.System, Version: row.Version, Seen: row.Seen})
	}

	return devices, nil
}

func (server *Server) providerName(id string) string {
	for _, provider := range server.current().config.Providers {
		if provider.ID == id {
			return provider.Name
		}
	}

	return id
}

func (server *Server) target(writer http.ResponseWriter, request *http.Request, who visitor) (visitor, bool) {
	target, err := server.person(request.Context(), request.PathValue("id"))

	if errors.Is(err, sql.ErrNoRows) {
		respondError(writer, http.StatusNotFound, "that person isn't here anymore")
		return visitor{}, false
	}

	if err != nil {
		server.fail(writer, "people: find", err)
		return visitor{}, false
	}

	if !who.manages(target) {
		respondError(writer, http.StatusForbidden, "only the owner can do this")
		return visitor{}, false
	}

	return target, true
}

func (server *Server) changeRole(writer http.ResponseWriter, request *http.Request, who visitor) {
	var input struct {
		Role string `json:"role"`
	}

	if !readJSON(writer, request, &input) {
		return
	}

	target, ok := server.target(writer, request, who)

	if !ok {
		return
	}

	if who.Role != RoleOwner {
		respondError(writer, http.StatusForbidden, "only the owner can do this")
		return
	}

	if input.Role != RoleAdmin && input.Role != RoleMember {
		respondError(writer, http.StatusUnprocessableEntity, "choose admin or member")
		return
	}

	ctx := request.Context()
	var err error

	if target.client == ClientID {
		_, err = server.queries.SetAccountRole(ctx, gen.SetAccountRoleParams{ID: target.ID, Role: input.Role})
	}

	if target.client != ClientID {
		_, err = server.queries.SetMemberRole(ctx, gen.SetMemberRoleParams{ID: target.ID, Role: input.Role})
	}

	if err != nil {
		server.fail(writer, "people: role", err)
		return
	}

	server.note(ctx, who.Name, actionRole+input.Role, target.Name)
	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) removePerson(writer http.ResponseWriter, request *http.Request, who visitor) {
	target, ok := server.target(writer, request, who)

	if !ok {
		return
	}

	ctx := request.Context()
	var err error

	if target.client == ClientID {
		err = server.accounts.Remove(ctx, target.Email)
	}

	if target.client != ClientID {
		err = server.members.Remove(ctx, target.ID)
	}

	if err != nil {
		server.fail(writer, "people: remove", err)
		return
	}

	server.note(ctx, who.Name, actionRemoved, target.Name)
	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) signOutDevice(writer http.ResponseWriter, request *http.Request, who visitor) {
	ctx := request.Context()
	session, err := server.queries.Session(ctx, request.PathValue("id"))

	if errors.Is(err, sql.ErrNoRows) {
		writer.WriteHeader(http.StatusNoContent)
		return
	}

	if err != nil {
		server.fail(writer, "devices: find", err)
		return
	}

	target, err := server.person(ctx, session.Person)

	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		server.fail(writer, "devices: person", err)
		return
	}

	if target.ID != who.ID && !who.manages(target) {
		respondError(writer, http.StatusForbidden, "only the owner can do this")
		return
	}

	if err := server.queries.DeleteSession(ctx, session.ID); err != nil {
		server.fail(writer, "devices: sign out", err)
		return
	}

	server.note(ctx, who.Name, actionSignedOut, firstOf(session.Device, target.Name))
	writer.WriteHeader(http.StatusNoContent)
}

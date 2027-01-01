package server

import (
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strconv"

	"github.com/windgatesh/server/server/db/gen"
)

const (
	maxTeamVault = 16 << 20
	maxTeamBody  = 24 << 20
	maxGrant     = 1 << 10
)

var errStale = errors.New("sharing: someone saved first")

type teammate struct {
	ID     string `json:"id"`
	Public []byte `json:"public"`
}

type teamGrant struct {
	Person string `json:"person"`
	Public []byte `json:"public"`
	Sealed []byte `json:"sealed"`
}

type sharedTeam struct {
	ID      string     `json:"id"`
	Name    string     `json:"name"`
	Access  string     `json:"access"`
	Epoch   int64      `json:"epoch"`
	Version string     `json:"version"`
	Stale   bool       `json:"stale"`
	Sealed  []byte     `json:"sealed"`
	People  []teammate `json:"people"`
	Waiting []teammate `json:"waiting"`
}

func (server *Server) sharer(writer http.ResponseWriter, request *http.Request) (string, bool) {
	owner, ok := server.owner(writer, request)

	if ok && server.current().config.Mode != Business {
		respondError(writer, http.StatusNotFound, "this server has no teams")
		return "", false
	}

	return owner.subject, ok
}

func (server *Server) savePersonKey(writer http.ResponseWriter, request *http.Request) {
	person, ok := server.sharer(writer, request)

	if !ok {
		return
	}

	var input struct {
		Public []byte `json:"public"`
	}

	if !readJSON(writer, request, &input) {
		return
	}

	if _, err := ecdh.X25519().NewPublicKey(input.Public); err != nil {
		respondError(writer, http.StatusUnprocessableEntity, "that isn't a public key")
		return
	}

	err := server.within(request.Context(), func(ctx context.Context, queries *gen.Queries) error {
		saved, err := queries.PersonKey(ctx, person)

		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}

		if slices.Equal(saved, input.Public) {
			return nil
		}

		if err := queries.SavePersonKey(ctx, gen.SavePersonKeyParams{Person: person, Public: input.Public}); err != nil {
			return err
		}

		return queries.DropTeamKeys(ctx, person)
	})

	if err != nil {
		server.fail(writer, "sharing: key", err)
		return
	}

	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) sharedTeams(writer http.ResponseWriter, request *http.Request) {
	person, ok := server.sharer(writer, request)

	if !ok {
		return
	}

	rows, err := server.queries.PersonTeams(request.Context(), person)

	if err != nil {
		server.fail(writer, "sharing: teams", err)
		return
	}

	people, err := server.queries.ListTeamPeople(request.Context())

	if err != nil {
		server.fail(writer, "sharing: people", err)
		return
	}

	teams := make([]sharedTeam, len(rows))

	for index, row := range rows {
		team := sharedTeam{ID: row.ID, Name: row.Name, Access: row.Access, Epoch: row.Epoch, Version: row.Version, Stale: row.Stale != 0, People: []teammate{}, Waiting: []teammate{}}

		if row.Granted == row.Epoch {
			team.Sealed = row.Sealed
		}

		for _, entry := range people {
			if entry.Team != row.ID || len(entry.Public) == 0 {
				continue
			}

			team.People = append(team.People, teammate{ID: entry.Person, Public: entry.Public})

			if row.Epoch > 0 && entry.Epoch < row.Epoch {
				team.Waiting = append(team.Waiting, teammate{ID: entry.Person, Public: entry.Public})
			}
		}

		teams[index] = team
	}

	respondJSON(writer, http.StatusOK, map[string]any{"person": person, "teams": teams})
}

func (server *Server) shared(writer http.ResponseWriter, request *http.Request) (string, gen.TeamAccessRow, bool) {
	person, ok := server.sharer(writer, request)

	if !ok {
		return "", gen.TeamAccessRow{}, false
	}

	access, err := server.queries.TeamAccess(request.Context(), gen.TeamAccessParams{Team: request.PathValue("id"), Person: person})

	if errors.Is(err, sql.ErrNoRows) {
		respondError(writer, http.StatusForbidden, "you aren't in that team")
		return "", gen.TeamAccessRow{}, false
	}

	if err != nil {
		server.fail(writer, "sharing: access", err)
		return "", gen.TeamAccessRow{}, false
	}

	return person, access, true
}

func (server *Server) getTeamVault(writer http.ResponseWriter, request *http.Request) {
	_, _, ok := server.shared(writer, request)

	if !ok {
		return
	}

	saved, err := server.queries.TeamVault(request.Context(), request.PathValue("id"))

	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		server.fail(writer, "sharing: load", err)
		return
	}

	if saved.Version == "" {
		respondError(writer, http.StatusNotFound, "nothing shared yet")
		return
	}

	writer.Header().Set(headerETag, strconv.Quote(saved.Version))
	writer.Header().Set(headerCache, noStore)
	writer.Header().Set(headerContentType, typeSealed)
	writer.Write(saved.Sealed)
}

func (server *Server) putTeamVault(writer http.ResponseWriter, request *http.Request) {
	person, access, ok := server.shared(writer, request)

	if !ok {
		return
	}

	if access.Access != accessEdit {
		respondError(writer, http.StatusForbidden, "you can only use the servers of that team")
		return
	}

	var input struct {
		Expected string      `json:"expected"`
		Epoch    int64       `json:"epoch"`
		Rotate   bool        `json:"rotate"`
		Sealed   []byte      `json:"sealed"`
		Servers  int64       `json:"servers"`
		Keys     int64       `json:"keys"`
		Grants   []teamGrant `json:"grants"`
	}

	err := json.NewDecoder(http.MaxBytesReader(writer, request.Body, maxTeamBody)).Decode(&input)

	if _, tooLarge := errors.AsType[*http.MaxBytesError](err); tooLarge || len(input.Sealed) > maxTeamVault {
		respondError(writer, http.StatusRequestEntityTooLarge, "the team has too much in it")
		return
	}

	mine := slices.ContainsFunc(input.Grants, func(grant teamGrant) bool { return grant.Person == person })

	if err != nil || len(input.Sealed) == 0 || input.Servers < 0 || input.Keys < 0 || input.Rotate != mine || (!input.Rotate && access.Epoch != input.Epoch) {
		respondError(writer, http.StatusBadRequest, "the team didn't arrive whole")
		return
	}

	version, team := rand.Text(), request.PathValue("id")
	err = server.within(request.Context(), func(ctx context.Context, queries *gen.Queries) error {
		params := gen.SaveTeamVaultParams{Version: version, Sealed: input.Sealed, Servers: input.Servers, Keys: input.Keys, ID: team, Expected: input.Expected, Epoch: input.Epoch}

		if !input.Rotate {
			saved, err := queries.SaveTeamVault(ctx, params)
			return staleUnless(saved, err)
		}

		if err := staleUnless(queries.RotateTeamVault(ctx, gen.RotateTeamVaultParams(params))); err != nil {
			return err
		}

		return saveGrants(ctx, queries, team, input.Epoch+1, input.Grants)
	})

	if errors.Is(err, errStale) {
		respondError(writer, http.StatusPreconditionFailed, "someone in the team saved first")
		return
	}

	if err != nil {
		server.fail(writer, "sharing: save", err)
		return
	}

	respondJSON(writer, http.StatusOK, map[string]string{"version": version})
}

func (server *Server) grantTeam(writer http.ResponseWriter, request *http.Request) {
	person, access, ok := server.shared(writer, request)

	if !ok {
		return
	}

	var input struct {
		Epoch  int64       `json:"epoch"`
		Grants []teamGrant `json:"grants"`
	}

	if err := json.NewDecoder(http.MaxBytesReader(writer, request.Body, maxTeamBody)).Decode(&input); err != nil || input.Epoch < 1 {
		respondError(writer, http.StatusBadRequest, "the request didn't arrive whole")
		return
	}

	others := slices.ContainsFunc(input.Grants, func(grant teamGrant) bool { return grant.Person != person })

	if others && access.Epoch != input.Epoch {
		respondError(writer, http.StatusForbidden, "you don't have the key of that team yet")
		return
	}

	err := server.within(request.Context(), func(ctx context.Context, queries *gen.Queries) error {
		return saveGrants(ctx, queries, request.PathValue("id"), input.Epoch, input.Grants)
	})

	if err != nil {
		server.fail(writer, "sharing: grant", err)
		return
	}

	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) dropGrant(writer http.ResponseWriter, request *http.Request) {
	person, _, ok := server.shared(writer, request)

	if !ok {
		return
	}

	if err := server.queries.DropTeamKey(request.Context(), gen.DropTeamKeyParams{Team: request.PathValue("id"), Person: person}); err != nil {
		server.fail(writer, "sharing: drop", err)
		return
	}

	writer.WriteHeader(http.StatusNoContent)
}

func saveGrants(ctx context.Context, queries *gen.Queries, team string, epoch int64, grants []teamGrant) error {
	for _, grant := range grants {
		if len(grant.Sealed) == 0 || len(grant.Sealed) > maxGrant {
			continue
		}

		if _, err := queries.GrantTeamKey(ctx, gen.GrantTeamKeyParams{Epoch: epoch, Sealed: grant.Sealed, Team: team, Person: grant.Person, Public: grant.Public}); err != nil {
			return err
		}
	}

	return nil
}

func staleUnless(saved int64, err error) error {
	if err == nil && saved == 0 {
		return errStale
	}

	return err
}

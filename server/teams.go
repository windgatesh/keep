package server

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"net/http"

	"github.com/windgatesh/server/server/db/gen"
)

const (
	accessUse  = "use"
	accessEdit = "edit"

	maxGroup = 256
)

type teamPerson struct {
	ID      string `json:"id"`
	Access  string `json:"access"`
	Waiting bool   `json:"waiting"`
}

type listedTeam struct {
	ID       string       `json:"id"`
	Name     string       `json:"name"`
	Provider string       `json:"provider"`
	Group    string       `json:"group"`
	Servers  int64        `json:"servers"`
	Keys     int64        `json:"keys"`
	People   []teamPerson `json:"people"`
}

func (server *Server) teams(next visitorHandler) http.HandlerFunc {
	return server.permitted(permitTeams, func(writer http.ResponseWriter, request *http.Request, who visitor) {
		if server.current().config.Mode != Business {
			respondError(writer, http.StatusConflict, "teams are only for companies")
			return
		}

		next(writer, request, who)
	})
}

func (server *Server) listTeams(writer http.ResponseWriter, request *http.Request, _ visitor) {
	rows, err := server.queries.ListTeams(request.Context())

	if err != nil {
		server.fail(writer, "teams: list", err)
		return
	}

	people, err := server.queries.ListTeamPeople(request.Context())

	if err != nil {
		server.fail(writer, "teams: people", err)
		return
	}

	teams := make([]listedTeam, len(rows))

	for index, row := range rows {
		teams[index] = listedTeam{ID: row.ID, Name: row.Name, Provider: row.Provider, Group: row.Source, Servers: row.Servers, Keys: row.Keys, People: []teamPerson{}}

		for _, person := range people {
			if person.Team == row.ID {
				teams[index].People = append(teams[index].People, teamPerson{ID: person.Person, Access: person.Access, Waiting: person.Epoch < max(row.Epoch, 1)})
			}
		}
	}

	respondJSON(writer, http.StatusOK, map[string]any{"teams": teams})
}

func (server *Server) createTeam(writer http.ResponseWriter, request *http.Request, who visitor) {
	var input struct {
		Name     string `json:"name"`
		Provider string `json:"provider"`
		Group    string `json:"group"`
	}

	if !readJSON(writer, request, &input) {
		return
	}

	team := gen.CreateTeamParams{ID: rand.Text(), Name: label(input.Name), Provider: input.Provider, Source: cleanGroup(input.Group), Created: server.now().Unix()}

	if team.Name == "" {
		respondError(writer, http.StatusUnprocessableEntity, "write the name of the team")
		return
	}

	if (team.Provider == "") != (team.Source == "") || len(team.Source) > maxGroup || (team.Provider != "" && server.current().upstreams[Provider{ID: team.Provider}.client()] == nil) {
		respondError(writer, http.StatusUnprocessableEntity, "choose the SSO and the name of its group")
		return
	}

	err := server.within(request.Context(), func(ctx context.Context, queries *gen.Queries) error {
		if err := queries.CreateTeam(ctx, team); err != nil {
			return err
		}

		return fillTeam(ctx, queries, team)
	})

	if err != nil {
		server.fail(writer, "teams: create", err)
		return
	}

	server.note(request.Context(), who.Name, actionTeamCreated, team.Name)
	respondJSON(writer, http.StatusCreated, map[string]string{"id": team.ID})
}

func (server *Server) deleteTeam(writer http.ResponseWriter, request *http.Request, who visitor) {
	team, ok := server.team(writer, request)

	if !ok {
		return
	}

	if _, err := server.queries.DeleteTeam(request.Context(), team.ID); err != nil {
		server.fail(writer, "teams: delete", err)
		return
	}

	server.note(request.Context(), who.Name, actionTeamDeleted, team.Name)
	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) setTeamPerson(writer http.ResponseWriter, request *http.Request, who visitor) {
	var input struct {
		Access string `json:"access"`
	}

	if !readJSON(writer, request, &input) {
		return
	}

	if input.Access != accessUse && input.Access != accessEdit {
		respondError(writer, http.StatusUnprocessableEntity, "choose what the person can do")
		return
	}

	team, person, ok := server.teamPerson(writer, request)

	if !ok {
		return
	}

	ctx := request.Context()
	changed, err := server.queries.SetTeamAccess(ctx, gen.SetTeamAccessParams{Access: input.Access, Team: team.ID, Person: person.ID})

	if err != nil {
		server.fail(writer, "teams: access", err)
		return
	}

	if changed > 0 {
		server.note(ctx, who.Name, actionTeamAccess, person.Name+", "+team.Name)
		writer.WriteHeader(http.StatusNoContent)
		return
	}

	if team.Source != "" {
		respondError(writer, http.StatusConflict, "the SSO decides who is in this team")
		return
	}

	if _, err := server.queries.AddTeamPerson(ctx, gen.AddTeamPersonParams{Team: team.ID, Person: person.ID, Access: input.Access}); err != nil {
		server.fail(writer, "teams: add", err)
		return
	}

	server.note(ctx, who.Name, actionTeamAdded, person.Name+", "+team.Name)
	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) removeTeamPerson(writer http.ResponseWriter, request *http.Request, who visitor) {
	team, person, ok := server.teamPerson(writer, request)

	if !ok {
		return
	}

	if team.Source != "" {
		respondError(writer, http.StatusConflict, "the SSO decides who is in this team")
		return
	}

	removed := false
	err := server.within(request.Context(), func(ctx context.Context, queries *gen.Queries) (err error) {
		removed, err = leaveTeam(ctx, queries, team.ID, person.ID)
		return err
	})

	if err != nil {
		server.fail(writer, "teams: remove", err)
		return
	}

	if removed {
		server.note(request.Context(), who.Name, actionTeamLeft, person.Name+", "+team.Name)
	}

	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) team(writer http.ResponseWriter, request *http.Request) (gen.TeamRow, bool) {
	team, err := server.queries.Team(request.Context(), request.PathValue("id"))

	if errors.Is(err, sql.ErrNoRows) {
		respondError(writer, http.StatusNotFound, "that team isn't here anymore")
		return gen.TeamRow{}, false
	}

	if err != nil {
		server.fail(writer, "teams: find", err)
		return gen.TeamRow{}, false
	}

	return team, true
}

func (server *Server) teamPerson(writer http.ResponseWriter, request *http.Request) (gen.TeamRow, visitor, bool) {
	team, ok := server.team(writer, request)

	if !ok {
		return gen.TeamRow{}, visitor{}, false
	}

	person, err := server.person(request.Context(), request.PathValue("person"))

	if errors.Is(err, sql.ErrNoRows) {
		respondError(writer, http.StatusNotFound, "that person isn't here anymore")
		return gen.TeamRow{}, visitor{}, false
	}

	if err != nil {
		server.fail(writer, "teams: person", err)
		return gen.TeamRow{}, visitor{}, false
	}

	return team, person, true
}

func (server *Server) within(ctx context.Context, work func(ctx context.Context, queries *gen.Queries) error) error {
	tx, err := server.pool.BeginTx(ctx, nil)

	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}

	defer tx.Rollback()

	if err := work(ctx, server.queries.WithTx(tx)); err != nil {
		return err
	}

	return tx.Commit()
}

func leaveTeam(ctx context.Context, queries *gen.Queries, team, person string) (bool, error) {
	removed, err := queries.DeleteTeamPerson(ctx, gen.DeleteTeamPersonParams{Team: team, Person: person})

	if err != nil || removed == 0 {
		return false, err
	}

	return true, queries.MarkTeamStale(ctx, team)
}

func leaveTeams(ctx context.Context, queries *gen.Queries, person string) error {
	if err := queries.MarkPersonTeamsStale(ctx, person); err != nil {
		return fmt.Errorf("teams: stale: %w", err)
	}

	if err := queries.DeletePersonTeams(ctx, person); err != nil {
		return fmt.Errorf("teams: leave: %w", err)
	}

	if err := queries.DeletePersonKey(ctx, person); err != nil {
		return fmt.Errorf("teams: key: %w", err)
	}

	return nil
}

package server

import (
	"net/http"
	"slices"
	"strings"

	"github.com/windgatesh/server/server/db/gen"
)

const (
	RoleAdmin  = "admin"
	RoleMember = "member"

	permitPeople   = "people"
	permitTeams    = "teams"
	permitSignIn   = "sign-in"
	permitActivity = "activity"

	permitSeparator = ","
)

var permits = []string{permitPeople, permitTeams, permitSignIn, permitActivity}

type visitor struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Email       string   `json:"email"`
	Admin       bool     `json:"admin"`
	Permissions []string `json:"permissions"`
	client      string
}

func (who visitor) runs() bool {
	return who.Admin || len(who.Permissions) > 0
}

func (who visitor) may(permission string) bool {
	return who.Admin || slices.Contains(who.Permissions, permission)
}

func (who visitor) manages(target visitor) bool {
	if target.ID == who.ID || target.Admin || !who.may(permitPeople) {
		return false
	}

	return who.Admin || len(target.Permissions) == 0
}

func parsePermits(saved string) []string {
	return keepPermits(strings.Split(saved, permitSeparator))
}

func keepPermits(asked []string) []string {
	kept := []string{}

	for _, permission := range permits {
		if slices.Contains(asked, permission) {
			kept = append(kept, permission)
		}
	}

	return kept
}

func (server *Server) changePermissions(writer http.ResponseWriter, request *http.Request, who visitor) {
	var input struct {
		Permissions []string `json:"permissions"`
	}

	if !readJSON(writer, request, &input) {
		return
	}

	target, ok := server.target(writer, request, who)

	if !ok {
		return
	}

	ctx, saved := request.Context(), strings.Join(keepPermits(input.Permissions), permitSeparator)
	var err error

	if target.client == ClientID {
		_, err = server.queries.SetAccountPermissions(ctx, gen.SetAccountPermissionsParams{ID: target.ID, Permissions: saved})
	}

	if target.client != ClientID {
		_, err = server.queries.SetMemberPermissions(ctx, gen.SetMemberPermissionsParams{ID: target.ID, Permissions: saved})
	}

	if err != nil {
		server.fail(writer, "people: permissions", err)
		return
	}

	server.note(ctx, who.Name, actionPermissions, target.Name)
	writer.WriteHeader(http.StatusNoContent)
}

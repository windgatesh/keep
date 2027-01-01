package server

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/windgatesh/server/server/db/gen"
)

const groupSeparator = "/"

func cleanGroup(raw string) string {
	return strings.TrimPrefix(strings.TrimSpace(raw), groupSeparator)
}

func groupsFrom(claim any) []string {
	groups := []string{}
	entries, _ := claim.([]any)

	if single, ok := claim.(string); ok {
		entries = []any{single}
	}

	for _, entry := range entries {
		name, _ := entry.(string)

		if name = cleanGroup(name); name != "" && len(name) <= maxGroup && !slices.Contains(groups, name) {
			groups = append(groups, name)
		}
	}

	slices.Sort(groups)
	return groups
}

func fillTeam(ctx context.Context, queries *gen.Queries, team gen.CreateTeamParams) error {
	if team.Source == "" {
		return nil
	}

	members, err := queries.ListMembers(ctx)

	if err != nil {
		return err
	}

	for _, member := range members {
		if member.Provider != team.Provider || !slices.Contains(savedGroups(member), team.Source) {
			continue
		}

		if _, err := queries.AddTeamPerson(ctx, gen.AddTeamPersonParams{Team: team.ID, Person: member.ID, Access: accessUse}); err != nil {
			return err
		}
	}

	return nil
}

func savedGroups(member gen.Member) []string {
	var groups []string
	json.Unmarshal([]byte(member.SsoGroups), &groups)
	return groups
}

func (server *Server) followGroups(ctx context.Context, upstream *upstream, id string, groups []string) error {
	type change struct{ action, team string }
	var changes []change
	err := server.within(ctx, func(ctx context.Context, queries *gen.Queries) error {
		encoded, err := json.Marshal(groups)

		if err != nil {
			return err
		}

		if err := queries.SaveMemberGroups(ctx, gen.SaveMemberGroupsParams{ID: id, SsoGroups: string(encoded)}); err != nil {
			return err
		}

		teams, err := queries.ListGroupTeams(ctx, upstream.provider.ID)

		if err != nil {
			return err
		}

		for _, team := range teams {
			if !slices.Contains(groups, team.Source) {
				left, err := leaveTeam(ctx, queries, team.ID, id)

				if err != nil {
					return err
				}

				if left {
					changes = append(changes, change{actionTeamLeft, team.Name})
				}

				continue
			}

			added, err := queries.AddTeamPerson(ctx, gen.AddTeamPersonParams{Team: team.ID, Person: id, Access: accessUse})

			if err != nil {
				return err
			}

			if added > 0 {
				changes = append(changes, change{actionTeamAdded, team.Name})
			}
		}

		return nil
	})

	if err != nil {
		return fmt.Errorf("groups: follow: %w", err)
	}

	if len(changes) == 0 {
		return nil
	}

	member, err := server.queries.MemberByID(ctx, id)

	if err != nil {
		return fmt.Errorf("groups: member: %w", err)
	}

	for _, change := range changes {
		server.note(ctx, upstream.provider.Name, change.action, member.Name+", "+change.team)
	}

	return nil
}

package server

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/windgatesh/server/server/db/gen"
)

var ErrNoMember = errors.New("there is no member with that id")

type Member struct {
	ID       string
	Provider string
	Name     string
	Email    string
	Role     string
}

type Members struct {
	queries *gen.Queries
	issuer  string
}

func NewMembers(pool *sql.DB, issuer string) *Members {
	return &Members{queries: gen.New(pool), issuer: issuer}
}

func (members *Members) List(ctx context.Context) ([]Member, error) {
	rows, err := members.queries.ListMembers(ctx)

	if err != nil {
		return nil, fmt.Errorf("members: list: %w", err)
	}

	list := make([]Member, len(rows))

	for index, row := range rows {
		list[index] = Member{ID: row.ID, Provider: row.Provider, Name: row.Name, Email: row.Email, Role: row.Role}
	}

	return list, nil
}

func (members *Members) Remove(ctx context.Context, id string) error {
	removed, err := members.queries.DeleteMember(ctx, id)

	if err != nil {
		return fmt.Errorf("members: remove: %w", err)
	}

	if removed == 0 {
		return ErrNoMember
	}

	if err := members.queries.DeletePersonSessions(ctx, id); err != nil {
		return fmt.Errorf("members: sessions: %w", err)
	}

	if err := members.queries.DeletePersonVisits(ctx, id); err != nil {
		return fmt.Errorf("members: visits: %w", err)
	}

	if err := leaveTeams(ctx, members.queries, id); err != nil {
		return err
	}

	return members.queries.DeleteVault(ctx, gen.DeleteVaultParams{Issuer: members.issuer, Subject: id})
}

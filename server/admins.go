package server

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/windgatesh/server/server/db/gen"
)

const terminalActor = "Terminal"

var (
	ErrNoPerson   = errors.New("there is nobody with that email or id")
	ErrManyPeople = errors.New("more than one person has that email, use the id from: windgate-server member list")
	ErrLastAdmin  = errors.New("that is the last admin, add another one first")
)

type Admins struct {
	pool    *sql.DB
	queries *gen.Queries
	now     func() time.Time
}

type found struct {
	id      string
	name    string
	admin   bool
	account bool
}

func NewAdmins(pool *sql.DB) *Admins {
	return &Admins{pool: pool, queries: gen.New(pool), now: time.Now}
}

func (admins *Admins) Add(ctx context.Context, who string) error {
	return admins.set(ctx, who, true)
}

func (admins *Admins) Remove(ctx context.Context, who string) error {
	return admins.set(ctx, who, false)
}

func (admins *Admins) List(ctx context.Context) ([]string, error) {
	accounts, err := admins.queries.ListAccounts(ctx)

	if err != nil {
		return nil, fmt.Errorf("admins: accounts: %w", err)
	}

	members, err := admins.queries.ListMembers(ctx)

	if err != nil {
		return nil, fmt.Errorf("admins: members: %w", err)
	}

	names := []string{}

	for _, account := range accounts {
		if account.Role == RoleAdmin {
			names = append(names, account.Username)
		}
	}

	for _, member := range members {
		if member.Role == RoleAdmin {
			names = append(names, firstOf(member.Email, member.ID))
		}
	}

	return names, nil
}

func (admins *Admins) set(ctx context.Context, who string, admin bool) error {
	change, err := admins.pool.BeginTx(ctx, nil)

	if err != nil {
		return fmt.Errorf("admins: begin: %w", err)
	}

	defer change.Rollback()

	queries := admins.queries.WithTx(change)
	person, err := find(ctx, queries, who)

	if err != nil {
		return err
	}

	if person.admin == admin {
		return nil
	}

	role := RoleMember

	if admin {
		role = RoleAdmin
	}

	if err := setRole(ctx, queries, person, role); err != nil {
		return err
	}

	count, err := queries.CountAdmins(ctx)

	if err != nil {
		return fmt.Errorf("admins: count: %w", err)
	}

	if count == 0 {
		return ErrLastAdmin
	}

	err = queries.CreateEvent(ctx, gen.CreateEventParams{At: admins.now().Unix(), Actor: terminalActor, Action: actionRole + role, Subject: person.name})

	if err != nil {
		return fmt.Errorf("admins: event: %w", err)
	}

	return change.Commit()
}

func setRole(ctx context.Context, queries *gen.Queries, person found, role string) error {
	var err error

	if person.account {
		_, err = queries.SetAccountRole(ctx, gen.SetAccountRoleParams{ID: person.id, Role: role})
	}

	if !person.account {
		_, err = queries.SetMemberRole(ctx, gen.SetMemberRoleParams{ID: person.id, Role: role})
	}

	if err != nil {
		return fmt.Errorf("admins: role: %w", err)
	}

	return nil
}

func find(ctx context.Context, queries *gen.Queries, who string) (found, error) {
	matches := []found{}
	account, err := queries.AccountByName(ctx, who)

	if errors.Is(err, sql.ErrNoRows) {
		account, err = queries.AccountByID(ctx, who)
	}

	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return found{}, fmt.Errorf("admins: account: %w", err)
	}

	if err == nil {
		matches = append(matches, found{id: account.ID, name: firstOf(account.Name, account.Username), admin: account.Role == RoleAdmin, account: true})
	}

	members, err := queries.ListMembers(ctx)

	if err != nil {
		return found{}, fmt.Errorf("admins: members: %w", err)
	}

	for _, member := range members {
		if member.ID == who || strings.EqualFold(member.Email, who) {
			matches = append(matches, found{id: member.ID, name: firstOf(member.Name, member.Email), admin: member.Role == RoleAdmin})
		}
	}

	if len(matches) == 0 {
		return found{}, ErrNoPerson
	}

	if len(matches) > 1 {
		return found{}, ErrManyPeople
	}

	return matches[0], nil
}

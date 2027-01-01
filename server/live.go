package server

import (
	"context"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
)

const (
	settingMode         = "mode"
	settingOrganization = "organization"
	settingTwoStep      = "two-step"
	settingOn           = "on"
	settingOff          = "off"
	allowSeparator      = ","
)

type live struct {
	config    Config
	policy    policy
	upstreams map[string]*upstream
}

func (server *Server) current() *live {
	return server.live.Load()
}

func (server *Server) managed() bool {
	return server.base.Mode != ""
}

func (server *Server) reload(ctx context.Context) error {
	rows, err := server.queries.ListSettings(ctx)

	if err != nil {
		return fmt.Errorf("settings: load: %w", err)
	}

	config := server.base
	saved := map[string]string{}

	for _, row := range rows {
		saved[row.Name] = row.Value
	}

	if value, chosen := saved[settingTwoStep]; chosen {
		config.TwoStep = value == settingOn
	}

	if !server.managed() {
		config.Mode, config.Organization = Mode(saved[settingMode]), saved[settingOrganization]
		config.Accounts = config.Mode != ""
		config.Providers, err = server.savedProviders(ctx)
	}

	if err != nil {
		return err
	}

	rules, known := policies[config.Mode]

	if !known {
		rules = policies[Personal]
	}

	server.live.Store(&live{config: config, policy: rules, upstreams: server.connectAll(config.Providers)})
	return nil
}

func (server *Server) savedProviders(ctx context.Context) ([]Provider, error) {
	rows, err := server.queries.ListProviders(ctx)

	if err != nil {
		return nil, fmt.Errorf("settings: providers: %w", err)
	}

	providers := make([]Provider, len(rows))

	for index, row := range rows {
		providers[index] = Provider{ID: row.ID, Name: row.Name, Issuer: row.Issuer, ClientID: row.ClientID, Secret: row.Secret, Allow: listOf(row.Allow)}
	}

	return providers, nil
}

func (server *Server) connectAll(providers []Provider) map[string]*upstream {
	before := map[string]*upstream{}

	if loaded := server.current(); loaded != nil {
		maps.Copy(before, loaded.upstreams)
	}

	upstreams := map[string]*upstream{}

	for _, provider := range providers {
		client := provider.client()

		if old := before[client]; old != nil && reflect.DeepEqual(old.provider, provider) {
			upstreams[client] = old
			continue
		}

		upstreams[client] = newUpstream(provider, server.base.URL+pathCallback, server.now)
	}

	return upstreams
}

func (server *Server) freeProviderID(name string) string {
	id := strings.Map(func(char rune) rune {
		if (char >= 'a' && char <= 'z') || (char >= '0' && char <= '9') {
			return char
		}

		return -1
	}, strings.ToLower(name))

	if id == "" {
		id = "sso"
	}

	id = id[:min(len(id), 24)]
	taken := func(candidate string) bool {
		return slices.ContainsFunc(server.current().config.Providers, func(provider Provider) bool { return provider.ID == candidate })
	}

	for number, base := 2, id; taken(id); number++ {
		id = fmt.Sprintf("%s%d", base, number)
	}

	return id
}

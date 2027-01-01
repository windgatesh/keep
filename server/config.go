package server

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	envMode          = "WINDGATE_MODE"
	envOrganization  = "WINDGATE_ORGANIZATION"
	envURL           = "WINDGATE_URL"
	envListen        = "WINDGATE_LISTEN"
	envData          = "WINDGATE_DATA"
	envAccounts      = "WINDGATE_ACCOUNTS"
	envProviders     = "WINDGATE_PROVIDERS"
	envProvider      = "WINDGATE_PROVIDER_"
	envName          = "_NAME"
	envIssuer        = "_ISSUER"
	envClientID      = "_CLIENT_ID"
	envClientSecret  = "_CLIENT_SECRET"
	envAllow         = "_ALLOW"
	envTokenLifetime = "WINDGATE_TOKEN_LIFETIME"

	defaultListen        = ":8080"
	defaultData          = "data"
	defaultTokenLifetime = 10 * time.Minute

	schemeHTTP  = "http"
	schemeHTTPS = "https"
)

var (
	errNoSignIn       = errors.New("config: turn on " + envAccounts + " or set " + envProviders)
	errNoOrganization = errors.New("config: write the name of the company in " + envOrganization)
	errNoProvider     = errors.New("config: a business server needs at least one provider in " + envProviders)
	providerID        = regexp.MustCompile(`^[a-z0-9]{1,32}$`)
)

type Provider struct {
	ID       string
	Name     string
	Issuer   string
	ClientID string
	Secret   string
	Allow    []string
}

func (provider Provider) client() string {
	return ClientID + "." + provider.ID
}

type Config struct {
	Mode          Mode
	Organization  string
	URL           string
	Listen        string
	Data          string
	Accounts      bool
	Providers     []Provider
	TokenLifetime time.Duration
}

func LoadConfig(getenv func(string) string) (Config, error) {
	mode, err := modeFrom(strings.TrimSpace(getenv(envMode)))

	if err != nil {
		return Config{}, err
	}

	config := Config{Mode: mode, Organization: strings.TrimSpace(getenv(envOrganization)), Listen: defaultListen, Data: defaultData, Accounts: policies[mode].accounts, TokenLifetime: defaultTokenLifetime}
	address, err := publicAddress(envURL, getenv(envURL))

	if err != nil {
		return Config{}, err
	}

	if parsed, _ := url.Parse(address); parsed.Path != "" {
		return Config{}, fmt.Errorf("config: %s can't have a path", envURL)
	}

	config.URL = address

	if listen := getenv(envListen); listen != "" {
		config.Listen = listen
	}

	if data := getenv(envData); data != "" {
		config.Data = data
	}

	if raw := getenv(envAccounts); raw != "" {
		if config.Accounts, err = strconv.ParseBool(raw); err != nil {
			return Config{}, fmt.Errorf("config: %s must be true or false", envAccounts)
		}
	}

	if raw := getenv(envTokenLifetime); raw != "" {
		if config.TokenLifetime, err = time.ParseDuration(raw); err != nil || config.TokenLifetime <= 0 {
			return Config{}, fmt.Errorf("config: %s must be a duration such as 10m", envTokenLifetime)
		}
	}

	if config.Providers, err = loadProviders(getenv); err != nil {
		return Config{}, err
	}

	if mode == Business && config.Organization == "" {
		return Config{}, errNoOrganization
	}

	if mode == Business && len(config.Providers) == 0 {
		return Config{}, errNoProvider
	}

	if !config.Accounts && len(config.Providers) == 0 {
		return Config{}, errNoSignIn
	}

	return config, nil
}

func loadProviders(getenv func(string) string) ([]Provider, error) {
	var providers []Provider

	for _, id := range listOf(getenv(envProviders)) {
		if !providerID.MatchString(id) {
			return nil, fmt.Errorf("config: %s only takes short names such as entra,google", envProviders)
		}

		if slices.ContainsFunc(providers, func(provider Provider) bool { return provider.ID == id }) {
			return nil, fmt.Errorf("config: %s has %s twice", envProviders, id)
		}

		provider, err := loadProvider(getenv, id)

		if err != nil {
			return nil, err
		}

		providers = append(providers, provider)
	}

	return providers, nil
}

func loadProvider(getenv func(string) string, id string) (Provider, error) {
	prefix := envProvider + strings.ToUpper(id)
	read := func(name string) string { return strings.TrimSpace(getenv(prefix + name)) }
	provider := Provider{ID: id, Name: read(envName), Issuer: read(envIssuer), ClientID: read(envClientID), Secret: read(envClientSecret), Allow: listOf(read(envAllow))}

	if provider.Name == "" {
		provider.Name = id
	}

	if provider.ClientID == "" {
		return Provider{}, fmt.Errorf("config: %s is missing", prefix+envClientID)
	}

	if _, err := publicAddress(prefix+envIssuer, provider.Issuer); err != nil {
		return Provider{}, err
	}

	if provider.Issuer == googleIssuer && len(provider.Allow) == 0 {
		return Provider{}, fmt.Errorf("config: set %s, or anyone with a Google account could sign in", prefix+envAllow)
	}

	return provider, nil
}

func listOf(raw string) []string {
	var list []string

	for item := range strings.SplitSeq(raw, ",") {
		if item = strings.ToLower(strings.TrimSpace(item)); item != "" {
			list = append(list, item)
		}
	}

	return list
}

func publicAddress(name, raw string) (string, error) {
	parsed, err := url.Parse(strings.TrimSpace(raw))

	if err != nil || parsed.Host == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", fmt.Errorf("config: %s must be an address such as https://sync.example.com", name)
	}

	if parsed.Scheme != schemeHTTPS && (parsed.Scheme != schemeHTTP || !isLoopback(parsed.Hostname())) {
		return "", fmt.Errorf("config: %s must use https", name)
	}

	return strings.TrimRight(parsed.String(), "/"), nil
}

func isLoopback(host string) bool {
	address := net.ParseIP(host)
	return host == "localhost" || (address != nil && address.IsLoopback())
}

package server

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"

	"github.com/windgatesh/server/server/db"
)

const (
	companyClient = ClientID + ".company"
	companySecret = "a:secret/with+signs"
)

type fakeProvider struct {
	*httptest.Server
	t       *testing.T
	key     *ecdsa.PrivateKey
	now     func() time.Time
	nonce   string
	claims  map[string]any
	profile map[string]any
	refresh string
	failure string
	renewed int
}

func newFakeProvider(t *testing.T) *fakeProvider {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)

	if err != nil {
		t.Fatal(err)
	}

	fake := &fakeProvider{t: t, key: key, refresh: "upstream-0", claims: map[string]any{"sub": "ana-id", "name": "Ana", "email": "ana@example.com", "email_verified": true}}
	mux := http.NewServeMux()
	mux.HandleFunc("GET "+pathDiscovery, func(writer http.ResponseWriter, _ *http.Request) {
		respondJSON(writer, http.StatusOK, map[string]any{
			"issuer": fake.URL, "authorization_endpoint": fake.URL + "/authorize", "token_endpoint": fake.URL + "/token", "jwks_uri": fake.URL + "/keys", "userinfo_endpoint": fake.URL + "/me",
			"id_token_signing_alg_values_supported": []string{"ES256"}, "scopes_supported": []string{"openid", "offline_access"}, "token_endpoint_auth_methods_supported": []string{"client_secret_basic"},
		})
	})
	mux.HandleFunc("GET /keys", func(writer http.ResponseWriter, _ *http.Request) {
		respondJSON(writer, http.StatusOK, jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{Key: key.Public(), KeyID: "1", Algorithm: "ES256", Use: "sig"}}})
	})
	mux.HandleFunc("GET /me", func(writer http.ResponseWriter, _ *http.Request) { respondJSON(writer, http.StatusOK, fake.profile) })
	mux.HandleFunc("POST /token", fake.token)
	fake.Server = httptest.NewServer(mux)
	t.Cleanup(fake.Close)
	return fake
}

func (fake *fakeProvider) token(writer http.ResponseWriter, request *http.Request) {
	client, secret, _ := request.BasicAuth()

	if secret, _ = url.QueryUnescape(secret); client != "at-company" || secret != companySecret {
		respondError(writer, http.StatusUnauthorized, "invalid_client")
		return
	}

	if fake.failure != "" {
		respondError(writer, http.StatusBadRequest, fake.failure)
		return
	}

	if request.PostFormValue("grant_type") == grantRefresh {
		if request.PostFormValue("refresh_token") != fake.refresh {
			respondError(writer, http.StatusBadRequest, errInvalidGrant)
			return
		}

		fake.renewed++
		fake.refresh += "+"
	}

	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.ES256, Key: jose.JSONWebKey{Key: fake.key, KeyID: "1"}}, nil)

	if err != nil {
		fake.t.Error(err)
		return
	}

	now := fake.now()
	signed, err := jwt.Signed(signer).Claims(jwt.Claims{Issuer: fake.URL, Audience: jwt.Audience{"at-company"}, IssuedAt: jwt.NewNumericDate(now), Expiry: jwt.NewNumericDate(now.Add(time.Hour))}).
		Claims(map[string]any{"nonce": fake.nonce}).Claims(fake.claims).Serialize()

	if err != nil {
		fake.t.Error(err)
		return
	}

	answer := map[string]any{"access_token": "access", "token_type": "Bearer", "expires_in": 3600, "id_token": signed}

	if fake.refresh != "" {
		answer["refresh_token"] = fake.refresh
	}

	respondJSON(writer, http.StatusOK, answer)
}

func companyBench(t *testing.T, allow ...string) (*bench, *fakeProvider) {
	t.Helper()
	fake := newFakeProvider(t)
	pool, err := db.Open(t.Context(), filepath.Join(t.TempDir(), "sync.db"))

	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { pool.Close() })
	bench := &bench{t: t, now: time.Now(), members: NewMembers(pool, testAddress)}
	fake.now = func() time.Time { return bench.now }
	server, err := New(t.Context(), Options{
		Config: Config{
			Mode: Business, Organization: "Acme", URL: testAddress, TokenLifetime: defaultTokenLifetime,
			Providers: []Provider{{ID: "company", Name: "Company", Issuer: fake.URL, ClientID: "at-company", Secret: companySecret, Allow: allow}},
		},
		Pool: pool,
		Log:  slog.New(slog.DiscardHandler),
		Now:  fake.now,
	})

	if err != nil {
		t.Fatal(err)
	}

	bench.server, bench.handler = server, server.Handler()
	return bench, fake
}

func (bench *bench) leave(fake *fakeProvider) (string, string) {
	bench.t.Helper()
	answer := bench.send(http.MethodGet, authorizeLink(func(query url.Values) { query.Set("client_id", companyClient) }), "")
	target, err := url.Parse(answer.Header().Get("Location"))

	if err != nil || answer.Code != http.StatusSeeOther || !strings.HasPrefix(target.String(), fake.URL+"/authorize?") {
		bench.t.Fatalf("got %d to %q, want the provider", answer.Code, target)
	}

	query := target.Query()

	if query.Get("redirect_uri") != testAddress+pathCallback || query.Get("code_challenge_method") != methodS256 || query.Get("scope") != "openid profile email offline_access" {
		bench.t.Fatalf("got %q, want this server's callback, PKCE and offline access", target)
	}

	fake.nonce = query.Get("nonce")
	cookie, _, _ := strings.Cut(answer.Header().Get("Set-Cookie"), ";")
	return pathCallback + "?" + url.Values{"code": {"upstream"}, "state": {query.Get("state")}}.Encode(), cookie
}

func (bench *bench) enter(fake *fakeProvider) url.Values {
	bench.t.Helper()
	link, cookie := bench.leave(fake)
	answer := bench.send(http.MethodGet, link, "", "Cookie", cookie)
	target, err := url.Parse(answer.Header().Get("Location"))

	if err != nil || answer.Code != http.StatusSeeOther || !strings.HasPrefix(target.String(), testRedirect) || target.Query().Get("state") != "state" {
		bench.t.Fatalf("got %d to %q, want the app", answer.Code, target)
	}

	return target.Query()
}

func (bench *bench) memberExchange(client, code string) *httptest.ResponseRecorder {
	return bench.form(pathToken, url.Values{"client_id": {client}, "grant_type": {grantCode}, "code": {code}, "redirect_uri": {testRedirect}, "code_verifier": {testVerifier}})
}

func (bench *bench) memberRenew(client, refresh string) *httptest.ResponseRecorder {
	return bench.form(pathToken, url.Values{"client_id": {client}, "grant_type": {grantRefresh}, "refresh_token": {refresh}})
}

func (bench *bench) vaultStatus(token string) int {
	return bench.send(http.MethodGet, pathVault, "", "Authorization", bearerPrefix+token).Code
}

func TestProviderSignInOpensAVault(t *testing.T) {
	bench, fake := companyBench(t)
	tokens := bench.tokens(bench.memberExchange(companyClient, bench.enter(fake).Get("code")))

	if got := bench.vaultStatus(tokens.IDToken); got != http.StatusNotFound {
		t.Fatalf("got %d, want 404 before the first sync", got)
	}

	fake.claims["name"] = "Ana Renamed"
	bench.tokens(bench.memberExchange(companyClient, bench.enter(fake).Get("code")))
	list, err := bench.members.List(t.Context())

	if err != nil || len(list) != 1 || list[0].Name != "Ana Renamed" {
		t.Fatalf("got %+v, %v, want one member with the new name", list, err)
	}

	if err := bench.members.Remove(t.Context(), list[0].ID); err != nil {
		t.Fatal(err)
	}

	if got := bench.vaultStatus(tokens.IDToken); got != http.StatusUnauthorized {
		t.Fatalf("got %d for a removed member, want 401", got)
	}

	if answer := bench.memberRenew(companyClient, tokens.RefreshToken); answer.Code != http.StatusBadRequest {
		t.Fatalf("got %d renewing a removed member, want 400", answer.Code)
	}
}

func TestProfileComesFromUserInfoWhenTheTokenIsThin(t *testing.T) {
	bench, fake := companyBench(t, "example.com")
	fake.claims = map[string]any{"sub": "ana-id"}
	fake.profile = map[string]any{"sub": "ana-id", "name": "Ana", "email": "ana@example.com", "email_verified": "true"}

	if bench.enter(fake).Get("code") == "" {
		t.Fatal("want the profile read from userinfo")
	}

	fake.profile["sub"] = "someone-else"

	if bench.enter(fake).Get("code") != "" {
		t.Fatal("got in with the profile of another person")
	}
}

func TestOnlyAllowedPeopleEnter(t *testing.T) {
	cases := map[string]struct {
		allow  string
		claims map[string]any
		enters bool
	}{
		"domain":            {"example.com", map[string]any{"email": "ana@Example.com", "email_verified": true}, true},
		"email":             {"ana@example.com", map[string]any{"email": "ana@example.com", "email_verified": true}, true},
		"another email":     {"ana@example.com", map[string]any{"email": "eve@example.com", "email_verified": true}, false},
		"lookalike domain":  {"example.com", map[string]any{"email": "eve@evil-example.com", "email_verified": true}, false},
		"unverified":        {"example.com", map[string]any{"email": "ana@example.com", "email_verified": false}, false},
		"google workspace":  {"example.com", map[string]any{"email": "ana@alias.com", "email_verified": true, "hd": "example.com"}, true},
		"another workspace": {"example.com", map[string]any{"email": "ana@other.com", "email_verified": true, "hd": "other.com"}, false},
	}

	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			bench, fake := companyBench(t, test.allow)
			fake.claims = test.claims
			fake.claims["sub"], fake.claims["name"] = "id", "Someone"

			if got := bench.enter(fake).Get("code") != ""; got != test.enters {
				t.Fatalf("got in=%v, want %v", got, test.enters)
			}
		})
	}
}

func TestCallbackNeedsTheSameBrowserAndNonce(t *testing.T) {
	bench, fake := companyBench(t)
	link, _ := bench.leave(fake)

	if answer := bench.send(http.MethodGet, link, ""); answer.Code != http.StatusBadRequest {
		t.Fatalf("got %d from another browser, want 400", answer.Code)
	}

	link, cookie := bench.leave(fake)
	fake.nonce = "replayed"
	target, _ := url.Parse(bench.send(http.MethodGet, link, "", "Cookie", cookie).Header().Get("Location"))

	if target.Query().Get("code") != "" {
		t.Fatal("got in with a replayed identity")
	}

	if answer := bench.send(http.MethodGet, link, "", "Cookie", cookie); answer.Code != http.StatusBadRequest {
		t.Fatalf("got %d using the link twice, want 400", answer.Code)
	}
}

func TestLeavingTheCompanyEndsTheSession(t *testing.T) {
	bench, fake := companyBench(t)
	tokens := bench.tokens(bench.memberExchange(companyClient, bench.enter(fake).Get("code")))

	for range 3 {
		bench.now = bench.now.Add(defaultTokenLifetime)
		tokens = bench.tokens(bench.memberRenew(companyClient, tokens.RefreshToken))
	}

	if fake.renewed != 3 {
		t.Fatalf("got %d checks with the provider, want 3", fake.renewed)
	}

	bench.now = bench.now.Add(defaultTokenLifetime)
	fake.failure = "invalid_client"

	if answer := bench.memberRenew(companyClient, tokens.RefreshToken); answer.Code != http.StatusServiceUnavailable {
		t.Fatalf("got %d with the provider failing, want 503", answer.Code)
	}

	fake.failure = ""
	tokens = bench.tokens(bench.memberRenew(companyClient, tokens.RefreshToken))
	bench.now = bench.now.Add(defaultTokenLifetime)
	fake.failure = errInvalidGrant

	if answer := bench.memberRenew(companyClient, tokens.RefreshToken); answer.Code != http.StatusBadRequest {
		t.Fatalf("got %d after leaving, want 400", answer.Code)
	}

	fake.failure = ""

	if answer := bench.memberRenew(companyClient, tokens.RefreshToken); answer.Code != http.StatusBadRequest {
		t.Fatalf("got %d, want the session closed for good", answer.Code)
	}
}

func TestSessionsTheProviderCantConfirmEndSoon(t *testing.T) {
	bench, fake := companyBench(t)
	fake.refresh = ""
	tokens := bench.tokens(bench.memberExchange(companyClient, bench.enter(fake).Get("code")))
	bench.now = bench.now.Add(policies[Business].unchecked - time.Minute)
	tokens = bench.tokens(bench.memberRenew(companyClient, tokens.RefreshToken))
	bench.now = bench.now.Add(2 * time.Minute)

	if answer := bench.memberRenew(companyClient, tokens.RefreshToken); answer.Code != http.StatusBadRequest {
		t.Fatalf("got %d, want the session over", answer.Code)
	}
}

func TestClientsDontMix(t *testing.T) {
	bench, fake := companyBench(t)

	if answer := bench.memberExchange(ClientID, bench.enter(fake).Get("code")); answer.Code == http.StatusOK {
		t.Fatal("got tokens for another client")
	}

	if answer := bench.send(http.MethodGet, authorizeLink(nil), ""); answer.Code != http.StatusBadRequest {
		t.Fatalf("got %d, want own accounts closed on a business server", answer.Code)
	}

	link := authorizeLink(func(query url.Values) { query.Set("client_id", companyClient) })

	if answer := bench.form(link, url.Values{"username": {"ana"}, "password": {testPassword}}); answer.Code != http.StatusBadRequest {
		t.Fatalf("got %d, want passwords refused for a provider", answer.Code)
	}
}

func TestInfoNeverShowsSecrets(t *testing.T) {
	bench, _ := companyBench(t)
	body := bench.send(http.MethodGet, pathInfo, "").Body.String()
	var info struct {
		Mode         Mode
		Organization string
		Providers    []struct{ Name, Issuer, ClientID string }
	}

	if err := json.Unmarshal([]byte(body), &info); err != nil {
		t.Fatal(err)
	}

	if strings.Contains(body, "secret") || info.Mode != Business || info.Organization != "Acme" || len(info.Providers) != 1 || info.Providers[0].Issuer != testAddress || info.Providers[0].ClientID != companyClient {
		t.Fatalf("got %s, want only what the app needs", body)
	}
}

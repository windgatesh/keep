package server

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/windgatesh/server/server/db"
)

const bossEmail = "laura@acme.example"

type panelBench struct {
	*bench
	server *Server
}

type browser struct {
	*panelBench
	cookie string
}

func newPanel(t *testing.T, config Config) *panelBench {
	t.Helper()
	pool, err := db.Open(t.Context(), filepath.Join(t.TempDir(), "sync.db"))

	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { pool.Close() })
	config.URL, config.TokenLifetime = testAddress, defaultTokenLifetime
	panel := &panelBench{bench: &bench{t: t, now: time.Now(), members: NewMembers(pool, testAddress)}}
	panel.server, err = New(t.Context(), Options{Config: config, Pool: pool, Log: slog.New(slog.DiscardHandler), Now: func() time.Time { return panel.now }, Web: fstest.MapFS{pageHome: {Data: []byte("panel")}}})

	if err != nil {
		t.Fatal(err)
	}

	panel.handler = panel.server.Handler()
	return panel
}

func (panel *panelBench) browser() *browser {
	return &browser{panelBench: panel}
}

func (browser *browser) call(method, target string, body any, want int) map[string]any {
	browser.t.Helper()
	raw, err := json.Marshal(body)

	if err != nil {
		browser.t.Fatal(err)
	}

	answer := browser.send(method, target, string(raw), "Cookie", browser.cookie)

	if answer.Code != want {
		browser.t.Fatalf("%s %s: got %d %s, want %d", method, target, answer.Code, answer.Body, want)
	}

	browser.keep(answer)
	parsed := map[string]any{}

	if answer.Body.Len() > 0 {
		if err := json.Unmarshal(answer.Body.Bytes(), &parsed); err != nil {
			browser.t.Fatal(err)
		}
	}

	return parsed
}

func (browser *browser) keep(answer *httptest.ResponseRecorder) {
	for _, cookie := range answer.Result().Cookies() {
		if cookie.Name == visitCookie {
			browser.cookie = cookie.Name + "=" + cookie.Value
		}
	}
}

func (browser *browser) enroll(step map[string]any) []byte {
	browser.t.Helper()
	secret, err := totpText.DecodeString(step["secret"].(string))

	if err != nil || len(secret) != totpSecretSize {
		browser.t.Fatalf("got %v, want a new key", step)
	}

	browser.typeCode(step, secret, http.StatusNoContent)
	return secret
}

func (browser *browser) typeCode(step map[string]any, secret []byte, want int) {
	browser.t.Helper()
	code := codeAt(secret, browser.now.Unix()/totpPeriod)
	browser.call(http.MethodPost, "/api/session/code", map[string]any{"ticket": step["ticket"], "code": code}, want)
}

func (panel *panelBench) owner() (*browser, []byte) {
	panel.t.Helper()
	browser := panel.browser()
	step := browser.call(http.MethodPost, "/api/setup/account", map[string]any{
		"code": panel.server.setupCode, "mode": "business", "organization": "Acme", "name": "Laura", "email": bossEmail, "password": testPassword,
	}, http.StatusOK)
	return browser, browser.enroll(step)
}

func (panel *panelBench) join(owner *browser, name, role string) *browser {
	panel.t.Helper()
	link := owner.call(http.MethodPost, "/api/invites", map[string]any{"name": name, "email": strings.ToLower(name) + "@acme.example", "role": role}, http.StatusCreated)["link"]
	_, token, _ := strings.Cut(link.(string), "#")
	guest := panel.browser()
	guest.enroll(guest.call(http.MethodPost, "/api/links/accept", map[string]any{"token": token, "password": testPassword}, http.StatusOK))
	guest.call(http.MethodPost, "/api/links/accept", map[string]any{"token": token, "password": testPassword}, http.StatusGone)
	return guest
}

func (browser *browser) id(name string) string {
	browser.t.Helper()

	for _, entry := range browser.call(http.MethodGet, "/api/people", nil, http.StatusOK)["people"].([]any) {
		if person := entry.(map[string]any); person["name"] == name {
			return person["id"].(string)
		}
	}

	browser.t.Fatalf("%s isn't on the list", name)
	return ""
}

func TestSetupNeedsTheCodeAndHappensOnce(t *testing.T) {
	panel := newPanel(t, Config{})
	code := panel.server.setupCode
	account := map[string]any{"code": "WRONG", "mode": "business", "organization": "Acme", "name": "Eve", "email": "eve@acme.example", "password": testPassword}
	stranger := panel.browser()
	stranger.call(http.MethodPost, "/api/setup/account", account, http.StatusForbidden)
	owner, _ := panel.owner()
	account["code"] = code
	stranger.call(http.MethodPost, "/api/setup/account", account, http.StatusForbidden)
	account["code"] = ""
	stranger.call(http.MethodPost, "/api/setup/account", account, http.StatusForbidden)
	state := owner.call(http.MethodGet, "/api/state", nil, http.StatusOK)

	if state["setup"] != false || state["mode"] != "business" || state["organization"] != "Acme" || state["twoStep"] != true || state["me"].(map[string]any)["role"] != RoleOwner {
		t.Fatalf("got %v, want a finished company server with its owner inside", state)
	}
}

func TestGuessingTheSetupCodeSlowsDown(t *testing.T) {
	stranger := newPanel(t, Config{}).browser()

	for range freeAttempts + 1 {
		stranger.send(http.MethodPost, "/api/setup/check", `{"code":"AAAA-AAAA"}`)
		stranger.now = stranger.now.Add(time.Second)
	}

	stranger.call(http.MethodPost, "/api/setup/check", map[string]any{"code": "AAAA-AAAA"}, http.StatusTooManyRequests)
}

func TestRolesDecideWhoManagesWhom(t *testing.T) {
	panel := newPanel(t, Config{})
	owner, _ := panel.owner()
	admin, member := panel.join(owner, "Marta", RoleAdmin), panel.join(owner, "Diego", RoleMember)
	panel.join(owner, "Sara", RoleAdmin)
	laura, sara, diego, marta := owner.id("Laura"), owner.id("Sara"), owner.id("Diego"), owner.id("Marta")
	invite := map[string]any{"name": "Eve", "email": "eve@acme.example", "role": RoleAdmin}

	cases := []struct {
		name         string
		who          *browser
		method, path string
		body         any
		want         int
	}{
		{"member lists", member, http.MethodGet, "/api/people", nil, http.StatusForbidden},
		{"member invites", member, http.MethodPost, "/api/invites", invite, http.StatusForbidden},
		{"stranger lists", panel.browser(), http.MethodGet, "/api/people", nil, http.StatusUnauthorized},
		{"admin invites an admin", admin, http.MethodPost, "/api/invites", invite, http.StatusForbidden},
		{"admin resets the owner", admin, http.MethodPost, "/api/people/" + laura + "/reset", nil, http.StatusForbidden},
		{"admin removes an admin", admin, http.MethodDelete, "/api/people/" + sara, nil, http.StatusForbidden},
		{"admin promotes", admin, http.MethodPut, "/api/people/" + diego + "/role", map[string]any{"role": RoleAdmin}, http.StatusForbidden},
		{"admin removes themself", admin, http.MethodDelete, "/api/people/" + marta, nil, http.StatusForbidden},
		{"owner removes themself", owner, http.MethodDelete, "/api/people/" + laura, nil, http.StatusForbidden},
		{"owner makes an owner", owner, http.MethodPut, "/api/people/" + diego + "/role", map[string]any{"role": RoleOwner}, http.StatusUnprocessableEntity},
		{"admin removes a member", admin, http.MethodDelete, "/api/people/" + diego, nil, http.StatusNoContent},
		{"owner demotes an admin", owner, http.MethodPut, "/api/people/" + sara + "/role", map[string]any{"role": RoleMember}, http.StatusNoContent},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			raw, _ := json.Marshal(test.body)

			if got := test.who.send(test.method, test.path, string(raw), "Cookie", test.who.cookie); got.Code != test.want {
				t.Fatalf("got %d %s, want %d", got.Code, got.Body, test.want)
			}
		})
	}

	if state := member.call(http.MethodGet, "/api/state", nil, http.StatusOK); state["me"] != nil {
		t.Fatalf("got %v, want the removed member signed out", state["me"])
	}
}

func TestCodesWorkOnce(t *testing.T) {
	panel := newPanel(t, Config{})
	_, secret := panel.owner()
	again := panel.browser()
	signIn := func() map[string]any {
		return again.call(http.MethodPost, "/api/session", map[string]any{"email": bossEmail, "password": testPassword}, http.StatusOK)
	}
	step := signIn()

	if step["secret"] != "" || again.cookie != "" {
		t.Fatalf("got %v, want only the code to be asked", step)
	}

	again.typeCode(step, secret, http.StatusUnauthorized)
	panel.now = panel.now.Add(totpPeriod * time.Second)
	again.typeCode(step, secret, http.StatusNoContent)
	again.typeCode(step, secret, http.StatusGone)
}

func TestKnownCodes(t *testing.T) {
	for at, want := range map[int64]string{59: "287082", 1111111109: "081804", 2000000000: "279037"} {
		if got := codeAt([]byte("12345678901234567890"), at/totpPeriod); got != want {
			t.Errorf("at %d: got %s, want %s", at, got, want)
		}
	}
}

func TestAppSignInAsksForTheCode(t *testing.T) {
	panel := newPanel(t, Config{})
	_, secret := panel.owner()
	panel.now = panel.now.Add(totpPeriod * time.Second)
	answer := panel.form(authorizeLink(nil), url.Values{"username": {bossEmail}, "password": {testPassword}})
	_, rest, asked := strings.Cut(answer.Body.String(), `name="ticket" value="`)
	ticket, _, _ := strings.Cut(rest, `"`)

	if answer.Code != http.StatusOK || !asked || strings.Contains(rest, "data:image") {
		t.Fatalf("got %d %s, want the code page", answer.Code, answer.Body)
	}

	wrong := panel.form(authorizeLink(nil), url.Values{"ticket": {ticket}, "code": {"000"}})

	if wrong.Code != http.StatusUnauthorized {
		t.Fatalf("got %d, want the wrong code refused", wrong.Code)
	}

	right := panel.form(authorizeLink(nil), url.Values{"ticket": {ticket}, "code": {codeAt(secret, panel.now.Unix()/totpPeriod)}})
	target, err := url.Parse(right.Header().Get("Location"))

	if err != nil || right.Code != http.StatusSeeOther || target.Query().Get("code") == "" {
		t.Fatalf("got %d to %q, want the app", right.Code, target)
	}

	tokens := panel.tokens(panel.exchange(target.Query().Get("code"), testVerifier))

	if got := panel.vaultStatus(tokens.AccessToken); got != http.StatusNotFound {
		t.Fatalf("got %d, want an empty vault", got)
	}
}

func TestAppSignInShowsThePictureBeforeTheCode(t *testing.T) {
	panel := newPanel(t, Config{})
	panel.owner()

	if err := panel.server.accounts.Add(t.Context(), "elena@acme.example", testPassword); err != nil {
		t.Fatal(err)
	}

	scan := panel.form(authorizeLink(nil), url.Values{"username": {"elena@acme.example"}, "password": {testPassword}})
	_, rest, _ := strings.Cut(scan.Body.String(), `name="ticket" value="`)
	ticket, _, _ := strings.Cut(rest, `"`)

	tests := []struct {
		name            string
		form            url.Values
		status          int
		picture, typing bool
	}{
		{"continue", url.Values{"ticket": {ticket}, "step": {"code"}}, http.StatusOK, false, true},
		{"wrong code", url.Values{"ticket": {ticket}, "code": {"000"}}, http.StatusUnauthorized, false, true},
		{"back", url.Values{"ticket": {ticket}, "step": {"scan"}}, http.StatusOK, true, false},
		{"unknown ticket", url.Values{"ticket": {"other"}, "step": {"code"}}, http.StatusUnauthorized, false, false},
	}

	for _, test := range tests {
		answer := panel.form(authorizeLink(nil), test.form)
		page := answer.Body.String()
		picture, typing := strings.Contains(page, `alt="QR code"`), strings.Contains(page, `name="code"`)

		if answer.Code != test.status || picture != test.picture || typing != test.typing {
			t.Errorf("%s: got %d, picture %t, code %t, want %d, %t, %t", test.name, answer.Code, picture, typing, test.status, test.picture, test.typing)
		}
	}
}

func TestResetLinkReplacesPasswordAndCode(t *testing.T) {
	panel := newPanel(t, Config{})
	owner, _ := panel.owner()
	member := panel.join(owner, "Diego", RoleMember)
	link := owner.call(http.MethodPost, "/api/people/"+owner.id("Diego")+"/reset", nil, http.StatusCreated)["link"]
	_, token, _ := strings.Cut(link.(string), "#")
	back := panel.browser()
	step := back.call(http.MethodPost, "/api/links/accept", map[string]any{"token": token, "password": "another long password"}, http.StatusOK)

	if member.call(http.MethodGet, "/api/state", nil, http.StatusOK)["me"] != nil {
		t.Fatal("the old browser is still inside")
	}

	back.enroll(step)
}

func TestInvitesExpire(t *testing.T) {
	panel := newPanel(t, Config{})
	owner, _ := panel.owner()
	link := owner.call(http.MethodPost, "/api/invites", map[string]any{"name": "Diego", "email": "diego@acme.example"}, http.StatusCreated)["link"]
	_, token, _ := strings.Cut(link.(string), "#")
	guest := panel.browser()
	guest.call(http.MethodPost, "/api/links/open", map[string]any{"token": token}, http.StatusOK)
	panel.now = panel.now.Add(inviteLifetime + time.Minute)
	guest.call(http.MethodPost, "/api/links/open", map[string]any{"token": token}, http.StatusGone)
	guest.call(http.MethodPost, "/api/links/accept", map[string]any{"token": token, "password": testPassword}, http.StatusGone)
}

func TestOtherSitesCannotUseThePanel(t *testing.T) {
	panel := newPanel(t, Config{})
	owner, _ := panel.owner()
	answer := owner.send(http.MethodPut, "/api/two-step", `{"on":false}`, "Cookie", owner.cookie, "Origin", "https://evil.example")

	if answer.Code != http.StatusForbidden {
		t.Fatalf("got %d, want 403", answer.Code)
	}
}

func TestSetupThroughTheCompanyProvider(t *testing.T) {
	panel := newPanel(t, Config{})
	fake := newFakeProvider(t)
	fake.now = func() time.Time { return panel.now }
	first := panel.browser()
	link := first.send(http.MethodPost, "/api/setup/provider", `{"code":"`+panel.server.setupCode+`","mode":"business","organization":"Acme","provider":{"name":"Company","issuer":"`+fake.URL+`","clientId":"at-company","secret":"`+companySecret+`"}}`)
	var answer map[string]string

	if err := json.Unmarshal(link.Body.Bytes(), &answer); err != nil || link.Code != http.StatusOK {
		t.Fatalf("got %d %s", link.Code, link.Body)
	}

	target, err := url.Parse(answer["link"])

	if err != nil {
		t.Fatal(err)
	}

	fake.nonce = target.Query().Get("nonce")
	cookie, _, _ := strings.Cut(link.Header().Get("Set-Cookie"), ";")
	back := first.send(http.MethodGet, pathCallback+"?"+url.Values{"code": {"upstream"}, "state": {target.Query().Get("state")}}.Encode(), "", "Cookie", cookie)
	first.keep(back)
	state := first.call(http.MethodGet, "/api/state", nil, http.StatusOK)

	if back.Header().Get("Location") != pathReady || state["setup"] != false || state["me"].(map[string]any)["role"] != RoleOwner {
		t.Fatalf("got %q and %v, want the first person to be the owner", back.Header().Get("Location"), state)
	}

	first.call(http.MethodDelete, "/api/providers/company", nil, http.StatusConflict)
}

func TestRemovedProviderClosesItsDoor(t *testing.T) {
	panel := newPanel(t, Config{})
	owner, _ := panel.owner()
	fake := newFakeProvider(t)
	fake.now = func() time.Time { return panel.now }
	owner.call(http.MethodPost, "/api/providers", map[string]any{"name": "Company", "issuer": fake.URL, "clientId": "at-company", "secret": companySecret}, http.StatusCreated)
	tokens := panel.tokens(panel.memberExchange(companyClient, panel.enter(fake).Get("code")))
	owner.call(http.MethodDelete, "/api/providers/company", nil, http.StatusNoContent)

	if got := panel.vaultStatus(tokens.AccessToken); got != http.StatusUnauthorized {
		t.Errorf("vault: got %d, want 401", got)
	}

	if got := panel.memberRenew(companyClient, tokens.RefreshToken).Code; got != http.StatusUnauthorized && got != http.StatusBadRequest {
		t.Errorf("renew: got %d, want it refused", got)
	}
}

func TestManagedServerOnlyAsksForTheOwner(t *testing.T) {
	panel := newPanel(t, Config{Mode: Business, Organization: "Acme", Accounts: true})
	owner := panel.browser()
	owner.call(http.MethodPost, "/api/setup/account", map[string]any{"code": panel.server.setupCode, "mode": "personal", "name": "Laura", "email": bossEmail, "password": testPassword}, http.StatusOK)
	state := owner.call(http.MethodGet, "/api/state", nil, http.StatusOK)

	if state["mode"] != "business" || state["managed"] != true {
		t.Fatalf("got %v, want the file to win", state)
	}

	owner.call(http.MethodPut, "/api/organization", map[string]any{"name": "Evil"}, http.StatusConflict)
}

func TestPagesAllowOnlyTheirOwnScripts(t *testing.T) {
	pages := newPages(fstest.MapFS{"index.html": {Data: []byte("<script src=\"a.js\"></script><script>1</script>")}, "people.html": {Data: []byte("people")}, "404.html": {Data: []byte("lost")}})

	for target, want := range map[string]int{"/": http.StatusOK, "/people": http.StatusOK, "/nothing": http.StatusNotFound, "/../go.mod": http.StatusNotFound} {
		recorder := httptest.NewRecorder()
		pages.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, target, nil))

		if recorder.Code != want || recorder.Header().Get("Content-Security-Policy") == "" {
			t.Errorf("%s: got %d, want %d with a policy", target, recorder.Code, want)
		}
	}

	if got := pages.policies["index.html"]; !strings.Contains(got, "'sha256-a4ayc/80/OGda4BO/1o/V0etpOqiLx1JwB5S3beHW0s='") {
		t.Errorf("got %q, want the hash of the script", got)
	}
}

func TestEachSyncIsCountedOnceAndForgottenLater(t *testing.T) {
	panel := newPanel(t, Config{})
	owner, secret := panel.owner()
	panel.now = panel.now.Truncate(time.Hour).Add(time.Hour)
	step := panel.form(authorizeLink(nil), url.Values{"username": {bossEmail}, "password": {testPassword}})
	_, rest, _ := strings.Cut(step.Body.String(), `name="ticket" value="`)
	ticket, _, _ := strings.Cut(rest, `"`)
	entered := panel.form(authorizeLink(nil), url.Values{"ticket": {ticket}, "code": {codeAt(secret, panel.now.Unix()/totpPeriod)}})
	target, err := url.Parse(entered.Header().Get("Location"))

	if err != nil {
		t.Fatal(err)
	}

	bearer := bearerPrefix + panel.tokens(panel.exchange(target.Query().Get("code"), testVerifier)).AccessToken
	read := func() string {
		return panel.send(http.MethodGet, pathVault, "", "Authorization", bearer).Header().Get(headerETag)
	}
	read()
	panel.send(http.MethodPut, pathVault, "sealed", "Authorization", bearer, headerNoMatch, anyVersion)
	version := read()
	panel.send(http.MethodPut, pathVault, "sealed again", "Authorization", bearer, headerMatch, version)
	answer := owner.call(http.MethodGet, "/api/overview", nil, http.StatusOK)
	syncs, signIns := answer["syncs"].([]any), answer["signIns"].([]any)

	if len(syncs) != 1 || syncs[0].(map[string]any)["count"] != 2.0 || syncs[0].(map[string]any)["hour"] != float64(panel.now.Unix()) || answer["lastSync"] != float64(panel.now.Unix()) {
		t.Errorf("got %v, want two syncs in this hour", answer)
	}

	if len(signIns) != 1 || signIns[0].(map[string]any)["entered"] != 1.0 {
		t.Errorf("got %v, want one sign-in", signIns)
	}

	panel.now = panel.now.Add(syncLifetime + 2*time.Hour)
	panel.server.countSync(t.Context())
	rows, err := panel.server.queries.ListSyncs(t.Context(), 0)

	if err != nil || len(rows) != 1 {
		t.Errorf("got %v %v, want only the new hour", rows, err)
	}
}

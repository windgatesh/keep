package server

import (
	"bytes"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"testing"
	"time"
)

type app struct {
	*bench
	token  string
	id     string
	public []byte
}

func newPublicKey(t *testing.T) []byte {
	t.Helper()
	key, err := ecdh.X25519().GenerateKey(rand.Reader)

	if err != nil {
		t.Fatal(err)
	}

	return key.PublicKey().Bytes()
}

func (panel *panelBench) app(client, id string) *app {
	panel.t.Helper()
	token, err := panel.server.sign(client, id, identity{})

	if err != nil {
		panel.t.Fatal(err)
	}

	app := &app{bench: panel.bench, token: token, id: id, public: newPublicKey(panel.t)}
	app.ask(http.MethodPut, pathKey, map[string]any{"public": app.public}, http.StatusNoContent)
	return app
}

func (app *app) ask(method, target string, body any, want int) []byte {
	app.t.Helper()
	raw, err := json.Marshal(body)

	if err != nil {
		app.t.Fatal(err)
	}

	answer := app.send(method, target, string(raw), "Authorization", bearerPrefix+app.token)

	if answer.Code != want {
		app.t.Fatalf("%s %s: got %d %s, want %d", method, target, answer.Code, answer.Body, want)
	}

	return answer.Body.Bytes()
}

func (app *app) teams() []sharedTeam {
	app.t.Helper()
	var answer struct{ Teams []sharedTeam }

	if err := json.Unmarshal(app.ask(http.MethodGet, pathTeams, nil, http.StatusOK), &answer); err != nil {
		app.t.Fatal(err)
	}

	return answer.Teams
}

func (app *app) grant(sealed string) teamGrant {
	return teamGrant{Person: app.id, Public: app.public, Sealed: []byte(sealed)}
}

func (app *app) save(team, expected string, epoch int64, want int, grants ...teamGrant) string {
	app.t.Helper()
	var answer struct{ Version string }
	raw := app.ask(http.MethodPut, pathTeams+"/"+team+"/vault", map[string]any{"expected": expected, "epoch": epoch, "rotate": len(grants) > 0, "sealed": []byte("sealed"), "servers": 2, "keys": 1, "grants": grants}, want)

	if err := json.Unmarshal(raw, &answer); err != nil {
		app.t.Fatal(err)
	}

	return answer.Version
}

func TestTeamsShareWithTheirPeopleOnly(t *testing.T) {
	panel := newPanel(t, Config{})
	boss, _ := panel.boss()
	panel.join(boss, "Marta")
	panel.join(boss, "Diego")
	panel.join(boss, "Eve")
	team := boss.call(http.MethodPost, "/api/teams", map[string]any{"name": "Infra"}, http.StatusCreated)["id"].(string)
	path := "/api/teams/" + team + "/people/"
	boss.call(http.MethodPut, path+boss.id("Marta"), map[string]any{"access": accessEdit}, http.StatusNoContent)
	boss.call(http.MethodPut, path+boss.id("Diego"), map[string]any{"access": accessUse}, http.StatusNoContent)
	marta, diego, eve := panel.app(ClientID, boss.id("Marta")), panel.app(ClientID, boss.id("Diego")), panel.app(ClientID, boss.id("Eve"))

	if got := eve.teams(); len(got) != 0 {
		t.Fatalf("got %+v for someone outside, want nothing", got)
	}

	eve.ask(http.MethodGet, pathTeams+"/"+team+"/vault", nil, http.StatusForbidden)
	diego.save(team, "", 0, http.StatusForbidden, diego.grant("mine"))
	version := marta.save(team, "", 0, http.StatusOK, marta.grant("for marta"), eve.grant("for eve"))
	marta.save(team, "", 0, http.StatusPreconditionFailed, marta.grant("again"))

	if got := diego.teams()[0]; len(got.Sealed) != 0 || len(got.Waiting) != 1 || got.Waiting[0].ID != diego.id {
		t.Fatalf("got %+v, want diego waiting for the key", got)
	}

	eveGrant := []teamGrant{{Person: diego.id, Public: newPublicKey(t), Sealed: []byte("swapped")}}
	marta.ask(http.MethodPost, pathTeams+"/"+team+"/grants", map[string]any{"epoch": 1, "grants": eveGrant}, http.StatusNoContent)

	if got := diego.teams()[0]; len(got.Sealed) != 0 {
		t.Fatal("took a key sealed for another public key")
	}

	marta.ask(http.MethodPost, pathTeams+"/"+team+"/grants", map[string]any{"epoch": 1, "grants": []teamGrant{diego.grant("for diego")}}, http.StatusNoContent)

	if got := diego.teams()[0]; string(got.Sealed) != "for diego" || got.Access != accessUse || len(got.Waiting) != 0 {
		t.Fatalf("got %+v, want the key for diego", got)
	}

	if got := diego.ask(http.MethodGet, pathTeams+"/"+team+"/vault", nil, http.StatusOK); string(got) != "sealed" {
		t.Fatalf("got %q", got)
	}

	diego.save(team, version, 1, http.StatusForbidden)
	boss.call(http.MethodDelete, path+diego.id, nil, http.StatusNoContent)
	diego.ask(http.MethodGet, pathTeams+"/"+team+"/vault", nil, http.StatusForbidden)

	if got := marta.teams()[0]; !got.Stale {
		t.Fatal("want a new key after someone leaves")
	}

	version = marta.save(team, version, 1, http.StatusOK, marta.grant("new"), diego.grant("sneaky"))

	if got := marta.teams()[0]; got.Stale || got.Epoch != 2 || got.Version != version || string(got.Sealed) != "new" {
		t.Fatalf("got %+v, want the new key in place", got)
	}

	boss.call(http.MethodPut, path+diego.id, map[string]any{"access": accessUse}, http.StatusNoContent)

	if got := diego.teams()[0]; len(got.Sealed) != 0 {
		t.Fatal("coming back gave the key without a teammate")
	}

	marta.public = newPublicKey(t)
	marta.ask(http.MethodPut, pathKey, map[string]any{"public": marta.public}, http.StatusNoContent)

	if got := marta.teams()[0]; len(got.Sealed) != 0 {
		t.Fatal("want the old key dropped with a new public key")
	}

	diego.ask(http.MethodPost, pathTeams+"/"+team+"/grants", map[string]any{"epoch": 2, "grants": []teamGrant{marta.grant("garbage")}}, http.StatusForbidden)
	listed := boss.call(http.MethodGet, "/api/teams", nil, http.StatusOK)["teams"].([]any)[0].(map[string]any)

	if listed["servers"] != 2.0 || listed["keys"] != 1.0 || len(listed["people"].([]any)) != 2 {
		t.Fatalf("got %v", listed)
	}
}

func TestOnlyTeamManagersTouchTeams(t *testing.T) {
	panel := newPanel(t, Config{})
	boss, _ := panel.boss()
	helper, lead := panel.join(boss, "Marta", permitPeople), panel.join(boss, "Nora", permitTeams)
	panel.join(boss, "Diego")
	team := lead.call(http.MethodPost, "/api/teams", map[string]any{"name": "Infra"}, http.StatusCreated)["id"].(string)
	diego := boss.id("Diego")
	path := "/api/teams/" + team + "/people/"
	lead.call(http.MethodPut, path+diego, map[string]any{"access": "admin"}, http.StatusUnprocessableEntity)
	lead.call(http.MethodPut, path+diego, map[string]any{"access": accessUse}, http.StatusNoContent)
	helper.call(http.MethodGet, "/api/teams", nil, http.StatusForbidden)
	helper.call(http.MethodPut, path+boss.id("Marta"), map[string]any{"access": accessEdit}, http.StatusForbidden)
	helper.call(http.MethodPost, "/api/people/"+diego+"/reset", nil, http.StatusForbidden)
	lead.call(http.MethodPost, "/api/teams", map[string]any{"name": "Dev", "provider": "nobody", "group": "dev"}, http.StatusUnprocessableEntity)
	app := panel.app(ClientID, diego)
	app.save(team, "", 0, http.StatusForbidden, app.grant("mine"))
	helper.call(http.MethodDelete, "/api/people/"+diego, nil, http.StatusNoContent)

	if got := lead.call(http.MethodGet, "/api/teams", nil, http.StatusOK)["teams"].([]any)[0].(map[string]any)["people"].([]any); len(got) != 0 {
		t.Fatalf("got %v, want the removed person out of the team", got)
	}

	lead.call(http.MethodDelete, "/api/teams/"+team, nil, http.StatusNoContent)
	lead.call(http.MethodDelete, "/api/teams/"+team, nil, http.StatusNotFound)
}

func TestTeamsFollowTheGroupsOfTheProvider(t *testing.T) {
	bench, fake := companyBench(t)
	server := bench.server
	people := func() []string {
		t.Helper()
		rows, err := server.queries.ListTeamPeople(t.Context())

		if err != nil {
			t.Fatal(err)
		}

		names := []string{}

		for _, row := range rows {
			names = append(names, row.Team)
		}

		return names
	}

	create := func(name, group string) {
		t.Helper()
		body, _ := json.Marshal(map[string]string{"name": name, "provider": "company", "group": group})
		request, err := http.NewRequestWithContext(t.Context(), http.MethodPost, "/api/teams", bytes.NewReader(body))

		if err != nil {
			t.Fatal(err)
		}

		server.createTeam(discard{}, request, visitor{Name: "Laura", Admin: true})
	}

	create("Infra", "/infra")
	fake.claims["groups"] = []string{"/infra", "developers"}
	tokens := bench.tokens(bench.memberExchange(companyClient, bench.enter(fake).Get("code")))

	if got := people(); len(got) != 1 {
		t.Fatalf("got %v, want ana in infra", got)
	}

	create("Development", "developers")

	if got := people(); len(got) != 2 {
		t.Fatalf("got %v, want the new team filled with who is already here", got)
	}

	fake.claims["groups"] = []string{"developers"}
	bench.now = bench.now.Add(defaultTokenLifetime)
	tokens = bench.tokens(bench.memberRenew(companyClient, tokens.RefreshToken))

	if got := people(); len(got) != 1 {
		t.Fatalf("got %v, want ana out of infra without signing in again", got)
	}

	delete(fake.claims, "groups")
	fake.profile = map[string]any{"sub": "someone-else"}
	bench.now = bench.now.Add(defaultTokenLifetime)
	tokens = bench.tokens(bench.memberRenew(companyClient, tokens.RefreshToken))

	if got := people(); len(got) != 1 {
		t.Fatalf("got %v, want the team kept while the groups are unknown", got)
	}

	fake.profile = map[string]any{"sub": "ana-id"}
	bench.now = bench.now.Add(defaultTokenLifetime + time.Second)
	bench.tokens(bench.memberRenew(companyClient, tokens.RefreshToken))

	if got := people(); len(got) != 0 {
		t.Fatalf("got %v, want nobody without groups", got)
	}
}

type discard struct{}

func (discard) Header() http.Header            { return http.Header{} }
func (discard) Write(data []byte) (int, error) { return len(data), nil }
func (discard) WriteHeader(int)                {}

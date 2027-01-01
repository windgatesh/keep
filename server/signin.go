package server

import (
	"bytes"
	"crypto/rand"
	"database/sql"
	_ "embed"
	"encoding/base64"
	"errors"
	"html/template"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/windgatesh/server/server/db/gen"
)

const (
	ClientID    = "windgate"
	AppRedirect = "com.windgatesh.windgate:/signin"

	ownName      = "Windgate account"
	responseCode = "code"
	methodS256   = "S256"
	codeLifetime = time.Minute
	maxCodes     = 10000
	maxForm      = 16 << 10

	fieldStep = "step"
	stepScan  = "scan"
	tooLong   = "That took too long. Sign in again"
)

//go:embed login.html
var loginSource string

var loginPage = template.Must(template.New("login").Parse(loginSource))

type grant struct {
	client    string
	person    string
	upstream  string
	redirect  string
	challenge string
	nonce     string
	expires   time.Time
}

type loginView struct {
	Username string
	Ticket   string
	Picture  template.URL
	Secret   string
	Enrolls  bool
	Problem  string
	Nonce    string
	Place    string
	Letter   string
	Logo     string
}

func grantFrom(query url.Values) grant {
	return grant{client: query.Get("client_id"), redirect: query.Get("redirect_uri"), challenge: query.Get("code_challenge"), nonce: query.Get("nonce")}
}

func (server *Server) authorize(writer http.ResponseWriter, request *http.Request) {
	if !server.checkAuthorize(writer, request) {
		return
	}

	if upstream := server.current().upstreams[request.URL.Query().Get("client_id")]; upstream != nil {
		server.sendUpstream(writer, request, upstream)
		return
	}

	server.renderLogin(writer, request, http.StatusOK, loginView{})
}

func (server *Server) login(writer http.ResponseWriter, request *http.Request) {
	if !server.checkAuthorize(writer, request) {
		return
	}

	query := request.URL.Query()

	if query.Get("client_id") != ClientID {
		http.Error(writer, invalidLink, http.StatusBadRequest)
		return
	}

	request.Body = http.MaxBytesReader(writer, request.Body, maxForm)
	username := request.PostFormValue("username")

	if request.PostFormValue(fieldStep) != "" {
		server.loginStep(writer, request)
		return
	}

	if request.PostFormValue("ticket") != "" {
		server.loginCode(writer, request)
		return
	}

	account, err := server.accounts.verify(request.Context(), username, request.PostFormValue("password"))

	if errors.Is(err, errWrongPassword) {
		server.renderLogin(writer, request, http.StatusUnauthorized, loginView{Username: username, Problem: "Wrong username or password"})
		return
	}

	if errors.Is(err, errTooMany) {
		server.renderLogin(writer, request, http.StatusTooManyRequests, loginView{Username: username, Problem: "Too many attempts. Wait half a minute"})
		return
	}

	if err != nil {
		server.fail(writer, "signin: verify", err)
		return
	}

	waiting, needed := server.secondStep(account)

	if needed {
		server.renderLogin(writer, request, http.StatusOK, waiting.view())
		return
	}

	server.finishLogin(writer, request, account)
}

func (server *Server) loginStep(writer http.ResponseWriter, request *http.Request) {
	waiting, found := server.openTicket(request.PostFormValue("ticket"))

	if !found {
		server.renderLogin(writer, request, http.StatusUnauthorized, loginView{Problem: tooLong})
		return
	}

	if request.PostFormValue(fieldStep) == stepScan {
		server.renderLogin(writer, request, http.StatusOK, waiting.view())
		return
	}

	server.renderLogin(writer, request, http.StatusOK, waiting.codeView(""))
}

func (server *Server) loginCode(writer http.ResponseWriter, request *http.Request) {
	account, waiting, err := server.checkCode(request.Context(), request.PostFormValue("ticket"), request.PostFormValue("code"))

	if errors.Is(err, errWrongCode) {
		server.renderLogin(writer, request, http.StatusUnauthorized, waiting.codeView("That code isn't right"))
		return
	}

	if errors.Is(err, errNoTicket) {
		server.renderLogin(writer, request, http.StatusUnauthorized, loginView{Problem: tooLong})
		return
	}

	if errors.Is(err, errTooMany) {
		server.renderLogin(writer, request, http.StatusTooManyRequests, waiting.codeView("Too many attempts. Wait half a minute"))
		return
	}

	if err != nil {
		server.fail(writer, "signin: code", err)
		return
	}

	server.finishLogin(writer, request, account)
}

func (server *Server) finishLogin(writer http.ResponseWriter, request *http.Request, account gen.Account) {
	query := request.URL.Query()
	issued := grantFrom(query)
	issued.person = account.ID
	server.returnToApp(writer, request, pending{grant: issued, state: query.Get("state")}, url.Values{"code": {server.issueCode(issued)}})
}

func (server *Server) checkAuthorize(writer http.ResponseWriter, request *http.Request) bool {
	query := request.URL.Query()
	challenge, err := base64.RawURLEncoding.DecodeString(query.Get("code_challenge"))

	valid := err == nil && len(challenge) == 32 &&
		query.Get("code_challenge_method") == methodS256 &&
		server.knows(query.Get("client_id")) &&
		query.Get("response_type") == responseCode &&
		allowedRedirect(query.Get("redirect_uri"))

	if !valid {
		http.Error(writer, invalidLink, http.StatusBadRequest)
	}

	return valid
}

func allowedRedirect(raw string) bool {
	if raw == AppRedirect {
		return true
	}

	target, err := url.Parse(raw)
	return err == nil && target.Scheme == schemeHTTP && target.Hostname() == "127.0.0.1" && target.Path == "/" && target.RawQuery == "" && target.Fragment == "" && target.User == nil
}

func (server *Server) issueCode(issued grant) string {
	server.mu.Lock()
	defer server.mu.Unlock()

	now := server.now()

	for code, pending := range server.codes {
		if now.After(pending.expires) {
			delete(server.codes, code)
		}
	}

	if len(server.codes) >= maxCodes {
		clear(server.codes)
	}

	code := rand.Text()
	issued.expires = now.Add(codeLifetime)
	server.codes[code] = issued
	return code
}

func (server *Server) takeCode(code string) (grant, bool) {
	server.mu.Lock()
	defer server.mu.Unlock()

	issued, found := server.codes[code]
	delete(server.codes, code)
	return issued, found && !server.now().After(issued.expires)
}

func (server *Server) renderLogin(writer http.ResponseWriter, request *http.Request, status int, view loginView) {
	logo, err := server.queries.LogoHash(request.Context())

	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		server.fail(writer, "signin: logo", err)
		return
	}

	place := server.current().config.Organization
	first, _ := utf8.DecodeRuneInString(place)
	view.Nonce, view.Place, view.Logo = rand.Text(), firstOf(place, "Windgate"), logo

	if place != "" {
		view.Letter = strings.ToUpper(string(first))
	}

	var page bytes.Buffer

	if err := loginPage.Execute(&page, view); err != nil {
		server.fail(writer, "signin: page", err)
		return
	}

	header := writer.Header()
	header.Set(headerContentType, typeHTML)
	header.Set(headerCache, noStore)
	header.Set("Referrer-Policy", "no-referrer")
	header.Set("X-Content-Type-Options", "nosniff")
	header.Set("Content-Security-Policy", "default-src 'none'; script-src 'nonce-"+view.Nonce+"'; style-src 'nonce-"+view.Nonce+"'; img-src 'self' data:; base-uri 'none'; frame-ancestors 'none'")
	writer.WriteHeader(status)
	writer.Write(page.Bytes())
}

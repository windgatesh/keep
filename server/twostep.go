package server

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/subtle"
	"database/sql"
	"encoding/base32"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"html/template"
	"maps"
	"net/url"
	"strings"
	"time"

	"rsc.io/qr"

	"github.com/windgatesh/server/server/db/gen"
)

const (
	totpPeriod     = 30
	totpDigits     = 1_000_000
	totpSecretSize = 20
	ticketLifetime = 10 * time.Minute
	codeAttempts   = "code:"
)

var (
	errWrongCode = errors.New("that code isn't right")
	errNoTicket  = errors.New("sign in again")

	totpText = base32.StdEncoding.WithPadding(base32.NoPadding)
)

type ticket struct {
	id      string
	account string
	label   string
	secret  []byte
	enrolls bool
	expires time.Time
}

func (server *Server) secondStep(account gen.Account) (ticket, bool) {
	if !server.current().config.TwoStep {
		return ticket{}, false
	}

	opened := ticket{
		id:      rand.Text(),
		account: account.ID,
		label:   firstOf(server.current().config.Organization, "Windgate") + ":" + account.Username,
		secret:  account.Totp,
		enrolls: len(account.Totp) == 0,
		expires: server.now().Add(ticketLifetime),
	}

	if opened.enrolls {
		opened.secret = randomBytes(totpSecretSize)
	}

	server.mu.Lock()
	defer server.mu.Unlock()

	maps.DeleteFunc(server.tickets, func(_ string, old ticket) bool { return server.now().After(old.expires) })

	if len(server.tickets) >= maxCodes {
		clear(server.tickets)
	}

	server.tickets[opened.id] = opened
	return opened, true
}

func (server *Server) openTicket(id string) (ticket, bool) {
	server.mu.Lock()
	defer server.mu.Unlock()

	opened, found := server.tickets[id]
	return opened, found && !server.now().After(opened.expires)
}

func (server *Server) checkCode(ctx context.Context, id, code string) (gen.Account, ticket, error) {
	opened, found := server.openTicket(id)

	if !found {
		return gen.Account{}, ticket{}, errNoTicket
	}

	attempt := codeAttempts + opened.account

	if !server.accounts.allowed(attempt) {
		return gen.Account{}, opened, errTooMany
	}

	step, matches := matchingStep(opened.secret, strings.ReplaceAll(strings.TrimSpace(code), " ", ""), server.now())

	if !matches {
		server.accounts.recordFailure(attempt)
		return gen.Account{}, opened, errWrongCode
	}

	saved, err := server.queries.SaveCode(ctx, gen.SaveCodeParams{ID: opened.account, Totp: opened.secret, Step: step})

	if err != nil {
		return gen.Account{}, opened, fmt.Errorf("code: save: %w", err)
	}

	if saved == 0 {
		server.accounts.recordFailure(attempt)
		return gen.Account{}, opened, errWrongCode
	}

	server.mu.Lock()
	delete(server.tickets, id)
	server.mu.Unlock()
	server.accounts.forget(attempt)
	account, err := server.queries.AccountByID(ctx, opened.account)

	if errors.Is(err, sql.ErrNoRows) {
		return gen.Account{}, ticket{}, errNoTicket
	}

	return account, opened, err
}

func (opened ticket) text() string {
	if !opened.enrolls {
		return ""
	}

	return totpText.EncodeToString(opened.secret)
}

func (opened ticket) picture() string {
	if !opened.enrolls {
		return ""
	}

	issuer, _, _ := strings.Cut(opened.label, ":")
	link := url.URL{Scheme: "otpauth", Host: "totp", Path: "/" + opened.label, RawQuery: "secret=" + opened.text() + "&issuer=" + url.PathEscape(issuer)}
	code, err := qr.Encode(link.String(), qr.M)

	if err != nil {
		return ""
	}

	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(code.PNG())
}

func (opened ticket) view() loginView {
	return loginView{Ticket: opened.id, Picture: template.URL(opened.picture()), Secret: opened.text()}
}

func (opened ticket) codeView(problem string) loginView {
	return loginView{Ticket: opened.id, Enrolls: opened.enrolls, Problem: problem}
}

func matchingStep(secret []byte, code string, now time.Time) (int64, bool) {
	current := now.Unix() / totpPeriod

	for _, step := range []int64{current, current - 1, current + 1} {
		if subtle.ConstantTimeCompare([]byte(codeAt(secret, step)), []byte(code)) == 1 {
			return step, true
		}
	}

	return 0, false
}

func codeAt(secret []byte, step int64) string {
	hash := hmac.New(sha1.New, secret)
	binary.Write(hash, binary.BigEndian, step)
	sum := hash.Sum(nil)
	offset := sum[len(sum)-1] & 0x0f
	return fmt.Sprintf("%06d", binary.BigEndian.Uint32(sum[offset:])&0x7fffffff%totpDigits)
}

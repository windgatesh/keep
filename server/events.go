package server

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"time"
	"unicode"

	"github.com/windgatesh/server/server/db/gen"
)

const (
	actionSignedIn     = "signed-in"
	actionRefused      = "refused"
	actionInvited      = "invited"
	actionJoined       = "joined"
	actionRemoved      = "removed"
	actionRole         = "role-"
	actionPermissions  = "permissions"
	actionReset        = "reset"
	actionSignedOut    = "signed-out"
	actionConnected    = "connected"
	actionDisconnected = "disconnected"
	actionTwoStep      = "two-step-"
	actionTeamCreated  = "team-created"
	actionTeamDeleted  = "team-deleted"
	actionTeamAdded    = "team-added"
	actionTeamLeft     = "team-left"
	actionTeamAccess   = "team-access"

	eventLifetime = 90 * 24 * time.Hour
	maxEvents     = 200
	maxLabel      = 64
)

func (server *Server) note(ctx context.Context, actor, action, subject string) {
	if server.current().config.Mode != Business {
		return
	}

	now := server.now()
	err := server.queries.CreateEvent(ctx, gen.CreateEventParams{At: now.Unix(), Actor: actor, Action: action, Subject: subject})

	if err != nil {
		server.log.Error("events: save", slog.Any("error", err))
		return
	}

	if err := server.queries.DeleteOldEvents(ctx, now.Add(-eventLifetime).Unix()); err != nil {
		server.log.Error("events: sweep", slog.Any("error", err))
	}
}

func (server *Server) noteSignIn(ctx context.Context, client, person, device string) {
	who, err := server.profile(ctx, client, person)

	if err != nil {
		return
	}

	server.note(ctx, who.Name, actionSignedIn, device)
}

func (server *Server) listEvents(writer http.ResponseWriter, request *http.Request, _ visitor) {
	type event struct {
		ID      int64  `json:"id"`
		At      int64  `json:"at"`
		Actor   string `json:"actor"`
		Action  string `json:"action"`
		Subject string `json:"subject"`
	}

	rows, err := server.queries.ListEvents(request.Context(), maxEvents)

	if err != nil {
		server.fail(writer, "events: list", err)
		return
	}

	events := make([]event, len(rows))

	for index, row := range rows {
		events[index] = event(row)
	}

	respondJSON(writer, http.StatusOK, map[string]any{"events": events})
}

func label(raw string) string {
	clean := strings.TrimSpace(strings.Map(func(char rune) rune {
		if !unicode.IsPrint(char) {
			return -1
		}

		return char
	}, raw))

	letters := []rune(clean)
	return string(letters[:min(len(letters), maxLabel)])
}

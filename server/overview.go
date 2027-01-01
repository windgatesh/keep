package server

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/windgatesh/server/server/db/gen"
)

const syncLifetime = 31 * 24 * time.Hour

func (server *Server) countSync(ctx context.Context) {
	now := server.now()
	err := server.queries.CountSync(ctx, gen.CountSyncParams{Hour: now.Truncate(time.Hour).Unix(), Last: now.Unix()})

	if err != nil {
		server.log.Error("syncs: count", slog.Any("error", err))
		return
	}

	if err := server.queries.DeleteOldSyncs(ctx, now.Add(-syncLifetime).Unix()); err != nil {
		server.log.Error("syncs: sweep", slog.Any("error", err))
	}
}

func (server *Server) overview(writer http.ResponseWriter, request *http.Request, _ visitor) {
	type syncHour struct {
		Hour  int64 `json:"hour"`
		Count int64 `json:"count"`
	}

	type signInHour struct {
		Hour    int64 `json:"hour"`
		Entered int64 `json:"entered"`
		Refused int64 `json:"refused"`
	}

	ctx, since := request.Context(), server.now().Add(-syncLifetime).Unix()
	rows, err := server.queries.ListSyncs(ctx, since)

	if err != nil {
		server.fail(writer, "overview: syncs", err)
		return
	}

	entries, err := server.queries.ListSignIns(ctx, since)

	if err != nil {
		server.fail(writer, "overview: sign-ins", err)
		return
	}

	syncs, signIns, last := make([]syncHour, len(rows)), make([]signInHour, len(entries)), int64(0)

	for index, row := range rows {
		syncs[index], last = syncHour{Hour: row.Hour, Count: row.Count}, row.Last
	}

	for index, entry := range entries {
		signIns[index] = signInHour(entry)
	}

	respondJSON(writer, http.StatusOK, map[string]any{"syncs": syncs, "signIns": signIns, "lastSync": last})
}

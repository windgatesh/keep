package server

import (
	"bytes"
	"database/sql"
	"encoding/hex"
	"errors"
	"image/png"
	"io"
	"net/http"

	"github.com/windgatesh/server/server/db/gen"
)

const (
	maxLogo     = 512 << 10
	maxLogoSide = 512
	logoHashLen = 8
)

func (server *Server) showLogo(writer http.ResponseWriter, request *http.Request) {
	data, err := server.queries.Logo(request.Context())

	if errors.Is(err, sql.ErrNoRows) {
		writer.WriteHeader(http.StatusNotFound)
		return
	}

	if err != nil {
		server.fail(writer, "logo: read", err)
		return
	}

	header := writer.Header()
	header.Set("Content-Type", "image/png")
	header.Set("X-Content-Type-Options", "nosniff")
	header.Set(headerCache, "private, max-age=86400")
	writer.Write(data)
}

func (server *Server) changeLogo(writer http.ResponseWriter, request *http.Request, _ visitor) {
	data, err := io.ReadAll(http.MaxBytesReader(writer, request.Body, maxLogo))

	if err != nil {
		respondError(writer, http.StatusRequestEntityTooLarge, "use a smaller picture")
		return
	}

	size, err := png.DecodeConfig(bytes.NewReader(data))

	if err != nil || size.Width > maxLogoSide || size.Height > maxLogoSide {
		respondError(writer, http.StatusUnprocessableEntity, "that picture doesn't work, try another one")
		return
	}

	hash := hex.EncodeToString(digest(string(data))[:logoHashLen])

	if err := server.queries.SaveLogo(request.Context(), gen.SaveLogoParams{Hash: hash, Data: data}); err != nil {
		server.fail(writer, "logo: save", err)
		return
	}

	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) removeLogo(writer http.ResponseWriter, request *http.Request, _ visitor) {
	if err := server.queries.DeleteLogo(request.Context()); err != nil {
		server.fail(writer, "logo: remove", err)
		return
	}

	writer.WriteHeader(http.StatusNoContent)
}

FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY server ./server
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /out/windgate-server ./cmd/windgate-server && mkdir /out/data

FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /out/windgate-server /windgate-server
COPY --from=build --chown=nonroot:nonroot /out/data /data
ENV WINDGATE_DATA=/data
VOLUME /data
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --start-period=5s CMD ["/windgate-server", "health"]
ENTRYPOINT ["/windgate-server"]

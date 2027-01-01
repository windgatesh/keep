FROM node:24-alpine AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci --no-fund --no-audit
COPY web ./
RUN npm run build

FROM golang:1.27-alpine AS build
WORKDIR /src
ARG VERSION=dev
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY server ./server
COPY web/web.go ./web/
COPY --from=web /src/web/dist ./web/dist
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=$VERSION" -o /out/windgate-server ./cmd/windgate-server && mkdir /out/data

FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /out/windgate-server /windgate-server
COPY --from=build --chown=nonroot:nonroot /out/data /data
ENV WINDGATE_DATA=/data
VOLUME /data
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --start-period=5s CMD ["/windgate-server", "health"]
ENTRYPOINT ["/windgate-server"]

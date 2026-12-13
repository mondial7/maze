# One image: the Go server with both app builds inside it.

# The engine to WebAssembly, and the server binary.
FROM golang:1.26.3-alpine AS go
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN sh scripts/build-wasm.sh \
 && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /maze ./cmd/server

# Play and Studio, static, with the engine from the stage above.
FROM node:22-alpine AS web
WORKDIR /src
COPY package.json package-lock.json ./
COPY packages/shared/package.json packages/shared/
COPY apps/play/package.json apps/play/
COPY apps/studio/package.json apps/studio/
RUN npm ci --no-audit --no-fund
COPY . .
COPY --from=go /src/packages/shared/engine packages/shared/engine
COPY --from=go /src/apps/play/static/engine apps/play/static/engine
COPY --from=go /src/apps/studio/static/engine apps/studio/static/engine
RUN npm run build -w play && npm run build -w studio

FROM alpine:3.22
RUN adduser -D -u 10001 app && mkdir /data && chown app /data
COPY --from=go /maze /usr/local/bin/maze
COPY --from=web /src/apps/play/build /srv/play
COPY --from=web /src/apps/studio/build /srv/studio
USER app
ENV MAZE_ADDR=:8080 MAZE_DB=/data/maze.db MAZE_PLAY_DIR=/srv/play MAZE_STUDIO_DIR=/srv/studio
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=3s CMD wget -qO- http://127.0.0.1:8080/api/health || exit 1
ENTRYPOINT ["/usr/local/bin/maze"]

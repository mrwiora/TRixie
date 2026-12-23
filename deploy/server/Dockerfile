# Build from the repository root: docker build -f deploy/server/Dockerfile .
FROM node:24 AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
COPY web/vendor ./vendor
RUN npm ci
COPY web ./
RUN mkdir -p ../server/internal/web/dist && npm run build

FROM golang:1.26 AS server
WORKDIR /src/server
COPY server/go.mod server/go.sum ./
RUN go mod download
COPY server ./
COPY --from=web /src/server/internal/web/dist ./internal/web/dist
ARG VERSION=docker
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o /trixie ./cmd/trixie && mkdir /data

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=server /trixie /trixie
COPY --from=server --chown=nonroot:nonroot /data /data
ENV TRIXIE_DB=/data/trixie.db TRIXIE_LISTEN=0.0.0.0:8080
VOLUME /data
EXPOSE 8080
ENTRYPOINT ["/trixie"]
CMD ["serve"]

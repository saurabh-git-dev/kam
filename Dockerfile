# The Go code that is not in git, and the API description that the web app's client is generated from. The build
# stage goes on from here, so go generate runs once.
FROM golang:1.27-bookworm AS go
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
COPY deploy/slack ./deploy/slack
# The combined migrations and the queries' Go code are not in git: sqlc writes them here (its parser needs cgo).
RUN go generate ./...
# The web app is not built yet; kam embeds what dist has, which may not be empty.
RUN mkdir -p internal/platform/web/dist && touch internal/platform/web/dist/.gitkeep && go run ./cmd/kam openapi > /openapi.json

FROM node:22-bookworm-slim AS web
# openapi-generator, which writes the API client, runs on Java.
RUN apt-get update && apt-get install -y --no-install-recommends default-jre-headless curl ca-certificates && rm -rf /var/lib/apt/lists/*
WORKDIR /src/ui
RUN npm install --global pnpm@11.2.2
COPY ui/package.json ui/pnpm-lock.yaml ui/pnpm-workspace.yaml ./
COPY ui/packages/components/package.json ./packages/components/
COPY ui/packages/api/package.json ui/packages/api/openapitools.json ./packages/api/
RUN pnpm install --frozen-lockfile
# The generator's jar, which its wrapper looks for in the storageDir of openapitools.json. The wrapper fetches it once
# and does not try again, and Maven Central often refuses a build runner (429), so Google's copy of it is asked first,
# as in CI.
RUN version="$(node -p "require('./packages/api/openapitools.json')['generator-cli'].version")" \
    && jar="/root/.cache/openapi-generator/$version.jar" \
    && path="org/openapitools/openapi-generator-cli/$version/openapi-generator-cli-$version.jar" \
    && mkdir -p "$(dirname "$jar")" \
    && for base in https://maven-central.storage-download.googleapis.com/maven2 https://repo1.maven.org/maven2; do \
        curl -fsSL --retry 5 --retry-delay 10 --retry-all-errors -o "$jar" "$base/$path" && break; \
    done \
    && [ -s "$jar" ]
COPY ui/ ./
COPY --from=go /openapi.json /src/docs/openapi.json
RUN node packages/api/scripts/generate.mjs --without-go
RUN pnpm run build && node licenses.mjs ../internal/platform/web/dist/licenses.txt

FROM go AS build
COPY --from=web /src/internal/platform/web/dist ./internal/platform/web/dist
# kam shows these at /licenses.txt, together with those of the web app.
RUN go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}} {{.Dir}}{{end}}{{end}}' ./cmd/kam | sort -u | while read -r name version dir; do \
  printf '\n%s\n\n%s %s\n\n' "$(printf '=%.0s' $(seq 80))" "$name" "$version"; \
  find "$dir" -maxdepth 1 -type f \( -iname 'licen[cs]e*' -o -iname 'notice*' -o -iname 'copying*' \) -exec cat {} +; \
 done >> internal/platform/web/dist/licenses.txt
# The version that backups name. release.yml gives it. Without the symbol table and debug data the server is about a
# fifth smaller; a panic still names its functions and lines.
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X kam/internal/platform/product.Version=${VERSION:-dev}" -o /kam ./cmd/kam

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates && rm -rf /var/lib/apt/lists/*
COPY --from=build /kam /usr/local/bin/kam
USER 65532:65532
ENV KAM_LISTEN=0.0.0.0:8080 GIN_MODE=release
EXPOSE 8080
ENTRYPOINT ["kam"]
CMD ["serve"]

ARG GO_IMAGE=mirror.gcr.io/library/golang:1.27.5-alpine
ARG ALPINE_IMAGE=mirror.gcr.io/library/alpine:3.22

FROM ${GO_IMAGE} AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG VERSION=dev
ARG COMMIT=none
RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags "-s -w -X main.version=${VERSION} -X main.commit=${COMMIT}" \
    -o /out/api ./cmd/api

FROM ${ALPINE_IMAGE} AS migrate
ARG MIGRATE_VERSION=v4.20.1
ARG TARGETARCH=amd64
RUN apk add --no-cache ca-certificates wget \
    && wget -qO /tmp/migrate.tar.gz \
       "https://github.com/golang-migrate/migrate/releases/download/${MIGRATE_VERSION}/migrate.linux-${TARGETARCH}.tar.gz" \
    && tar -xzf /tmp/migrate.tar.gz -C /tmp \
    && mv /tmp/migrate /migrate \
    && chmod +x /migrate \
    && rm -f /tmp/migrate.tar.gz

FROM ${ALPINE_IMAGE}
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=build /out/api /app/api
COPY --from=migrate /migrate /app/migrate
COPY migrations /app/migrations

USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/app/api"]

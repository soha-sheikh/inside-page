# syntax=docker/dockerfile:1
FROM golang:1.25-bookworm AS builder
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Regenerate OpenAPI + embedded docs on every platform API image build.
# -g is relative to the first --dir entry; "cmd/api/main.go" would wrongly become cmd/api/cmd/api/main.go.
RUN go run github.com/swaggo/swag/cmd/swag@v1.8.12 init -g main.go -o docs --parseInternal --parseDependency --dir cmd/api,internal/httpapi,internal/authsvc

RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/auth ./cmd/auth
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/notifier ./cmd/notifier
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/paymentd ./cmd/paymentd

FROM gcr.io/distroless/static-debian12:nonroot AS auth
WORKDIR /
COPY --from=builder /out/auth /auth
USER nonroot:nonroot
EXPOSE 8081
ENTRYPOINT ["/auth"]

FROM gcr.io/distroless/static-debian12:nonroot AS api
WORKDIR /
COPY --from=builder /out/api /api
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/api"]

FROM gcr.io/distroless/static-debian12:nonroot AS notifier
WORKDIR /
COPY --from=builder /out/notifier /notifier
USER nonroot:nonroot
ENTRYPOINT ["/notifier"]

FROM gcr.io/distroless/static-debian12:nonroot AS paymentd
WORKDIR /
COPY --from=builder /out/paymentd /paymentd
USER nonroot:nonroot
ENTRYPOINT ["/paymentd"]

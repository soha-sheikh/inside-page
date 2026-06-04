// IPD HTTP API catalog (served from the platform binary for Swagger; auth routes are implemented by the auth service).
// @title IPD API
// @version 1.0
// @description Unified OpenAPI for local experimentation: **platform** routes (tenant, health, swagger assets) and **auth** CRUD (register, login, me, list/get users, update, soft-delete). Use one base URL (e.g. Kong `http://localhost:8000`). Protected auth routes need `Authorization: Bearer <JWT>`. For `GET /v1/tenant` send header `X-Tenant-Slug: demo`. Mutating requests (POST/PATCH/DELETE, not multipart) accept **`X-Request-Id`** or **`X-Correlation-Id`** as the idempotency token (or **`Idempotency-Key`**); Kong copies `X-Request-Id` into `Idempotency-Key` when the latter is absent. Replays return `X-Idempotent-Replayed: true`.
// @tag.name auth
// @tag.description Identity service — users CRUD + JWT
// @tag.name tenant
// @tag.description Platform tenant APIs
// @tag.name system
// @tag.description Liveness and diagnostics
// @contact.name Platform Team
//
// @license.name Proprietary
//
// @host localhost:8000
// @BasePath /
//
// @schemes http https
//
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description JWT from `POST /v1/auth/login` or `POST /v1/auth/register`. Format: `Bearer <token>`
package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"ipd/internal/launch"
)

func main() {
	launch.SetGinRelease()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := launch.Run(ctx); err != nil {
		log.Fatal(err)
	}
}

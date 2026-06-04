.PHONY: test test-all cover build swagger docker-build web-dev hooks-install
test:
	go test ./... -short -count=1

test-all:
	go test ./... -count=1 -timeout=30m

cover:
	bash scripts/check-coverage.sh

swagger:
	go run github.com/swaggo/swag/cmd/swag@v1.8.12 init -g main.go -o docs --parseInternal --parseDependency --dir cmd/api,internal/httpapi,internal/authsvc

build: swagger
	go build -o bin/api ./cmd/api
	go build -o bin/auth ./cmd/auth
	go build -o bin/notifier ./cmd/notifier
	go build -o bin/paymentd ./cmd/paymentd

docker-build:
	docker build -t ipd-api:local --target api .
	docker build -t ipd-auth:local --target auth .

web-dev:
	cd web && npm run dev

hooks-install:
	bash scripts/install-git-hooks.sh

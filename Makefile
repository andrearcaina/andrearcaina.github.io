.PHONY: build build-go install-web outdated-web update-web upgrade-web \
	build-web typecheck-web playwright clean-web run dev dev-mock \
	fmt tidy test vet lint check security-check precommit \
	gitleaks govulncheck gosec trivy-fs trivy-config \
	docker-build docker-test docker-integration-test clean

default: run

IMAGE ?= andrearcaina-site:test

build: build-go build-web

install-web:
	npm --prefix web ci

outdated-web:
	npx --yes npm-check-updates --packageFile web/package.json

update-web:
	npm --prefix web update

upgrade-web:
	npx --yes npm-check-updates --packageFile web/package.json -u
	npm --prefix web install

build-web: clean-web
	npm --prefix web run build

typecheck-web:
	npm --prefix web run typecheck

run-playwright:
	go run github.com/mxschmitt/playwright-go/cmd/playwright@v0.6401.0 install chromium

build-go:
	mkdir -p bin
	go build -o bin/site ./cmd/server

run: build run-playwright
	PORT=localhost:8080 METRICS_PORT=localhost:9090 API_HOST=api.localhost ./bin/site

dev: build
	PORT=localhost:8080 METRICS_PORT=localhost:9090 API_HOST=api.localhost HEVY_MOCK=true ./bin/site

fix:
	go fix ./...

fmt:
	gofmt -w cmd internal

tidy:
	go mod tidy

lint:
	golangci-lint run ./cmd/... ./internal/...

test:
	mkdir -p coverage
	go test ./... -race -coverprofile=coverage/coverage.out -covermode=atomic

vet:
	go vet ./...

view-coverage:
	go tool cover -html=coverage/coverage.out -o=coverage/coverage.html

check: fix fmt vet lint test typecheck-web view-coverage

security-check: gitleaks govulncheck gosec trivy-fs trivy-config

precommit: check security-check docker-integration-test

gitleaks:
	gitleaks git --config .gitleaks.toml --redact --exit-code 1

govulncheck:
	govulncheck ./...

gosec:
	gosec ./...

trivy-fs:
	trivy fs --scanners vuln --severity HIGH,CRITICAL --ignore-unfixed --exit-code 1 .

trivy-config:
	trivy config --severity HIGH,CRITICAL --exit-code 1 .

docker-build:
	docker build -t $(IMAGE) .

docker-test: docker-build
	docker run --rm --init \
		--name andrearcaina-site-test \
		--read-only \
		--tmpfs /tmp:rw,exec,nosuid,size=1g \
		--tmpfs /home/site/.cache:rw,exec,nosuid,size=512m \
		--env-file .env \
		-p 8080:8080 \
		$(IMAGE)

docker-integration-test: docker-build
	set -a; . ./.env; set +a; SITE_IMAGE=$(IMAGE) \
		go test -tags=integration ./internal/integration -run TestDockerHevyScrape -v -timeout=6m

clean-web:
	rm -rf web/out web/.next

clean: clean-web
	rm -rf coverage/*
	rm -rf bin/*

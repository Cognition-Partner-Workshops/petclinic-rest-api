# Java <-> Go side-by-side helpers. Java targets use the existing Maven wrapper; Go targets run in go/.
COMPOSE := docker compose -f docker-compose.side-by-side.yml
DB_URL ?= postgres://petclinic:petclinic@localhost:5432/petclinic?sslmode=disable

.PHONY: help java-build java-test java-image go-build go-test go-vet go-image go-run up up-router down parity-record-java parity-record-go parity-diff measure

help:
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  %-20s %s\n", $$1, $$2}'

java-build: ## Build the Java jar (tests skipped)
	./mvnw -q -DskipTests package

java-test: ## Run the Java unit tests
	./mvnw -q test

java-image: ## Build the Java image with Jib (springcommunity/spring-petclinic-rest)
	./mvnw -q -DskipTests package jib:dockerBuild

go-build: ## Build the Go binary to go/bin/petclinic
	cd go && CGO_ENABLED=0 go build -o bin/petclinic ./cmd/petclinic

go-vet: ## gofmt check + go vet
	cd go && test -z "$$(gofmt -l .)" && go vet ./...

go-test: ## Go tests; DB-backed tests need PETCLINIC_TEST_DATABASE_URL (skipped otherwise)
	cd go && go test ./...

go-image: ## Build the Go image (petclinic-go)
	docker build -t petclinic-go:latest go

go-run: go-build ## Run Go locally against DB_URL
	PETCLINIC_DATABASE_URL='$(DB_URL)' go/bin/petclinic

up: ## Start postgres + Java (9966) + Go (9977)
	$(COMPOSE) up -d --wait

up-router: ## Also start the strangler router on 8080
	$(COMPOSE) --profile router up -d --wait

down: ## Stop everything and drop the database volume
	$(COMPOSE) --profile router down -v

parity-record-java: ## Record the contract suite against Java (needs a fresh DB)
	python3 parity/contract_diff.py record --base http://localhost:9966/petclinic --out /tmp/java.json

parity-record-go: ## Record the contract suite against Go (needs a fresh DB)
	python3 parity/contract_diff.py record --base http://localhost:9977/petclinic --out /tmp/go.json

parity-diff: ## Compare the two recordings
	python3 parity/contract_diff.py diff /tmp/java.json /tmp/go.json --report /tmp/parity.md

measure: ## Measure image size, startup time and memory of both services
	docker/measure.sh

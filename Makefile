.DEFAULT_GOAL := all

.PHONY: all test build up up-detached down logs

all: up

test:
	go test ./... -cover

build: test
	docker compose build

up: build
	docker compose up

up-detached: build
	docker compose up -d

down:
	docker compose down

logs:
	docker compose logs -f

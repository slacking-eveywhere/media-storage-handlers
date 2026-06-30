# media-storage-handler — developer Makefile
#
# The Go module lives in src/; recipes cd into it. Build artifacts land in bin/.

SHELL        := /bin/bash
GO           := go
SRC_DIR      := src
BIN_DIR      := bin
BIN          := $(BIN_DIR)/msh
DATA_DIR     := tests/data_dir
COMPOSE      := docker compose
IMAGE        := media-storage-handler:latest
DATABASE_URL ?= postgres://msh:msh@localhost:5432/msh?sslmode=disable
LOG_FILE     ?= .logs/msh.log

.DEFAULT_GOAL := help

.PHONY: help
help: ## Show this help
	@grep -hE '^[a-zA-Z0-9_-]+:.*?## ' $(MAKEFILE_LIST) \
		| awk 'BEGIN{FS=":.*?## "}{printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2}'

## ---------------------------------------------------------------- build/run
.PHONY: deps
deps: ## Download and tidy Go dependencies
	cd $(SRC_DIR) && $(GO) mod download && $(GO) mod tidy

.PHONY: build
build: ## Build the msh binary into bin/
	mkdir -p $(BIN_DIR)
	cd $(SRC_DIR) && $(GO) build -o ../$(BIN) .

.PHONY: run
run: tui ## Alias for `make tui`

.PHONY: tui
tui: build gen-fixtures db-up ## Launch the TUI (reads the DB; brings it up)
	./$(BIN) tui

.PHONY: serve
serve: build gen-fixtures db-up seed ## Serve the TUI over SSH (connect: ssh -p 23234 localhost)
	./$(BIN) serve

.PHONY: seed
seed: build gen-fixtures db-up ## Register + scan the demo folders into the DB
	DATABASE_URL=$(DATABASE_URL) ./$(BIN) seed --data $(DATA_DIR)

.PHONY: scan
scan: build ## Scan the fixture movies into the DB (override ROOT/TYPE/NAME)
	./$(BIN) scan --type $(or $(TYPE),movie) --name $(or $(NAME),Movies) --root $(or $(ROOT),$(DATA_DIR)/movies)

.PHONY: list
list: build ## List items of a folder (override ROOT/TYPE)
	./$(BIN) list --type $(or $(TYPE),movie) --root $(or $(ROOT),$(DATA_DIR)/movies)

.PHONY: migrate
migrate: build ## Apply the database schema
	DATABASE_URL=$(DATABASE_URL) ./$(BIN) migrate

## ---------------------------------------------------------------- fixtures
.PHONY: gen-fixtures
gen-fixtures: ## Regenerate the realistic fixture media tree
	./gen_folder_structure.sh $(DATA_DIR)

## ---------------------------------------------------------------- quality
.PHONY: fmt
fmt: ## Format Go code
	cd $(SRC_DIR) && gofmt -w .

.PHONY: vet
vet: ## Run go vet
	cd $(SRC_DIR) && $(GO) vet ./...

.PHONY: test
test: ## Run unit tests (DB integration test skips without TEST_DATABASE_URL)
	cd $(SRC_DIR) && $(GO) test ./...

.PHONY: test-integration
test-integration: ## Run all tests including the postgres store test
	cd $(SRC_DIR) && TEST_DATABASE_URL=$(DATABASE_URL) $(GO) test ./... -count=1

.PHONY: test-gui
test-gui: ## Technical GUI smoke test driven from a script
	./tests/gui_smoke.sh

## ---------------------------------------------------------------- logs
.PHONY: logs
logs: ## Tail the application log file in real time
	@mkdir -p $(dir $(LOG_FILE))
	@touch $(LOG_FILE)
	tail -f $(LOG_FILE)

## ---------------------------------------------------------------- docker
DOCKER_DIR := docker

.PHONY: docker
docker: ## Build the application docker image
	docker build -t $(IMAGE) .

.PHONY: docker-dirs
docker-dirs: ## Create the bind-mount directories used by the compose stack
	mkdir -p $(DOCKER_DIR)/postgres/data $(DOCKER_DIR)/pgadmin $(DOCKER_DIR)/app/ssh
	chmod 777 $(DOCKER_DIR)/pgadmin

.PHONY: db-up
db-up: docker-dirs ## Start the postgres + pgadmin dev stack
	$(COMPOSE) up -d --wait postgres pgadmin

.PHONY: db-down
db-down: ## Stop the dev stack (keeps bind-mounted data)
	$(COMPOSE) down

.PHONY: db-purge
db-purge: ## Stop the dev stack and delete its bind-mounted data on disk
	$(COMPOSE) down -v --remove-orphans
	@mkdir -p $(DOCKER_DIR)
	@echo "db-purge: removing root-owned bind data under $(DOCKER_DIR)/ via a throwaway container"
	docker run --rm -v $(CURDIR)/$(DOCKER_DIR):/docker alpine:3.20 \
		sh -ceu 'rm -rf /docker/postgres/data /docker/pgadmin /docker/app/ssh; echo "  container: removed postgres/data, pgadmin, app/ssh"'
	@if [ -e "$(DOCKER_DIR)/postgres/data" ] || [ -e "$(DOCKER_DIR)/pgadmin" ] || [ -e "$(DOCKER_DIR)/app/ssh" ]; then \
		echo "db-purge: ERROR: data still present after purge; nothing was deleted." >&2; \
		echo "  The container deletes paths on the docker DAEMON host. If your daemon is" >&2; \
		echo "  remote (or the bind path does not exist there), $(CURDIR)/$(DOCKER_DIR) is not" >&2; \
		echo "  what got mounted. Remove $(DOCKER_DIR)/ manually on the daemon host." >&2; \
		exit 1; \
	fi
	@$(MAKE) --no-print-directory docker-dirs
	@echo "db-purge: done — bind data removed and clean directories recreated"

.PHONY: stack-up
stack-up: docker-dirs ## Start the full stack including the app over SSH
	$(COMPOSE) --profile app up -d --build

## ---------------------------------------------------------------- cleanup
.PHONY: clean
clean: ## Remove build artifacts
	rm -rf $(BIN_DIR)

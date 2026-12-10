# Rulda: run the whole project from the repo root.
#
#   make install   install frontend dependencies (once, or after package.json changes)
#   make dev       backend + Vue dev server with hot reload -> http://127.0.0.1:5173
#   make start     production-like: built site served by Go  -> http://127.0.0.1:8090
#   make test      content check, backend vet + tests, and a frontend build check
#   make validate  check lesson content in content/ against the lesson format
#   make build     backend binary (backend/bin/rulda-api) + site (frontend/dist)
#   make clean     remove build output

.PHONY: install dev dev-backend dev-frontend start build build-backend build-frontend test validate clean

install:
	cd frontend && npm install

# Runs both servers in parallel; Ctrl+C stops both.
dev: frontend/node_modules
	@echo "Frontend: http://127.0.0.1:5173  (API proxied to the backend on :8090)"
	@$(MAKE) --no-print-directory -j2 dev-backend dev-frontend

dev-backend:
	$(MAKE) -C backend run

dev-frontend:
	cd frontend && npm run dev

# One process, like production: Go serves the API and the built site.
start: build-frontend
	@echo "Site and API: http://127.0.0.1:8090"
	$(MAKE) -C backend run

build: build-backend build-frontend

build-backend:
	$(MAKE) -C backend build

build-frontend: frontend/node_modules validate
	cd frontend && npm run build

test: build-frontend
	$(MAKE) -C backend test

validate:
	node content/validate.mjs

clean:
	$(MAKE) -C backend clean
	rm -rf frontend/dist

frontend/node_modules: frontend/package.json frontend/package-lock.json
	cd frontend && npm install
	@touch $@

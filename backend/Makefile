BIN := bin/rulda-api

.PHONY: build test run clean

# Static, cgo-free binary: copy it to any amd64 Linux server and it runs.
build:
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o $(BIN) ./cmd/rulda-api

test:
	go vet ./...
	go test ./...

# Local development: API and landing page on http://127.0.0.1:8090
run:
	RULDA_ADDR=127.0.0.1:8090 RULDA_DB_PATH=rulda.db RULDA_FRONTEND_DIR=../frontend/dist go run ./cmd/rulda-api

clean:
	rm -rf bin

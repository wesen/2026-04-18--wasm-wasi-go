.PHONY: all build build-web build-server run dev tidy test clean

BIN := bin/textbook-server
WEB_SRC := $(shell find web -type f -not -path 'web/node_modules/*' -not -path 'web/dist/*' 2>/dev/null)

all: build

build: build-web build-server

build-web: web/dist.stamp

web/dist.stamp: $(WEB_SRC)
	@if [ -f web/package.json ]; then \
		pnpm --dir web install --frozen-lockfile || pnpm --dir web install; \
		pnpm --dir web build; \
	else \
		echo "web/package.json not present yet — using placeholder dist/"; \
	fi
	@touch web/dist.stamp

build-server:
	go build -o $(BIN) ./cmd/textbook-server

run: build
	./$(BIN)

dev:
	@echo "Run in two terminals:"
	@echo "  1) pnpm --dir web dev        # Vite dev server on :5173"
	@echo "  2) go run ./cmd/textbook-server  # API on :8080"

tidy:
	go mod tidy

test:
	go test ./...

clean:
	rm -rf bin web/dist.stamp

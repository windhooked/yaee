PORT ?= 8080
DIST := dist

.PHONY: run test wasm serve clean

run: ## start the desktop version
	go run ./cmd/yaee

test:
	go vet ./...
	go test ./... -cover

wasm: ## build the browser version into dist/
	mkdir -p $(DIST)
	GOOS=js GOARCH=wasm go build -trimpath -ldflags "-s -w" -o $(DIST)/yaee.wasm ./cmd/yaee
	cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" web/index.html $(DIST)/

serve: wasm ## build and serve on http://localhost:8080
	python3 -m http.server $(PORT) --bind 127.0.0.1 --directory $(DIST)

clean:
	rm -rf $(DIST)

.PHONY: run test lint image image-test
run:
	go run ./cmd/template-mcp-server
test:
	go test -race ./...
lint:
	@test -z "$$(gofmt -l .)" || { gofmt -l .; echo "run gofmt -w ."; exit 1; }
	go vet ./...
image-test:
	docker build --target test .
image:
	docker build -t template-mcp-service:local .

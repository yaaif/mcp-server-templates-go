# The builder and runtime use the same Debian release: the Kafka client links glibc.
FROM golang:1.26-bookworm AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=1 go build -trimpath -ldflags="-s -w" -o /out/template-mcp-server ./cmd/template-mcp-server

# Used by CI and the YAA\F build worker (yaaif-mcp-build.json). A normal image build skips it.
FROM builder AS test
RUN go vet ./... && go test -race ./...

FROM gcr.io/distroless/base-debian12:nonroot
COPY --from=builder /out/template-mcp-server /usr/local/bin/template-mcp-server
EXPOSE 8095
ENTRYPOINT ["/usr/local/bin/template-mcp-server"]

FROM golang:1.26 AS builder

WORKDIR /app

COPY go.mod go.sum ./
COPY mcpoauth ./mcpoauth
RUN go mod download

COPY . .
RUN CGO_ENABLED=1 go build -o /out/template-mcp-server ./cmd/template-mcp-server

FROM gcr.io/distroless/base-debian12
COPY --from=builder /out/template-mcp-server /usr/local/bin/template-mcp-server
EXPOSE 8095
ENTRYPOINT ["/usr/local/bin/template-mcp-server"]

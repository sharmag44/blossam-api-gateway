FROM golang:1.23-alpine AS builder

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/gateway ./cmd/gateway

FROM alpine:3.20
RUN adduser -D -u 10001 blossam
USER blossam

WORKDIR /app
COPY --from=builder /out/gateway /app/gateway
COPY examples/gateway.yaml /app/gateway.yaml

EXPOSE 8080 9090
ENTRYPOINT ["/app/gateway"]
CMD ["start", "--config", "/app/gateway.yaml"]

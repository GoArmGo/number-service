# === Builder stage ===
FROM golang:1.24-alpine AS builder
WORKDIR /src
ENV CGO_ENABLED=0
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o /out/app ./cmd/app

# === Runtime stage ===
FROM alpine:3.18
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=builder /out/app /app/app
COPY migrations /app/migrations
ENV APP_PORT=8080
EXPOSE 8080
ENTRYPOINT ["/app/app"]

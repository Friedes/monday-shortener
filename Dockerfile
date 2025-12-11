##########
# Base layer (tools + deps cache)
##########
FROM golang:1.22-alpine AS base
WORKDIR /app
RUN apk add --no-cache ca-certificates git
COPY go.mod go.sum ./
RUN go mod download

##########
# Development layer with Air (hot reload)
##########
FROM base AS dev
RUN go install github.com/air-verse/air@latest
COPY . .
CMD ["air", "-c", ".air.toml"]

##########
# Build stage (production binary)
##########
FROM base AS builder
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/monday .

##########
# Runtime stage (small image)
##########
FROM alpine:3.20
WORKDIR /app
RUN apk add --no-cache ca-certificates && adduser -D -u 10001 appuser
COPY --from=builder /bin/monday /app/monday
USER appuser
EXPOSE 8080
ENTRYPOINT ["/app/monday"]

# --- Stage 1: Builder ---
FROM golang:1.21-alpine AS builder

# Install git to clone the repo
RUN apk add --no-cache git

# Set working directory
WORKDIR /app

COPY . .

# Build the Go binary
RUN GO111MODULE=on GOPROXY=https://goproxy.cn CGO_ENABLED=0 GOOS=linux go build

# --- Stage 2: Runtime image ---
FROM alpine:latest

# Install a shell and CA certificates
RUN apk add --no-cache bash ca-certificates tzdata

# Set the timezone to Asia/Shanghai
ENV TZ=Asia/Shanghai
RUN ln -snf /usr/share/zoneinfo/$TZ /etc/localtime && echo $TZ > /etc/timezone

# Set working directory inside container
WORKDIR /app

# Copy the binary and the config file from the builder
COPY --from=builder /app/bgmp .
COPY --from=builder /app/config.prod.yaml config.yaml

# Expose your web server's port
EXPOSE 36592

# Default entrypoint: run the server
ENTRYPOINT ["./bgmp"]

# Build stage
FROM --platform=$BUILDPLATFORM golang:1.27.5-trixie AS builder

# Set the working directory
WORKDIR /app

# Copy go.mod and go.sum files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy the source code
COPY . .

# Set build arguments for cross-compilation
ARG TARGETPLATFORM
ARG BUILDPLATFORM
ARG TARGETOS
ARG TARGETARCH

# Build the application with proper cross-compilation
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build -a -installsuffix cgo -o mcp-nats ./cmd/mcp-nats

# NATS CLI: build for TARGETOS/TARGETARCH so it matches the app on multi-arch (builder runs on BUILDPLATFORM).
# go install emits $GOPATH/bin/${GOOS}_${GOARCH}/nats when cross-compiling, else $GOPATH/bin/nats.
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go install github.com/nats-io/natscli/nats@latest && \
    if [ -f "/go/bin/${TARGETOS}_${TARGETARCH}/nats" ]; then \
      cp "/go/bin/${TARGETOS}_${TARGETARCH}/nats" /nats-cli; \
    else \
      cp /go/bin/nats /nats-cli; \
    fi

# Final stage
FROM debian:trixie-slim

# Official MCP Registry ownership verification for the published GHCR image.
LABEL io.modelcontextprotocol.server.name="io.github.sinadarbouy/mcp-nats"

# Create a non-root user
RUN useradd -r -u 1000 -m mcp-nats

# Set the working directory
WORKDIR /app

# Copy the binary from the builder stage
COPY --from=builder --chown=1000:1000 /app/mcp-nats /app/
COPY --from=builder --chown=1000:1000 /nats-cli /usr/local/bin/nats

# Use the non-root user
USER mcp-nats

# Expose the port the app runs on
EXPOSE 8000

# Keep flags out of ENTRYPOINT so docker/MCP clients can pass --transport stdio
# without overriding baked-in SSE defaults. Helm replaces CMD with chart args.
ENTRYPOINT ["/app/mcp-nats"]
CMD ["--transport", "sse", "--sse-address", "0.0.0.0:8000"]

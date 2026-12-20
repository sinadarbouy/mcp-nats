# mcp-nats
[![Install MCP Server](https://cursor.com/deeplink/mcp-install-dark.svg)](https://cursor.com/en/install-mcp?name=NATS&config=eyJjb21tYW5kIjoiZG9ja2VyIHJ1biAtaSAtLXJtIC0taW5pdCAtZSBOQVRTX1VSTCAtZSBOQVRTX05PX0FVVEhFTlRJQ0FUSU9OIGdoY3IuaW8vc2luYWRhcmJvdXkvbWNwLW5hdHM6MC4xLjUgLS10cmFuc3BvcnQgc3RkaW8iLCJlbnYiOnsiTkFUU19VUkwiOiJuYXRzOi8vbG9jYWxob3N0OjQyMjIiLCJOQVRTX05PX0FVVEhFTlRJQ0FUSU9OIjoidHJ1ZSJ9fQ%3D%3D)
[<img alt="Install in VS Code" src="https://img.shields.io/badge/Install%20in%20VS%20Code-007ACC?style=for-the-badge&logo=visualstudiocode&logoColor=white&labelColor=007ACC&color=white&logoWidth=24&logoPadding=8">](https://insiders.vscode.dev/redirect?url=vscode%3Amcp%2Finstall%3F%7B%22name%22%3A%22NATS%22%2C%22command%22%3A%22docker%22%2C%22args%22%3A%5B%22run%22%2C%22-i%22%2C%22--rm%22%2C%22--init%22%2C%22-e%22%2C%22NATS_URL%22%2C%22-e%22%2C%22NATS_NO_AUTHENTICATION%22%2C%22ghcr.io%2Fsinadarbouy%2Fmcp-nats%3A0.1.5%22%2C%22--transport%22%2C%22stdio%22%5D%2C%22env%22%3A%7B%22NATS_URL%22%3A%22nats%3A%2F%2Flocalhost%3A4222%22%2C%22NATS_NO_AUTHENTICATION%22%3A%22true%22%7D%7D)


A [Model Context Protocol (MCP)](https://modelcontextprotocol.io/) server for [NATS](https://nats.io/) messaging system integration

[![MCP Review Certified](https://img.shields.io/badge/MCP%20Review-Certified-brightgreen)](https://mcpreview.com/mcp-servers/sinadarbouy/mcp-nats)

**This MCP server is certified by [MCP Review](https://mcpreview.com/mcp-servers/sinadarbouy/mcp-nats).**

## Glama

[![sinadarbouy/mcp-nats MCP server](https://glama.ai/mcp/servers/sinadarbouy/mcp-nats/badges/card.svg)](https://glama.ai/mcp/servers/sinadarbouy/mcp-nats)

mcp-nats is listed on [Glama](https://glama.ai/mcp/servers/sinadarbouy/mcp-nats), where you can browse its tools, check its quality score, and try it online with the [MCP Inspector](https://glama.ai/mcp/inspector).

## Overview

This project provides a Model Context Protocol (MCP) server for NATS, enabling AI models and applications to interact with NATS messaging systems through a standardized interface. It exposes a comprehensive set of tools for interacting with NATS servers, making it ideal for AI-powered applications that need to work with messaging systems.

## What is MCP?

The Model Context Protocol (MCP) is an open protocol that standardizes how applications provide context to Large Language Models (LLMs). This server implements the MCP specification to provide NATS messaging capabilities to LLMs and AI applications, allowing them to:

- Interact with NATS messaging systems in a standardized way
- Safely inspect and monitor NATS servers and streams
- Perform read-only operations through a secure interface
- Integrate with other MCP-compatible clients and hosts

## Features
- Server Management (Read-only Operations)
  - List and inspect NATS servers
  - Server health monitoring and ping
  - Server information retrieval
  - Round-trip time (RTT) measurement
- Stream Operations
  - View and inspect NATS streams
  - Stream state and information queries
  - Message viewing and retrieval
  - Subject inspection
  - Create, edit, purge, seal, and delete streams
- Consumer Operations
  - List, inspect, and report JetStream consumers
  - Create, edit, copy, and delete consumers
  - Fetch messages from pull consumers
- Object Store Operations
  - Create and manage object store buckets
  - Put and get files from object stores
  - List buckets and their contents
  - Delete objects and buckets
  - Watch buckets for changes
  - Seal buckets to prevent updates
- Key-Value Operations
  - Create and manage KV buckets
  - Store and retrieve key-value pairs
  - Watch for KV updates
  - Delete keys and buckets
- Publish Operations
  - Publish messages to NATS subjects
  - Support for different message formats
  - Asynchronous message publishing
- Request-Reply Operations
  - Send a request and wait for a reply
- Subscribe Operations
  - Collect live core NATS messages for a bounded window
- Micro Services
  - Discover and ping NATS micro services (`nats micro` is experimental)
- Reply Operations
  - Answer NATS requests for a bounded window
- Account Operations
  - View account information and metrics
  - Generate account reports (connections and statistics)
  - Create and restore account backups
  - Inspect TLS chain for connected servers
- Multi-Account Support
  - Handle multiple NATS accounts simultaneously
  - Secure credential management
- MCP Integration
  - Implements MCP server specification
  - Compatible with MCP clients like Claude Desktop
  - Standardized tool definitions for LLM interaction
  - Safe, read-only operations for AI interaction with NATS

## Requirements
- Go 1.27 or later
- NATS server (accessible via URL)
- NATS credentials for authentication
- MCP-compatible client (e.g., Claude Desktop, or other MCP clients)

## Installation

### Using Go
```sh
go install github.com/sinadarbouy/mcp-nats/cmd/mcp-nats@latest
```

### Building from Source
```sh
git clone https://github.com/sinadarbouy/mcp-nats.git
cd mcp-nats
go build -o mcp-nats ./cmd/mcp-nats
```

### Helm chart (Kubernetes)

The chart is in [`deploy/charts/mcp-nats`](deploy/charts/mcp-nats). Install guides (including **OCI / GHCR** and umbrella-chart `dependencies`), values overview, probes, and the **HashiCorp Vault Agent Injector** example are in **[deploy/charts/mcp-nats/README.md](deploy/charts/mcp-nats/README.md)**.

Quick start from the repository root:

```sh
helm install mcp-nats ./deploy/charts/mcp-nats --namespace mcp-nats --create-namespace
```

Published releases are also installable from OCI, for example:

```sh
helm install mcp-nats oci://ghcr.io/sinadarbouy/charts/mcp-nats --version "0.1.5" --namespace mcp-nats --create-namespace
```

See the chart README for `Chart.yaml` dependency snippets and registry login.

### Container image signatures

Tagged releases push `ghcr.io/sinadarbouy/mcp-nats` and sign the multi-arch index (and each platform manifest) with [Sigstore Cosign](https://docs.sigstore.dev/cosign/signing/overview/) using keyless GitHub OIDC.

Verify a published tag:

```sh
cosign verify ghcr.io/sinadarbouy/mcp-nats:0.1.5 \
  --certificate-identity-regexp 'https://github.com/sinadarbouy/mcp-nats/.github/workflows/(release\.yml@refs/tags/v.*|sign-image\.yml@refs/heads/main)' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
```

Historical tags published before signing was added can be signed from **Actions → sign-image** (run from `main`).

### Official MCP Registry

This server is published to the [Official MCP Registry](https://registry.modelcontextprotocol.io/) as `io.github.sinadarbouy/mcp-nats`. Metadata lives in [`server.json`](server.json).

Keep `server.json`'s `version` and OCI image tag (`ghcr.io/sinadarbouy/mcp-nats:<version>`) in sync with the other release version files:

- `cmd/mcp-nats/main.go` (`Version`)
- `deploy/charts/mcp-nats/Chart.yaml` (`version` and `appVersion`)
- `deploy/charts/mcp-nats/values.yaml` (`image.tag`)

The release workflow checks that those values match on pull requests. On a `v*` tag it rewrites `server.json` to the tag version (without the leading `v`), validates it against the `2025-12-11` schema, and publishes with GitHub Actions OIDC after the GHCR image is pushed.

The published image carries the ownership label `io.modelcontextprotocol.server.name=io.github.sinadarbouy/mcp-nats`.

`NATS_<ACCOUNT>_CREDS` is the credentials-based auth path used by `docker run` (for example `NATS_SYS_CREDS` and `NATS_A_CREDS`). `NATS_NKEY`, `NATS_CERT`, `NATS_KEY`, and `NATS_CA` are file paths inside the container, so Docker users must mount those files and set the environment variables to the container paths.

### Tilt Integration Test (Docker Desktop Kubernetes)
Use Tilt to deploy both official NATS and the local `mcp-nats` chart for end-to-end auth testing.

Prerequisites:
- Tilt installed
- Helm installed
- Docker Desktop Kubernetes enabled
- Current kube context set to `docker-desktop`

Start the integration stack:
```sh
tilt up
```

This uses:
- `Tiltfile`
- `deploy/tilt/nats-values.yaml`
- `deploy/tilt/mcp-nats-values.yaml`
- a local image build with `deploy/tilt/Dockerfile.tilt` before Helm deploy

Stop and clean up:
```sh
tilt down
helm uninstall -n mcp-nats-tilt nats mcp-nats
kubectl delete namespace mcp-nats-tilt --ignore-not-found
```

Quick verification commands:
```sh
kubectl get pods,svc -n mcp-nats-tilt
kubectl logs -n mcp-nats-tilt deploy/mcp-nats
kubectl logs -n mcp-nats-tilt statefulset/nats
kubectl port-forward -n mcp-nats-tilt svc/mcp-nats 8000:8000
```

Auth smoke test:
- NATS is configured with `mcpuser` / `mcppassword` in `deploy/tilt/nats-values.yaml`.
- `mcp-nats` uses the same credentials via chart-managed secret in `deploy/tilt/mcp-nats-values.yaml`.
- If credentials mismatch, `mcp-nats` logs will show connection/authentication failures.

## Configuration

### Environment Variables
- `NATS_URL`: The URL of your NATS server (e.g., `localhost:4222` or `tls://localhost:4222`)
- `NATS_<ACCOUNT>_CREDS`: Base64 encoded NATS credentials for each account
  - Example: `NATS_SYS_CREDS`, `NATS_A_CREDS`
- `NATS_NO_AUTHENTICATION`: Set to "true" to enable anonymous connections (no credentials required)
- `NATS_USER`: Username or token for user/password authentication
- `NATS_PASSWORD`: Password for user/password authentication
- `NATS_NKEY`: Path to an NKey seed file
- `NATS_CERT`: Path to a TLS client certificate; must be set together with `NATS_KEY`
- `NATS_KEY`: Path to a TLS client private key; must be set together with `NATS_CERT`
- `NATS_CA`: Path to a TLS CA chain
- `NATS_TLS_FIRST`: Set to `true` to perform the TLS handshake first

### Command Line Flags
- `--transport`: Transport type (stdio, sse, or streamable-http), default: streamable-http
- `--address`: Address for HTTP transport to listen on, default: 0.0.0.0:8000
- `--endpoint-path`: Endpoint path for streamable-http transport, default: /mcp
- `--sse-address`: Deprecated alias of `--address`
- `--log-level`: Log level (debug, info, warn, error), default: info
- `--json-logs`: Output logs in JSON format, default: false
- `--no-authentication`: Allow anonymous connections without credentials
- `--user`: NATS username or token (can also be set via NATS_USER env var)
- `--password`: NATS password (can also be set via NATS_PASSWORD env var)
- `--nkey`: NATS NKey file (can also be set via NATS_NKEY env var)
- `--tlscert`: TLS client certificate (can also be set via NATS_CERT env var)
- `--tlskey`: TLS client private key (can also be set via NATS_KEY env var)
- `--tlsca`: TLS CA chain (can also be set via NATS_CA env var)
- `--tlsfirst`: Perform the TLS handshake before expecting the server greeting
- `--read-only`: Omit mutating MCP tools; default from `MCP_NATS_READ_ONLY` (`true`/`1`/`yes`)

`kv_watch`, `object_watch`, and `subscribe` collect updates for a bounded window and then return. Pass `timeout` as a Go duration such as `5s` (default `5s`, maximum `60s`). `request` waits up to `reply_timeout` (default `300ms`, maximum `60s`). `consumer_next` waits up to `wait` (default `5s`, maximum `60s`). `reply` listens for requests for the same bounded `timeout` window and does not run local commands.

### Health Endpoints (HTTP transports)
- `GET /livez`: process liveness check (does not validate NATS dependency)
- `GET /readyz`: readiness check (validates TCP connectivity to `NATS_URL`)
- `GET /healthz`: compatibility alias for liveness
- `GET /metrics`: Prometheus metrics for the MCP process

These endpoints are available when running with `sse` or `streamable-http` transport. `/metrics` shares the MCP HTTP port and has no separate authentication, so keep that listener cluster-internal.

### Helm chart probes

Default probes and `lifecycle.preStop` are documented in [deploy/charts/mcp-nats/README.md](deploy/charts/mcp-nats/README.md).

### Authentication Methods

The MCP NATS server supports these authentication methods:

1. **Credentials-based Authentication** (default): Uses NATS credentials files
   - Set `NATS_<ACCOUNT>_CREDS` environment variables
   - Requires `account_name` parameter in all tools

2. **User/Password Authentication**: Uses username and password
   - Set `NATS_USER` and `NATS_PASSWORD` environment variables or use `--user` and `--password` flags

3. **NKey Authentication**: Uses an NKey seed file
   - Set `NATS_NKEY` or use `--nkey`

4. **Anonymous Authentication**: No authentication required
   - Set `NATS_NO_AUTHENTICATION=true` environment variable or use `--no-authentication` flag

TLS client settings can be combined with any of these methods through `NATS_CERT`, `NATS_KEY`, `NATS_CA`, and `NATS_TLS_FIRST`.

### Example Usage
```sh
# Run with Streamable HTTP transport (default) and debug logging
./mcp-nats --log-level debug

# Run with custom Streamable HTTP endpoint path
./mcp-nats --transport streamable-http --address localhost:9000 --endpoint-path /mcp

# Run with JSON logging
./mcp-nats --json-logs

# Run with SSE transport
./mcp-nats --transport sse --address localhost:9000

# Run with anonymous authentication
./mcp-nats --no-authentication

# Run with user/password authentication
./mcp-nats --user myuser --password mypass

# Run with environment variables for authentication
NATS_NO_AUTHENTICATION=true ./mcp-nats
NATS_USER=myuser NATS_PASSWORD=mypass ./mcp-nats
```

### Using VSCode with remote MCP server
Make sure your .vscode/settings.json includes:
```json
"mcp": {
  "servers": {
    "nats": {
      "type": "streamable-http",
      "url": "http://localhost:8000/mcp"
    }
  }
}
```

**Cursor** (`mcpServers`):

```json
{
  "mcpServers": {
    "nats": {
      "env": {
        "NATS_URL": "nats://localhost:4222",
        "NATS_SYS_CREDS": "<base64 of SYS account creds>",
        "NATS_A_CREDS": "<base64 of A account creds>"
      },
      "url": "http://localhost:8000/mcp"
    }
  }
}
```

**Anonymous Authentication:**
```json
{
  "mcpServers": {
    "nats": {
      "env": {
        "NATS_URL": "nats://localhost:4222",
        "NATS_NO_AUTHENTICATION": "true"
      },
      "url": "http://localhost:8000/mcp"
    }
  }
}
```

**User/Password Authentication:**
```json
{
  "mcpServers": {
    "nats": {
      "env": {
        "NATS_URL": "nats://localhost:4222",
        "NATS_USER": "myuser",
        "NATS_PASSWORD": "mypass"
      },
      "url": "http://localhost:8000/mcp"
    }
  }
}
```

If using the binary:
```json
{
  "mcpServers": {
    "nats": {
      "command": "mcp-nats",
      "args": [
        "--transport",
        "stdio"
      ],
      "env": {
        "NATS_URL": "nats://localhost:4222",
        "NATS_SYS_CREDS": "<base64 of SYS account creds>",
        "NATS_A_CREDS": "<base64 of A account creds>"
      }
    }
  }
}
```

**Anonymous Authentication with Binary:**
```json
{
  "mcpServers": {
    "nats": {
      "command": "mcp-nats",
      "args": [
        "--transport",
        "stdio",
        "--no-authentication"
      ],
      "env": {
        "NATS_URL": "nats://localhost:4222"
      }
    }
  }
}
```

**User/Password Authentication with Binary:**
```json
{
  "mcpServers": {
    "nats": {
      "command": "mcp-nats",
      "args": [
        "--transport",
        "stdio",
        "--user",
        "myuser"
      ],
      "env": {
        "NATS_URL": "nats://localhost:4222",
        "NATS_PASSWORD": "mypass"
      }
    }
  }
}
```

**Docker Configuration:**
```json
{
  "mcpServers": {
    "nats": {
      "command": "docker",
      "args": [
        "run",
        "-i",
        "--rm",
        "--init",
        "-e",
        "NATS_URL",
        "-e",
        "NATS_SYS_CREDS",
        "ghcr.io/sinadarbouy/mcp-nats:0.1.5",
        "--transport",
        "stdio"
      ],
      "env": {
        "NATS_SYS_CREDS": "<base64 of SYS account creds>",
        "NATS_URL": "<nats url>"
      }
    }
  }
}
```

## Development

### Prerequisites
- Go 1.27+
- Docker (optional)
- NATS CLI
- Understanding of MCP specification

### Available Make Commands
```sh
make help      # Print help message
make build     # Build the binary
make run       # Run in stdio mode
make run-sse   # Run with SSE transport
make lint      # Run linters
```

## Testing with stdio Transport

For detailed instructions on how to test the MCP server using stdio transport, please refer to our [Stdio Example Guide](docs/stdio/stdio_example.md).

## Resources
- [Model Context Protocol Documentation](https://modelcontextprotocol.io/introduction)
- [MCP Specification](https://modelcontextprotocol.io)
- [Example MCP Servers](https://modelcontextprotocol.io/example-servers)

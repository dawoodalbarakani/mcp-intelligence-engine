# MCP Intelligence Engine

A model-agnostic execution-intelligence layer for discovering MCP capabilities, planning goal-oriented workflows, enforcing approvals, executing safely, collecting evidence, and verifying outcomes.

## Current implementation

### Foundation
- Go modular-monolith structure.
- Capability domain model with validated identity and immutable name/version keys.
- In-memory capability registry with deterministic search and exact-version inspection.
- Initial SQLite and PostgreSQL schema migrations.

### MCP server slice
- Uses the official [MCP Go SDK](https://github.com/modelcontextprotocol/go-sdk).
- Runs over MCP stdio transport.
- Exposes read-only tools:
  - `capability.search`: case-insensitive search by capability name or description, bounded to 100 results.
  - `capability.inspect`: inspect an exact name/version pair.
- Discovery and inspection do not authorize execution.

## Run

Requires Go 1.25 or later.

```sh
go mod tidy
go test -race ./...
go vet ./...
go run ./cmd/engine
```

The current server starts with an empty in-memory registry. Provider transport discovery and persistent registration are not implemented yet.

### External provider discovery
- Connects to remote providers using the official MCP Go SDK Streamable HTTP client.
- Calls only `tools/list`, follows bounded pagination, and never invokes discovered tools.
- Applies request, event-size, tool-count, and page-count limits.
- Uses HTTPS only, disables redirects and environment proxies, resolves DNS before dialing, rejects private/special-purpose IPs, and dials the validated IP directly to reduce DNS-rebinding and SSRF risk.
- Preserves TLS hostname verification while pinning each socket to a validated DNS answer.

### External provider metadata boundary
- Validates remote provider identities and HTTPS endpoint shape (no network connection is made by this package).
- Normalizes discovered tool metadata and preserves the JSON input schema.
- Treats provider descriptions, annotations, and schemas as untrusted data.
- Assigns a conservative high-risk default; destructive hints can raise classification to critical, while read-only hints cannot lower risk.
- Discovery metadata never grants execution permission.

## Not implemented yet

- MCP provider authentication/OAuth and stdio provider process management.
- Provider approval, persistence, scheduled refresh, and ingestion into the capability registry.
- Registration of discovered tools in the capability registry and persistent storage.
- Persistent SQLite/PostgreSQL repository adapters and migration runner.
- Tenant-aware policy enforcement, approval workflows, simulation, execution, evidence, and verification.
- Skill proposal and publishing.

No simulated result is represented as a real execution or verification result.

## Architecture rules

- Domain packages do not import infrastructure.
- Application services depend on repository interfaces.
- MCP handlers do not issue SQL directly.
- Capability discovery does not grant execution permission.
- Published capability versions are immutable; changes create a new version.
- External tool output is untrusted input.
- High-risk side effects require explicit approval bound to the exact operation and inputs.

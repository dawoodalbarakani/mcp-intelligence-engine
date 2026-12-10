# MCP Intelligence Engine

A model-agnostic execution-intelligence layer for discovering MCP capabilities, planning goal-oriented workflows, enforcing approvals, executing safely, collecting evidence, and verifying outcomes.

## Phase 2 foundation

- Go modular-monolith skeleton.
- Capability domain model with input validation and immutable name/version identity.
- In-memory registry and application service boundary.
- Initial SQLite and PostgreSQL schema migrations.
- TDD coverage for validation, duplicate-version rejection, multiple versions, and application persistence boundary.

## Not implemented yet

- MCP server transports or external MCP provider discovery.
- Persistent SQL repository adapters and migration runner.
- Authentication, tenant-aware policy enforcement, approvals, execution, evidence, and verification.

No simulated result is represented as a real execution or verification result.

## Verify

```sh
go test ./...
go test -race ./...
go vet ./...
```

## Architecture rules

- Domain packages do not import infrastructure.
- Application services depend on repository interfaces.
- MCP handlers call application services, never SQL directly.
- Capability discovery does not grant execution permission.
- Published capability versions are immutable; changes create a new version.

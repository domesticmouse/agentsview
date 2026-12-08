# internal/integrations

## Overview
Optional external service integration clients used by AgentsView to enrich archived content references without coupling core storage or ingest packages to vendor-specific wire protocols. Outbound integration calls enforce bounded timeouts, disable HTTP redirects, cap response payloads, and fail closed with generic availability errors while caching only successful lookups under bounded TTL and entry-count limits.

## Subdirectories & Boundaries
- `docbank`: [./docbank/EGM.md](./docbank/EGM.md) - HTTP client (`[docbank/client.go:Client]`) with a bounded mutex-guarded in-memory TTL cache (`time.Minute` TTL, `4096` max entries, `2s` timeout, `1 MiB` response cap) for looking up SHA-256 content references against a configured Docbank service (`X-Api-Key`).

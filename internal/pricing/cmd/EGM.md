# internal/pricing/cmd

## Overview
Standalone `package main` CLI tools that generate, validate, and restore the gzip-compressed pricing snapshot bundles embedded by `internal/pricing` (`internal/pricing/snapshot/`). Both generators require immutable 40-character lowercase SHA-1 source Git refs (`^[0-9a-f]{40}$`) and validate payloads against `internal/pricing/catalog` parsers and band rules before writing.

## Subdirectories & Boundaries
- `genai-snapshot`: [./genai-snapshot/EGM.md](./genai-snapshot/EGM.md) - Fetches GenAI Prices v2 JSON at a pinned 40-character Git commit SHA via `internal/pricing/catalog`, validates and wraps it in `[genai-snapshot/main.go:snapshotBundle]`, and writes the gzip-compressed snapshot bundle (`0o644`).
- `litellm-snapshot`: [./litellm-snapshot/EGM.md](./litellm-snapshot/EGM.md) - Generates, validates, and restores gzip-compressed LiteLLM pricing snapshots by merging upstream commits, a retained fallback commit, and curated model overlays, or restoring verified artifacts via `git` or HTTPS.

# plugins

## Overview

Top-level directory housing installable agent plugin packages distributed from
this repository for Claude Code and Codex clients.

## Subdirectories & Boundaries

- `agentsview-memory`:
  [`./agentsview-memory/EGM.md`](./agentsview-memory/EGM.md) — Native plugin
  package (`v0.1.2`) exposing AgentsView conversation-history recall via the
  `memory` MCP profile, `SessionStart` hook wrapper,
  `agentsview-finding-history` skill, and `agentsview-search-conversations`
  subagent.

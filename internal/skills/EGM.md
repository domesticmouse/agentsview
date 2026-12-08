# skills

## Overview
Embeds, renders, and classifies AgentsView skill, license, subagent, and MCP instruction templates for supported agent harnesses (`claude` and `agents`) and plugin packages.

## Interface
- `[mcp.go:MCPGuide]` `func MCPGuide(full bool) (string, error)` — Renders `finding-history.md.tmpl` for direct MCP clients (`DirectMCP=true`), selecting full tool-call guidance (`full=true`) or memory-limit guidance (`full=false`).
- `[skills.go:MemoryPluginVersion]` `const MemoryPluginVersion = "0.1.1"` — Version constant for the rendered memory plugin package.
- `[skills.go:Harness]` `type Harness string` — Skill discovery convention identifier (`HarnessClaude = "claude"`, `HarnessAgents = "agents"`).
- `[skills.go:AllHarnesses]` `func AllHarnesses() []Harness` — Returns all supported harnesses (`HarnessClaude`, `HarnessAgents`).
- `[skills.go:SkillName]` `const SkillName = "agentsview-finding-history"` — Directory and frontmatter name for the rendered skill.
- `[skills.go:Remote]` `type Remote struct { Server string; TokenFile string }` — Optional remote-daemon targeting embedded as `# install-remote:` JSON (`Empty`, `Validate`, `Args`, plus `ParseRemote`).
- `[skills.go:Rendered]` `type Rendered struct { Name string; RelativePath string; Content string; Hash string }` — Rendered skill, license, or agent artifact.
- `[skills.go:Render]` `func Render(h Harness, version string, remote Remote) (Rendered, error)` — Renders `SKILL.md` for harness `h` with a generated-by header and optional `# install-remote:` comment.
- `[skills.go:RenderPackage]` `func RenderPackage(h Harness, version string, remote Remote) ([]Rendered, error)` — Renders `SKILL.md`, `LICENSE`, and (for `HarnessClaude`) `.claude/agents/agentsview-search-conversations.md`.
- `[skills.go:RenderPluginPackage]` `func RenderPluginPackage(version string) ([]Rendered, error)` — Renders the Claude plugin package with `.claude/` stripped from `RelativePath`.
- `[skills.go:TargetDir]` `func TargetDir(h Harness, base string) string` — Resolves the target installation directory for `h` under `base`.
- `[skills.go:InstalledState]` `[skills.go:Classify]` `func Classify(existing []byte, fresh Rendered) InstalledState` — Classifies an installed file as `StateMissing`, `StateCurrent`, `StateStale`, `StateModified`, or `StateForeign`.
- Subdirectories: [`./cmd/EGM.md`](./cmd/EGM.md) — CLI command packages (`render-memory-plugin`) that materialize rendered plugin packages on disk.

## Invariants
- `[skills.go:tmpl]` Embedded templates (`templates/*.md.tmpl` and `templates/LICENSE` via `templatesFS`) are parsed at package init with `template.Must`, panicking if any template fails to parse.
- `[skills.go:renderTemplate]` Every rendered markdown template must begin with `frontmatterFence` (`"---\n"`); the generated-by header is injected on line 2 inside frontmatter, and `Hash` is the SHA-256 hex digest of `frontmatterFence + remoteLine + rest` (excluding the header line); `[skills.go:renderLicense]` places the header on line 1 of `LICENSE`.
- `[skills.go:headerPattern]` Must match `headerFormat` (64-char lowercase hex SHA-256 digest) so `Classify` and `splitGeneratedBody` round-trip accurately.
- `[skills.go:Remote.Validate]` Rejects ASCII control characters (`c < 0x20 || c == 0x7f`) in `Server` and `TokenFile` so `# install-remote:` comments remain single-line; `[skills.go:ParseRemote]` silently returns `Remote{}` on missing, malformed, or invalid comments.
- `[skills.go:render]` `[skills.go:renderPackage]` Harness must exist in `delegatePhrases` (`HarnessClaude` or `HarnessAgents`); only `HarnessClaude` emits the `agentsview-search-conversations.md` subagent artifact.
- `[skills.go:RenderPluginPackage]` Strips `.claude/` from slash-normalized `RelativePath` values while keeping `LICENSE` byte-identical to standalone Claude output.
- `[skills.go:MemoryPluginVersion]` Must be bumped alongside both plugin manifests whenever shipped plugin contents change.
- `[mcp.go:MCPGuide]` Always sets `templateData.DirectMCP = true`, appends `mcpSourceReads`, and toggles between `mcpToolCalls` (`full=true`) and `mcpMemoryLimit` (`full=false`).

## Side Effects
- None

## Verification
- Run: `go test -tags fts5 ./internal/skills/...`

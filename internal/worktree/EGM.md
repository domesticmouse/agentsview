# worktree

## Overview
Normalizes, validates, and resolves dynamic worktree-to-project mapping rules (`explicit`, `repo_dot_worktrees`, and `pattern` layouts) against observed session working directories.

## Interface
- `[rule.go:LayoutExplicit]` `const LayoutExplicit = "explicit"` — Static path-prefix to project mapping layout.
- `[rule.go:LayoutRepoDotWorktrees]` `const LayoutRepoDotWorktrees = "repo_dot_worktrees"` — Dynamic `{repo}.worktrees/*` layout.
- `[rule.go:LayoutPattern]` `const LayoutPattern = "pattern"` — Custom glob/placeholder layout containing `{repo}`.
- `[rule.go:RepoPlaceholder]` `const RepoPlaceholder = "{repo}"` — Placeholder token replaced by the resolved repository name.
- `[rule.go:Rule]` `type Rule struct { PathPrefix string; Layout string; Project string; Pattern string }` — Worktree/project mapping rule configuration.
- `[rule.go:Rule.Normalize]` `func (r Rule) Normalize() (Rule, error)` — Validates and normalizes a `Rule`.
- `[rule.go:IsDynamicLayout]` `func IsDynamicLayout(layout string) bool` — Reports whether `layout` is `LayoutRepoDotWorktrees` or `LayoutPattern`.
- `[rule.go:NormalizePattern]` `func NormalizePattern(pattern string) (string, error)` — Validates and canonicalizes a `LayoutPattern` pattern string.
- `[rule.go:ResolveProject]` `func ResolveProject(prefix, layout, pattern, cwd string) (string, bool)` — Resolves a normalized project name from `cwd` under `prefix`.
- `[rule.go:NormalizePath]` `func NormalizePath(value string) string` — Canonicalizes slash, Windows drive, and UNC paths.

## Invariants
- `[rule.go:Rule.Normalize]` Normalized `PathPrefix` must not be `""` or `"."`; empty `Layout` defaults to `LayoutExplicit` (or `LayoutPattern` if `Pattern` is non-empty); `Layout` must be one of `LayoutExplicit`, `LayoutRepoDotWorktrees`, or `LayoutPattern`.
- `[rule.go:Rule.Normalize]` `LayoutExplicit` requires non-empty `Project` (normalized via `parser.NormalizeName`) and empty `Pattern`; `LayoutRepoDotWorktrees` and `LayoutPattern` require empty `Project`; only `LayoutPattern` permits non-empty `Pattern` (validated by `NormalizePattern`).
- `[rule.go:NormalizePattern]` Pattern trims whitespace, converts `\` to `/`, strips leading/trailing `/`, must be non-empty, must contain `{repo}` (`RepoPlaceholder`) exactly once, must have no empty/`.`/`..` segments, no other `{` or `}` braces, no `**`, no `*` directly adjacent to `{repo}`, and no `*` on both sides of `{repo}` in the same segment.
- `[rule.go:ResolveProject]` Resolves only `LayoutRepoDotWorktrees` (`"{repo}.worktrees/*"`) or `LayoutPattern` with non-empty `pattern`; requires normalized `cwd` strictly below normalized `prefix`, non-empty trimmed `{repo}` capture, and normalizes the returned project via `parser.NormalizeName`.
- `[rule.go:compilePattern]` Compiled regex matches `^...(?:/|$)` with `*` as `[^/]+` and `{repo}` as `([^/]+?)`, matching deeper subdirectories inside a worktree.
- `[rule.go:NormalizePath]` Preserves Windows drive roots (`[a-zA-Z]:/`) and valid UNC roots (`//host/share`) outside `path.Clean` so `..` segments cannot escape volume roots.

## Side Effects
- `[rule.go:compiledPatterns]` `[rule.go:compilePattern]` Caches compiled `*regexp.Regexp` values keyed by pattern string in package-level `sync.Map` `compiledPatterns`.

## Verification
- Run: `go test -tags fts5 ./internal/worktree`

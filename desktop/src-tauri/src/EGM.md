# desktop/src-tauri/src

## Overview

Rust implementation of the Tauri desktop shell (`agentsview_desktop_lib`) and
binary entrypoint. Manages the embedded `agentsview` Go sidecar lifecycle
(data-version preflight, background daemon spawning, generational stop/restart
synchronization, and liveness/status probing), native menus and
close-to-tray/macOS Dock behavior, `agentsview://sessions/...` deep links,
navigation guarding, redacted desktop logging, auto-updater flow, Linux AppImage
Wayland preload / WebKitGTK fallback, Linux `chrome-host` native-messaging
handoff, and the `claude-auth` browser fetch bridge.

## Interface

- `[main.rs:main]` Binary entrypoint configuring Windows release GUI subsystem
  and invoking `agentsview_desktop_lib::run()`.
- `[updater_key.rs:PUBKEY_PATH]`, `[updater_key.rs:check]`,
  `[updater_key.rs:effective_pubkey]`, `[updater_key.rs:decode]` Compile-time
  and test validator confirming `plugins.updater.pubkey` (after optional
  `TAURI_CONFIG` merge-patch overlay) decodes as a base64 UTF-8 minisign
  public key.
- `[lib.rs:run]` Public library entrypoint. On Linux
  (`#[cfg(target_os = "linux")]`), intercepts `argv[1] == "chrome-host"`
  before Tauri initialization and `exec`s the sibling `agentsview` binary
  (`exe.with_file_name("agentsview")`) with forwarded arguments
  (`args_os().skip(1)`), exiting `1` on failure so Chrome native messaging
  never opens a desktop window; otherwise initializes Tauri plugins, deep
  links, menus/tray, preflight checks, sidecar launch, background probe, and
  auto-update scheduler.
- Tauri IPC commands (`#[tauri::command]`):
    - `[lib.rs:claude_auth_connect]` Opens/focuses the `claude-auth` sign-in
      WebviewWindow.
    - `[lib.rs:claude_auth_close]` Clears pending browser requests and closes
      `claude-auth` when hidden.
    - `[lib.rs:claude_auth_fetch]` Validates endpoint path, ensures hidden/live
      `claude-auth` window on `https://claude.ai`, evaluates `pageFetch`, and
      awaits up to 60s for the response.
    - `[lib.rs:claude_auth_fetch_result]` Delivers JS fetch results to
      `ClaudeAuthState::finish_browser_request`.
- Core state & types: `[lib.rs:ClaudeAuthState]`,
  `[lib.rs:ClaudeBrowserResponse]`, `[lib.rs:ClaudeBrowserFetchResult]`,
  `[lib.rs:BackendHost]`, `[lib.rs:BackendEndpoint]`, `[lib.rs:SidecarState]`,
  `[lib.rs:SidecarProcess]`, `[lib.rs:DeepLinkState]`,
  `[lib.rs:DeepLinkDispatch]`, `[lib.rs:DockModeCheckItem]`,
  `[lib.rs:DesktopMenuAction]`, `[lib.rs:SidecarLogRecord]`,
  `[lib.rs:SidecarStdoutUpdate]`, `[lib.rs:BackendStatusProbe]`,
  `[lib.rs:BackendRecoveryAction]`, `[lib.rs:MainWindowVisibility]`,
  `[lib.rs:DockMode]`, `[lib.rs:DockPresence]`,
  `[lib.rs:DataVersionPreflightError]`, `[lib.rs:LoginShellEnvError]`,
  `[lib.rs:UpdateGuard]`, `[lib.rs:InstallDownloadedUpdateError]`,
  `[lib.rs:StopLauncherResult]`, `[lib.rs:BackendProbeState]`,
  `[lib.rs:BackendPingResponse]`.
- Key subsystems & constants:
    - Constants/statics: `[lib.rs:HOST]`, `[lib.rs:LOCALHOST]`,
      `[lib.rs:IPV6_HOST]`, `[lib.rs:CLAUDE_AUTH_WINDOW_LABEL]`,
      `[lib.rs:CLAUDE_AUTH_URL]`, `[lib.rs:READY_TIMEOUT]`,
      `[lib.rs:BACKEND_PROBE_INTERVAL]`, `[lib.rs:UPDATE_SIDECAR_STOP_TIMEOUT]`,
      `[lib.rs:DATA_VERSION_TOO_NEW_EXIT_CODE]`, `[lib.rs:DEEP_LINK_SCHEME]`,
      `[lib.rs:LOGIN_SHELL_ENV]`, `[lib.rs:UPDATE_CHECK_ACTIVE]`.
    - Sidecar & env: `[lib.rs:run_data_version_preflight]`,
      `[lib.rs:launch_backend]`, `[lib.rs:launch_backend_from_handle]`,
      `[lib.rs:spawn_sidecar_with_args]`, `[lib.rs:sidecar_env]`,
      `[lib.rs:build_sidecar_env]`, `[lib.rs:forward_sidecar_logs]`,
      `[lib.rs:poll_background_status_after_launcher_exit]`,
      `[lib.rs:probe_backend_status]`.
    - Deep links, navigation & window/tray: `[lib.rs:setup_deep_link_handling]`,
      `[lib.rs:deep_link_session_route]`,
      `[lib.rs:init_navigation_guard_plugin]`, `[lib.rs:setup_menu]`,
      `[lib.rs:setup_status_item]`, `[lib.rs:setup_window_lifecycle]`,
      `[lib.rs:toggle_dock_mode]`, `[lib.rs:redirect_when_ready]`,
      `[lib.rs:recover_backend_after_failed_probe]`.
    - Logging, updates & Linux helpers: `[lib.rs:spawn_sidecar_log_writer]`,
      `[lib.rs:redact_sidecar_log_line]`, `[lib.rs:check_for_updates]`,
      `[lib.rs:stop_backend_and_wait]`,
      `[lib.rs:stop_detached_backend_for_update]`,
      `[lib.rs:apply_appimage_host_wayland_preload]`,
      `[lib.rs:spawn_webview_health_fallback]`,
      `[lib.rs:validate_claude_fetch_path]`, `[lib.rs:create_claude_auth_window]`.

## Invariants

- `[updater_key.rs:check]`, `[updater_key.rs:effective_pubkey]` Follows JSON
  merge-patch semantics over `plugins.updater.pubkey` and requires a standard
  base64 UTF-8 minisign public key.
- `[lib.rs:run]`, `[lib.rs:classify_data_version_preflight_exit]` Sidecar daemon
  is never launched if `serve --check-data-version` exits with
  `DATA_VERSION_TOO_NEW_EXIT_CODE` (`3`) or fails.
- `[lib.rs:save_sidecar]`, `[lib.rs:finish_update_stop_wait]`,
  `[lib.rs:act_if_current_backend]`, `[lib.rs:record_sidecar_terminated]`
  Monotonic `next_generation` / `terminated_generation` and `launch_gate`
  serialization prevent stale launchers or probes from mutating or restarting
  superseded sidecar generations while update-stop waiters are active.
- `[lib.rs:save_sidecar_endpoint]`, `[lib.rs:DeepLinkDispatch]`,
  `[lib.rs:deep_link_session_route]` Defers deep-link dispatch before
  publishing a backend endpoint; permits only `agentsview://sessions/<id>`
  (non-empty single segment, no `.`/`..`/`\`, optional `?msg=last|<digits>`).
- `[lib.rs:init_navigation_guard_plugin]`, `[lib.rs:is_allowed_navigation_url]`,
  `[lib.rs:is_allowed_external_open_url]` Restricts `claude-auth` to `https`
  and main windows to `tauri://localhost`, `http(s)://tauri.localhost` (no
  port), or active loopback backend port; opens blocked URLs externally only
  for `http`, `https`, `mailto`, `codex`, or `claude`.
- `[lib.rs:parse_writable_listening_endpoint_from_status]` Rejects
  `serve status` output containing `mode: ... read-only` so read-only mirrors
  are never targeted as the desktop backend.
- `[lib.rs:check_for_updates]`, `[lib.rs:UpdateGuard]`,
  `[lib.rs:install_downloaded_update]` Enforces single-flight update checks
  via `UPDATE_CHECK_ACTIVE`, refuses update installation if backend stop times
  out, and restarts the backend if installation errors after stopping.
- `[lib.rs:validate_claude_fetch_path]`, `[lib.rs:claude_auth_fetch]` Accepts
  only the 3 endpoint shapes from `claude-ai.txt` (enforcing hyphenated UUIDs
  matched case-insensitively and ASCII digits for `{offset}`), enforces 30s
  page-load and 60s response timeouts, and returns HTTP `401` without running
  JS if the webview origin is not `https://claude.ai`.
- `[lib.rs:drain_redacted_sidecar_log_lines]`,
  `[lib.rs:try_send_sidecar_log_record]` Redacts sensitive token/bearer values
  before disk/console logging and drops records rather than blocking
  stdout/stderr readers when the bounded log queue is full.
- `[lib.rs:apply_appimage_host_wayland_preload]`,
  `[lib.rs:host_wayland_candidate_allowed]` Linux AppImage Wayland preload
  skips relative/whitespace paths, paths inside `APPDIR`, and libraries whose
  ELF header (`EI_CLASS`, `EI_DATA`, `e_machine`) mismatches `/proc/self/exe`.

## Side Effects

- `[lib.rs:run]`, `[lib.rs:apply_appimage_host_wayland_preload]` On Linux,
  intercepts `argv[1] == "chrome-host"` before Tauri setup to `exec` the
  sibling `agentsview` binary (writing
  `[agentsview] chrome-host exec failed: ...` to stderr and exiting `1` on
  failure), and otherwise mutates process `WEBKIT_DISABLE_DMABUF_RENDERER` and
  `LD_PRELOAD` on Linux.
- `[lib.rs:spawn_sidecar_with_args]`, `[lib.rs:run_data_version_preflight]`,
  `[lib.rs:probe_backend_status]`,
  `[lib.rs:stop_detached_backend_for_update]`, `[lib.rs:request_process_stop]`,
  `[lib.rs:try_run_login_shell_env]`, `[lib.rs:read_ldconfig_library_listing]`
  Spawns `agentsview` sidecar commands, login-shell env probes (via
  tempfiles), `ldconfig -p` (Linux), and `kill -TERM`/`taskkill` termination
  commands.
- `[lib.rs:append_sidecar_log_record_at_path]`, `[lib.rs:read_dock_mode]`,
  `[lib.rs:write_dock_mode]`, `[lib.rs:read_desktop_env_file]` Reads/writes
  `app_log_dir()/agentsview-desktop.log` (`0o700` dir / `0o600` file on Unix),
  `<app_config_dir>/settings.json`, and `~/.agentsview/desktop.env`.
- `[lib.rs:backend_ready_on]`, `[lib.rs:backend_liveness_on]`,
  `[lib.rs:check_for_updates]`, `[lib.rs:claude_auth_fetch]` Executes TCP/HTTP
  probes to `/api/v1/version` and `/api/ping`, updater downloads, and
  `https://claude.ai` webview `fetch` calls.
- `[lib.rs:setup_menu]`, `[lib.rs:setup_status_item]`,
  `[lib.rs:setup_window_lifecycle]`, `[lib.rs:apply_dock_presence]`,
  `[lib.rs:spawn_webview_health_fallback]`, `[lib.rs:open_logs_folder]`
  Configures native menus/tray/dock policy, evaluates WebView JS
  (`window.eval`, `window.navigate`), shows dialogs, opens external
  URLs/folders, and spawns background threads/async tasks.

## Verification

- Run: `cargo test --manifest-path desktop/src-tauri/Cargo.toml`

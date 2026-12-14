# internal/config

## Overview

Package `config` loads, layers, migrates, validates, and atomically persists
AgentsView's runtime configuration (`config.toml`, with legacy `config.json`
migration and read-only fallback). It merges defaults, environment variables,
TOML tables, deployment overrides (`AGENTSVIEW_MODE`), and CLI flags
(`flag`/`pflag`), manages persistent installation/telemetry claims
(`telemetry-install-id`, `telemetry-daemon-active`, `telemetry-setup-finished`,
`telemetry-screen-views`), resolves multi-target PostgreSQL/ClickHouse and
remote/archive/session sources, and enforces fail-closed secret-file and
transport security rules.

## Interface

- Core Config & Loaders (`config.go`, `capture.go`, `hosted_raw.go`,
  `remote.go`):
    - `type Config struct` (including `T3StateDB`, `MarshalJSONTo`,
      `UnmarshalJSONFrom`, `BackgroundSyncFloor`, `ResolvedChartPalette`),
      `func Default() (Config, error)`, `func ResolveDataDir() (string, error)`
      `[config.go:Config]`, `[config.go:Config.BackgroundSyncFloor]`,
      `[config.go:Config.ResolvedChartPalette]`, `[config.go:Default]`,
      `[config.go:ResolveDataDir]`
    - `func Load(fs *flag.FlagSet) (Config, error)`,
      `func LoadPFlags(fs *pflag.FlagSet) (Config, error)`,
      `func LoadPFlagsFor(fs *pflag.FlagSet, scope ValidationScope) (Config, error)`
      `[config.go:Load]`, `[config.go:LoadPFlags]`,
      `[config.go:LoadPFlagsFor]`
    - `func LoadSettingsRestartConfig(current Config, fs *pflag.FlagSet) (Config, error)`,
      `func LoadRemoteServePFlags(fs *pflag.FlagSet) (Config, error)`
      `[config.go:LoadSettingsRestartConfig]`,
      `[config.go:LoadRemoteServePFlags]`
    - `func LoadMinimal() (Config, error)`,
      `func LoadMinimalFor(scope ValidationScope) (Config, error)`,
      `func LoadReadOnly() (Config, error)`,
      `func LoadReadOnlyFor(scope ValidationScope) (Config, error)`,
      `func LoadReadOnlyAt(dataDir string) (Config, error)`
      `[config.go:LoadMinimal]`, `[config.go:LoadMinimalFor]`,
      `[config.go:LoadReadOnly]`, `[config.go:LoadReadOnlyFor]`,
      `[config.go:LoadReadOnlyAt]`
    - `func RegisterServeFlags(fs *flag.FlagSet)`,
      `func RegisterServePFlags(fs *pflag.FlagSet)`
      `[config.go:RegisterServeFlags]`, `[config.go:RegisterServePFlags]`
    - `type CaptureConfig struct`, `func LoadCapture() (CaptureConfig, error)`
      `[capture.go:CaptureConfig]`, `[capture.go:LoadCapture]`
    - `type RawSyncConfig struct` (`Hosted`, `Upload`, `Server`, `DeviceID`,
      `CredentialFile`, `AllowInsecureHTTP`), `var ErrHostedRawMode`,
      `var ErrRawSyncHostedEnv`, `var ErrRawSyncConfig`,
      `var ErrRawSyncCredentialFile`, `func (c Config) HostedRawMode() bool`,
      `func (c Config) RawSyncUploadEnabled() bool`,
      `func (r RawSyncConfig) ResolveCredential() (string, error)`,
      `func LoadHostedRawMode() (bool, error)` `[hosted_raw.go:RawSyncConfig]`,
      `[hosted_raw.go:ErrHostedRawMode]`,
      `[hosted_raw.go:ErrRawSyncCredentialFile]`,
      `[hosted_raw.go:Config.RawSyncUploadEnabled]`,
      `[hosted_raw.go:RawSyncConfig.ResolveCredential]`,
      `[hosted_raw.go:LoadHostedRawMode]`
    - `type RemoteConfig struct`, `func LoadRemote() (RemoteConfig, error)`,
      `func (c RemoteConfig) Validate() error`,
      `func (c RemoteConfig) ReadToken() (string, error)`
      `[remote.go:RemoteConfig]`, `[remote.go:LoadRemote]`,
      `[remote.go:RemoteConfig.Validate]`, `[remote.go:RemoteConfig.ReadToken]`
- Validation, Paths & Persistence (`config.go`, `validation.go`, `paths.go`,
  `worktree_mappings.go`, `runtime_dir.go`, `installation.go`,
  `installation_read_other.go`, `installation_read_windows.go`):
    - `type ValidationScope uint16` (`ScopeLocal`, `ScopeServer`, `ScopeVector`,
      `ScopeRecall`, `ScopeInsights`, `ScopePG`, `ScopeClickHouse`,
      `ScopeDeployment`, `ScopeDocbank`),
      `func (c Config) ResolvedPublicURL() (string, error)`,
      `func ValidateProjectFilters(projects, excludeProjects []string) error`
      `[validation.go:ValidationScope]`, `[validation.go:ResolvedPublicURL]`,
      `[config.go:ValidateProjectFilters]`
    - `func RuntimeDir(dataDir string) string`,
      `func expandDataDir(cfg *Config) error`,
      `func expandLocalPaths(cfg *Config) error`,
      `func normalizeWorktreeMappings(input []worktree.Rule) ([]worktree.Rule, error)`
      `[runtime_dir.go:RuntimeDir]`, `[paths.go:expandDataDir]`,
      `[paths.go:expandLocalPaths]`,
      `[worktree_mappings.go:normalizeWorktreeMappings]`
    - `func IsDefaultAgentsviewDataDir(path string) bool`,
      `func IsDefaultAgentsviewDBPath(dbPath string) bool`,
      `func ValidateArtifactOriginID(origin string) error`,
      `func IsEnvDependentURL(s string) bool`
      `[config.go:IsDefaultAgentsviewDataDir]`,
      `[config.go:IsDefaultAgentsviewDBPath]`,
      `[config.go:ValidateArtifactOriginID]`, `[config.go:IsEnvDependentURL]`
    - `func (c *Config) LocalSessionMachine() string`,
      `func ValidateInstallationID(id string) error`,
      `func NewInstallationID() (string, error)`,
      `func readInstallationIDFile(path string) ([]byte, error)`
      `[installation.go:LocalSessionMachine]`,
      `[installation.go:ValidateInstallationID]`,
      `[installation.go:NewInstallationID]`,
      `[installation_read_other.go:readInstallationIDFile]`,
      `[installation_read_windows.go:readInstallationIDFile]`
    - `func (c *Config) SaveTerminalConfig(tc TerminalConfig) error`,
      `SaveSettings(patch map[string]any) error`, `EnsureAuthToken() error`,
      `SaveGithubToken(token string) error`, `SettingInFile(key string) bool`
      `[config.go:Config.SaveTerminalConfig]`,
      `[config.go:Config.SaveSettings]`, `[config.go:Config.EnsureAuthToken]`,
      `[config.go:Config.SaveGithubToken]`, `[config.go:SettingInFile]`
- Telemetry Claims (`telemetry_daemon_active.go`, `telemetry_screens.go`):
    - `func (c *Config) ClaimDaemonActive(now time.Time, send func() error) error`,
      `ClaimSetupFinished(send func() error) error`,
      `SetupFinishedClaimed() (bool, error)`
      `[telemetry_daemon_active.go:ClaimDaemonActive]`,
      `[telemetry_daemon_active.go:ClaimSetupFinished]`,
      `[telemetry_daemon_active.go:SetupFinishedClaimed]`
    - `func (c *Config) TelemetryScreenClaimsPath() string`,
      `MigrateTelemetryScreenClaims() error`
      `[telemetry_screens.go:TelemetryScreenClaimsPath]`,
      `[telemetry_screens.go:MigrateTelemetryScreenClaims]`
- Agents, Providers, Harnesses & Archives (`config.go`, `agent_directories.go`,
  `archive_sources.go`, `chatgpt.go`, `claude_ai.go`, `codex_cloud.go`,
  `meta_harnesses.go`):
    - `type AgentConfig struct`, `type AgentDirectoryConfig struct`,
      `type SessionSource struct` `[config.go:AgentConfig]`,
      `[agent_directories.go:AgentDirectoryConfig]`, `[config.go:SessionSource]`
    - `func AgentHomeDirs(...) []string`, `ConfiguredAgentHomes(...) []string`,
      `ScanDirs(...) ([]string, string)`, `SavedAgentDirs(...) []string`,
      `ConfiguredDirs(...) []string`, `ResolveDirs(...) []string`,
      `LocalProviderFactories() []parser.ProviderFactory`,
      `IsUserConfigured(...) bool`, `AgentDisabled(...) bool`,
      `AdoptSessionSources(src Config)` `[config.go:AgentHomeDirs]`,
      `[config.go:ConfiguredAgentHomes]`, `[config.go:ScanDirs]`,
      `[config.go:Config.LocalProviderFactories]`,
      `[agent_directories.go:Config.AdoptSessionSources]`
    - `func NormalizeDisabledAgents(...)`, `NormalizeAgentHomes(...)`,
      `(*Config).NormalizeAgentDirs(...)`, `MetaHarnessEnvVars() []string`,
      `T3StateDBPath() string`, `T3CodeStateDB(home string) string`
      `[config.go:NormalizeDisabledAgents]`, `[config.go:NormalizeAgentHomes]`,
      `[config.go:NormalizeAgentDirs]`,
      `[meta_harnesses.go:MetaHarnessEnvVars]`,
      `[meta_harnesses.go:T3StateDBPath]`, `[meta_harnesses.go:T3CodeStateDB]`
    - `type ArchiveSource struct` (`Path`, `ValidateArchiveSources`),
      `type RemoteTransport string` (`RemoteTransportHTTP`,
      `RemoteTransportSSH`), `type RemoteHost struct` (`SSHDestination`,
      `ValidateRemoteHosts`, `ValidateAutomaticRemoteHosts`)
      `[archive_sources.go:ArchiveSource]`, `[config.go:RemoteTransportHTTP]`,
      `[config.go:RemoteTransportSSH]`, `[config.go:RemoteHost]`,
      `[config.go:Config.ValidateRemoteHosts]`,
      `[config.go:Config.ValidateAutomaticRemoteHosts]`
    - `type ChatGPTConfig struct` (`SelectedProjects`),
      `type ChatGPTProject struct`, `type ChatGPTConfigError struct`,
      `ValidChatGPTProjectID`, `ValidChatGPTProjectName`,
      `DefaultChatGPTProjectName`, `(*Config).UpdateChatGPT`
      `[chatgpt.go:ChatGPTConfig]`,
      `[chatgpt.go:ChatGPTConfig.SelectedProjects]`,
      `[chatgpt.go:Config.UpdateChatGPT]`
    - `type ClaudeAIConfig struct`, `type ClaudeAIConfigError struct`
      `[claude_ai.go:ClaudeAIConfig]`, `[claude_ai.go:ClaudeAIConfigError]`
    - `type CodexCloudConfig struct` (`FetchEnabled`),
      `type CodexCloudConfigError struct` `[codex_cloud.go:CodexCloudConfig]`,
      `[codex_cloud.go:CodexCloudConfigError]`
- Replica Targets, Vector, Recall, Kata, Docbank, Insights, Pricing & Deployment
  (`config.go`, `deployment.go`, `docbank.go`, `image_text.go`, `kata.go`,
  `raw_derivation.go`, `recall.go`):
    - `type PGConfig struct` (`PushVectorsEnabled`, `ValidateRawDerivation`,
      `ValidatePGRawDerivation`, `RawWorkerBounds`),
      `type ResolvedPGTarget struct`, `DefaultPGTargetName`, `PGTargetNames`,
      `RawPGTarget`, `ResolvePG`, `ResolvePGTarget`, `ResolvePGTargets`,
      `HasPGPushTarget` `[config.go:PGConfig]`,
      `[config.go:Config.ResolvePGTarget]`,
      `[raw_derivation.go:PGConfig.ValidateRawDerivation]`,
      `[kata.go:Config.HasPGPushTarget]`
    - `type ClickHouseConfig struct` (`PushVectorsEnabled`),
      `type ResolvedClickHouseTarget struct`, `DefaultClickHouseTargetName`,
      `ClickHouseTargetNames`, `RawClickHouseTarget`, `ResolveClickHouse`,
      `ResolveClickHouseTarget`, `ResolveClickHouseTargets`
      `[config.go:ClickHouseConfig]`,
      `[config.go:Config.ResolveClickHouseTarget]`
    - `const DefaultRecallMaxRevisionLag = 256`, `type VectorConfig struct`
      (`Validate`, `ResolvedDBPath`), `type VectorEmbeddingsConfig struct`
      (`BuiltinModel`, `ServerNames`, `ResolvedDefaultServer`, `Server`,
      `EmbedModel`, `EmbedRoles`), `type VectorEmbeddingsServerConfig struct`
      (`FillShape`, `EmbedDeployment`, `EmbedTransport`, `APIKey`),
      `type VectorEmbedConfig struct` (`RunAfterSyncEnabled`),
      `ParseBackstopInterval`, `var ErrInvalidVectorSetup`, `IsOllamaDefaultPort`,
      `VectorSetupEmbeddings`, `SaveVectorEmbeddingsServer`,
      `VectorEmbeddingsServerCandidate`, `VectorExplicitlyDisabled`,
      `SharedVectorSetup`, `SaveVectorSetup` `[config.go:VectorConfig]`,
      `[config.go:VectorConfig.Validate]`,
      `[config.go:VectorConfig.ResolvedDBPath]`,
      `[config.go:VectorEmbeddingsConfig.BuiltinModel]`,
      `[config.go:VectorEmbeddingsConfig.ServerNames]`,
      `[config.go:VectorEmbeddingsConfig.ResolvedDefaultServer]`,
      `[config.go:VectorEmbeddingsConfig.Server]`,
      `[config.go:VectorEmbeddingsConfig.EmbedModel]`,
      `[config.go:VectorEmbeddingsConfig.EmbedRoles]`,
      `[config.go:VectorEmbeddingsServerConfig.FillShape]`,
      `[config.go:VectorEmbeddingsServerConfig.EmbedDeployment]`,
      `[config.go:VectorEmbeddingsServerConfig.EmbedTransport]`,
      `[config.go:VectorEmbeddingsServerConfig.APIKey]`,
      `[config.go:VectorEmbedConfig.RunAfterSyncEnabled]`,
      `[config.go:ParseBackstopInterval]`, `[config.go:ErrInvalidVectorSetup]`,
      `[config.go:IsOllamaDefaultPort]`, `[config.go:Config.SharedVectorSetup]`
    - `type RecallConfig struct`, `type RecallExtractConfig struct`
      (`CandidateFindings`, `AllowCandidateFindings`, `ResolvedServer`,
      `Validate`), `const RecallCandidateFindingsBlock = "block"`,
      `const RecallCandidateFindingsAllow = "allow"`,
      `type RecallExtractServerConfig struct` (`APIKey`),
      `type RecallExtractPromptsConfig struct`,
      `type RecallExtractRequestConfig struct`, `RedactedEndpoint`,
      `DisplayEndpoint`, `ValidateExtractEndpoint`, `ValidateExtractTransport`,
      `var ErrInvalidRecallSetup`, `type RecallExtractSetup struct`,
      `func (c *Config) SaveRecallExtract(in RecallExtractSetup) error`
      `[recall.go:RecallConfig]`, `[recall.go:RecallExtractConfig]`,
      `[recall.go:RecallExtractConfig.ResolvedServer]`,
      `[recall.go:RecallExtractConfig.Validate]`,
      `[recall.go:RecallExtractServerConfig.APIKey]`,
      `[recall.go:RecallCandidateFindingsBlock]`,
      `[recall.go:RecallExtractConfig.AllowCandidateFindings]`,
      `[recall.go:RedactedEndpoint]`, `[recall.go:DisplayEndpoint]`,
      `[recall.go:ValidateExtractEndpoint]`,
      `[recall.go:ValidateExtractTransport]`, `[recall.go:ErrInvalidRecallSetup]`,
      `[recall.go:RecallExtractSetup]`, `[recall.go:Config.SaveRecallExtract]`
    - `const DefaultKataProject`, `const DefaultKataActor`,
      `const DefaultKataTimeout`, `type KataConfig struct` (`FileToken`,
      `Validate`), `type IntegrationsConfig struct`,
      `type DocbankIntegration struct` (`Configured`, `Enabled`, `APIKey`,
      `Validate`), `const DefaultInsightAgent`, `type InsightsConfig struct`
      (`APIKey`, `Validate`), `InsightAgentNames`, `ParseInsightAgent`,
      `type ImageTextConfig struct` (`Policy`, `Validate`)
      `[kata.go:DefaultKataProject]`, `[kata.go:DefaultKataActor]`,
      `[kata.go:DefaultKataTimeout]`, `[kata.go:KataConfig]`,
      `[docbank.go:DocbankIntegration]`, `[config.go:DefaultInsightAgent]`,
      `[config.go:InsightsConfig]`, `[image_text.go:ImageTextConfig]`
    - `type TerminalConfig struct`, `type ProxyConfig struct`,
      `type AutomatedConfig struct`, `const DefaultFrictionBackfillDays`,
      `const DefaultFrictionAutoFileMinSessions`, `type FrictionConfig struct`
      (`Validate`), `type FrictionKataConfig struct` (`FileMinSessions`,
      `FileKinds`), `type CustomModelRate struct`, `PricingAliases`,
      `ResolveCursorAdminAPIKey` `[config.go:TerminalConfig]`,
      `[config.go:ProxyConfig]`, `[config.go:DefaultFrictionBackfillDays]`,
      `[config.go:DefaultFrictionAutoFileMinSessions]`,
      `[config.go:FrictionConfig]`, `[config.go:FrictionConfig.Validate]`,
      `[config.go:FrictionKataConfig.FileMinSessions]`,
      `[config.go:FrictionKataConfig.FileKinds]`, `[config.go:CustomModelRate]`,
      `[config.go:Config.ResolveCursorAdminAPIKey]`
    - `const DeploymentModeServe = "serve"`,
      `const DeploymentModePGServe = "pg-serve"`, `DeploymentMode`,
      `(*Config).ApplyDeploymentAuth`, `(*Config).ApplyDeploymentEmbeddings`
      `[deployment.go:DeploymentMode]`,
      `[deployment.go:Config.ApplyDeploymentAuth]`,
      `[deployment.go:Config.ApplyDeploymentEmbeddings]`
- UI & Storage Enums (`config.go`, `tool_result_images.go`, `zoom_level.go`,
  `zoomlevel_enumer.go`):
    - `type ChartPalette string` (`DefaultChartPalette`, `ParseChartPalette`),
      `type ArchiveContent string` (`ParseArchiveContent`, `OmitsToolContent`,
      `UsageOnly`) `[config.go:ChartPalette]`,
      `[config.go:DefaultChartPalette]`, `[config.go:ArchiveContent]`
    - `type ToolResultImages string` (`ToolResultImagesKeep`,
      `ToolResultImagesDrop`, `ToolResultImagesOffload`,
      `ParseToolResultImages`) `[tool_result_images.go:ToolResultImages]`,
      `[tool_result_images.go:ParseToolResultImages]`
    - `type ZoomLevel int` (`ZoomLevel67`..`ZoomLevel200`, `Validate`, `String`,
      `ZoomLevelString`, `ZoomLevelValues`, `ZoomLevelStrings`, `IsAZoomLevel`)
      `[zoom_level.go:ZoomLevel]`, `[zoomlevel_enumer.go:ZoomLevelString]`

## Invariants

- **Layering & isolation**: Although `loadConfigLayers` calls `loadEnv()` before
  `loadFile()`, `applyConfigTOML`, `loadFileWithMigration`, and target
  resolvers keep env overrides above the config file (`Default()` < config
  file < env < deployment env (`ScopeDeployment`) < explicit CLI flags
  (`fs.Visit`)) for `AgentDirs` (`envAgentDirs`), `AuthToken`, `CursorAdmin*`,
  `RawSync.Hosted`, and `PG`/`ClickHouse` env overrides (`pgEnvOverrides`,
  `clickHouseEnvOverrides`), matching `Load`'s doc comment; exceptions in
  `applyConfigTOML` are `DisableUpdateCheck` and explicitly defined
  `ArchiveContent` (`meta.IsDefined("archive_content")`), which overwrite
  `loadEnv()` `[config.go:Load]`, `[config.go:LoadPFlagsFor]`,
  `[config.go:loadConfigLayers]`, `[config.go:loadFileWithMigration]`,
  `[config.go:applyConfigTOML]`. `LoadRemoteServePFlags` clears SQLite
  serve/public/proxy fields `[config.go:LoadRemoteServePFlags]`. `LoadRemote`
  layers `[remote]` TOML values beneath non-whitespace `AGENTSVIEW_REMOTE_URL`
  and `AGENTSVIEW_REMOTE_TOKEN_FILE` overrides (resolving relative
  `token_file` paths against `config.toml`'s directory or `os.Getwd()` when
  overridden by env) `[remote.go:LoadRemote]`. Read-only loaders
  (`LoadReadOnly*`) never migrate files, write secrets, or generate
  installation IDs `[config.go:loadReadOnlyFor]`.
- **Path & worktree normalization**: `expandDataDir` / `expandLocalPaths` expand
  leading `~` across `DataDir`, `Terminal.CustomBin`,
  `Proxy.{Bin,TLSCert,TLSKey}`, `Vector.DBPath`, `Recall.Extract.Prompts.Dir`,
  `RawSync.CredentialFile`, `SyncIncludeCwdPrefixes`,
  `ArchiveSources.{Directory,Repository}`, `AgentDirs`, and
  `Agent.{Binary,Sandbox}` `[paths.go:expandDataDir]`,
  `[paths.go:expandLocalPaths]`; `LoadRemote` expands `~` in
  `RemoteConfig.TokenFile` `[remote.go:LoadRemote]`;
  `normalizeWorktreeMappings` trims and home-expands `PathPrefix`, applies
  `worktree.Rule.Normalize()`, and rejects duplicate `path_prefix` rules
  `[worktree_mappings.go:normalizeWorktreeMappings]`.
- **Platform installation reads**: `readInstallationIDFile` uses `os.ReadFile`
  on non-Windows and `windows.CreateFile` with
  `FILE_SHARE_READ|FILE_SHARE_WRITE|FILE_SHARE_DELETE` (prefixing paths
  `>= 248` chars with `\\?\` or `\\?\UNC\` via `installationIDWindowsPath`) on
  Windows `[installation_read_other.go:readInstallationIDFile]`,
  `[installation_read_windows.go:readInstallationIDFile]`.
- **Scoped validation & strict TOML schemas**: `ValidationScope == 0` validates
  all sections; out-of-scope errors warn to `os.Stderr` without failing
  `[validation.go:ValidationScope]`, `[validation.go:validateSection]`.
  Unknown keys fail in `[vector]` (`rejectUnknownVectorKeys`), `[remote]`
  (`LoadRemote`), 3-segment `[recall.extract]` keys (`applyConfigTOML`),
  `[agents.chatgpt]`, `[agents.claude-ai]`, `[agents.codex-cloud]` (isolated
  to `CodexCloudConfig.Err`), `[raw_sync]` (including explicit rejection of
  `raw_sync.credential` in `decodeRawSyncValue`), `archive_sources`,
  `worktree_mappings`, and `custom_model_pricing`, and legacy keys cannot
  coexist with `[agents.<type>]` `[config.go:rejectUnknownVectorKeys]`,
  `[remote.go:LoadRemote]`, `[config.go:applyConfigTOML]`,
  `[chatgpt.go:parseChatGPTTable]`, `[claude_ai.go:parseClaudeAITable]`,
  `[codex_cloud.go:parseCodexCloudTable]`,
  `[hosted_raw.go:decodeRawSyncValue]`,
  `[agent_directories.go:convertAgentTableMap]`. `meta.IsDefined` preserves
  explicit `0`/`false` values `[config.go:applyConfigTOML]`,
  `[config.go:normalizedEmbeddingsServers]`.
  `RecallExtractConfig.CandidateFindings` accepts `""`, `"block"`, or
  `"allow"`, and `ValidateProjectFilters` rejects mutually exclusive
  `projects` and `exclude_projects`
  `[recall.go:RecallExtractConfig.Validate]`,
  `[config.go:ValidateProjectFilters]`.
- **Named target & URL env expansion rules**: Legacy flat `[pg]`/`[clickhouse]`
  fields cannot mix with named `[pg.<name>]`/`[clickhouse.<name>]` tables,
  `"all"`/`"local"` are reserved target names, multiple targets require
  `default_*`, and `IsEnvDependentURL`/`expandBracedEnv` fail on unset
  `${VAR}` or standalone `$VAR` `[named_targets.go:parseNamedTargetSection]`,
  `[config.go:IsEnvDependentURL]`.
- **Secret isolation & endpoint redaction**: `oneSecretSource` forbids setting
  both `*_env` and `*_file`; `readSettingSecretFile` uses `secretref`
  ownership/permission checks without quoting secret values in errors
  `[secret_files.go:oneSecretSource]`,
  `[secret_files.go:readSettingSecretFile]`. `(RemoteConfig).ReadToken` reads
  `TokenFile` via `readSettingSecretFile` or falls back to
  `AGENTSVIEW_SERVER_TOKEN` `[remote.go:RemoteConfig.ReadToken]`.
  `(RawSyncConfig).ResolveCredential` prioritizes
  `AGENTSVIEW_RAW_SYNC_CREDENTIAL` over `readSettingSecretFile` on
  `CredentialFile`, wrapping file read errors with `ErrRawSyncCredentialFile`
  `[hosted_raw.go:RawSyncConfig.ResolveCredential]`. `RedactedEndpoint` fails
  closed (`"<unparseable endpoint>"`/`"<invalid endpoint>"`), strips userinfo,
  redacts paths/fragments/query params except `api-version`, `DisplayEndpoint`
  keeps scheme+host and appends `"/…"` when path/query/fragment are present,
  `ValidateExtractEndpoint` / `ValidateExtractTransport` block plain
  non-loopback `http` unless allowed, and `validateEndpoint` (shared by
  `KataConfig` and `RemoteConfig`) rejects URL credentials, queries/fragments,
  non-loopback plaintext `http` without opt-in, and `unix:///` unless
  `allowUnix` is set (`[remote]` disallows `unix://` and rejects `token_file`
  without `url`) `[recall.go:RedactedEndpoint]`,
  `[recall.go:DisplayEndpoint]`, `[recall.go:ValidateExtractEndpoint]`,
  `[recall.go:ValidateExtractTransport]`, `[kata.go:validateEndpoint]`,
  `[remote.go:RemoteConfig.Validate]`. `SaveRecallExtract` migrates
  `config.json`, locks `config.toml.lock`, leaves other servers/keys
  untouched, drops `allow_http` and key sources if the endpoint moves,
  validates via `recallExtractCandidate` + `in.Check` (`ErrInvalidRecallSetup`),
  writes and verifies `recall-api-key-<rand>` before committing
  `config.toml`, and removes unused owned key files
  `[recall.go:Config.SaveRecallExtract]`. `AcceptSessionPush` and
  `PGConfig.RawDerivation` both require `RequireAuth == true`
  `[validation.go:validateSessionPush]`,
  `[raw_derivation.go:PGConfig.ValidateRawDerivation]`.
- **Installation ID, artifact origin & archive guards**: `InstallationID` is a
  32-hex-char 128-bit ID (`telemetry-install-created` written before
  `telemetry-install-id`) `[installation.go:ValidateInstallationID]`,
  `[installation.go:ensureInstallationID]`. `ValidateArtifactOriginID` allows
  lowercase `[a-z0-9-]` without leading/trailing `-` and rejects `"local"`
  `[config.go:ValidateArtifactOriginID]`. `IsDefaultAgentsviewDataDir` /
  `IsDefaultAgentsviewDBPath` detect `.agentsview` across symlinks
  `[config.go:IsDefaultAgentsviewDBPath]`.
- **Telemetry claim atomicity**: `ClaimDaemonActive` and `ClaimSetupFinished`
  write the claim file under `<path>.lock` before invoking `send()` and roll
  back (restore prior contents or remove) if `send()` fails
  `[telemetry_daemon_active.go:claimTelemetry]`.
  `MigrateTelemetryScreenClaims` moves non-v1 unreadable
  `telemetry-screen-views` aside atomically
  `[telemetry_screens.go:MigrateTelemetryScreenClaims]`.

## Side Effects

- **Disk I/O, locking & migrations**: Acquires `flock` locks
  (`<DataDir>/config.toml.lock`, `telemetry-*.lock`), creates `DataDir`
  (`0o700`), reads/migrates `config.json` -> `config.toml`
  (`config.json.bak`), updates `config.toml` atomically
  (`atomicfile.WriteFile` following symlinks and preserving mode), writes
  private `recall-api-key-<rand>` files in `DataDir` (`atomicfile.WriteNew`)
  and best-effort removes unreferenced owned key files (`os.Remove`), reads
  secret files (`secretref` / `os.ReadFile`), and writes/removes
  `telemetry-install-*`, `telemetry-daemon-active`, `telemetry-setup-finished`,
  and `telemetry-screen-views*` `[config.go:migrateJSONToTOML]`,
  `[config.go:withFileLock]`, `[recall.go:Config.SaveRecallExtract]`,
  `[installation.go:ensureInstallationID]`,
  `[telemetry_daemon_active.go:claimTelemetry]`,
  `[telemetry_screens.go:MigrateTelemetryScreenClaims]`.
- **Environment variables & process state**: Reads `AGENTSVIEW_*` (including
  `AGENTSVIEW_REMOTE_URL`, `AGENTSVIEW_REMOTE_TOKEN_FILE`,
  `AGENTSVIEW_SERVER_TOKEN`, `AGENTSVIEW_RAW_SYNC_CREDENTIAL`),
  `AGENT_VIEWER_DATA_DIR`, `PG_SERVE`, `CURSOR_ADMIN_*`, `T3CODE_HOME`,
  provider env vars, `os.UserHomeDir`, `os.Getwd`, `os.Hostname`, and
  `os.LookupEnv` (`expandBracedEnv`); sets process-wide
  `parser.SetCursorMaxTranscriptMB`; resolves timezones (`time.LoadLocation`)
  `[config.go:loadEnv]`, `[remote.go:LoadRemote]`,
  `[remote.go:RemoteConfig.ReadToken]`,
  `[hosted_raw.go:RawSyncConfig.ResolveCredential]`,
  `[deployment.go:DeploymentMode]`,
  `[meta_harnesses.go:resolveMetaHarnessDefaultDirs]`,
  `[validation.go:applyCursorMaxTranscriptMB]`,
  `[config.go:FrictionConfig.Validate]`.
- **Logging, randomness & callbacks**: Reads `crypto/rand.Read` /
  `crypto/rand.Text` for `InstallationID`, `AuthToken`, `CursorSecret`, and
  `recall-api-key-*` filenames `[installation.go:NewInstallationID]`,
  `[config.go:Config.EnsureAuthToken]`, `[config.go:ensureCursorSecret]`,
  `[recall.go:Config.SaveRecallExtract]`; logs warnings via `log.Printf` /
  `os.Stderr` `[validation.go:validateSection]`,
  `[config.go:expandBracedEnv]`; invokes telemetry `send()` and
  `RecallExtractSetup.Check` callbacks
  `[telemetry_daemon_active.go:claimTelemetry]`,
  `[recall.go:Config.SaveRecallExtract]`.

## Verification

- Run: `go test -tags fts5 ./internal/config`

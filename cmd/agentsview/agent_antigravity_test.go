package main

import (
	"bytes"
	"encoding/json/v2"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go.kenn.io/agentsview/internal/antigravityplugin"
	"go.kenn.io/agentsview/internal/pathutil"
	"go.kenn.io/agentsview/internal/testutil"
)

func isolateAntigravityDataDir(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	data := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, "data"))
	t.Setenv("AGENTSVIEW_DATA_DIR", data)
	t.Setenv("AGENTSVIEW_MEMORY_SERVER", "")
	t.Setenv("AGENTSVIEW_MEMORY_PG", "")
	t.Setenv("AGENTSVIEW_NO_DAEMON", "")
	return data
}

func stubAntigravityEnv(t *testing.T, env antigravityEnv) {
	t.Helper()
	orig := defaultAntigravityEnv
	defaultAntigravityEnv = env
	t.Cleanup(func() { defaultAntigravityEnv = orig })
}

func matchingExeEnv(t *testing.T) antigravityEnv {
	t.Helper()
	exe := filepath.Join(t.TempDir(), "agentsview")
	require.NoError(t, os.WriteFile(exe, []byte("bin"), 0o755))
	return antigravityEnv{
		lookPath:   func(string) (string, error) { return exe, nil },
		runningExe: func() (string, error) { return exe, nil },
		getenv:     os.Getenv,
	}
}

func runAgentAntigravityCLI(args ...string) (string, string, error) {
	var stdout, stderr bytes.Buffer
	fullArgs := append([]string{"agent", "antigravity"}, args...)
	err := executeCLIWithLegacyFlagCompat(fullArgs, &stdout, &stderr)
	return stdout.String(), stderr.String(), err
}

func TestAgentAntigravityLifecycle_GitRootAndJSON(t *testing.T) {
	testutil.IsolateGit(t)
	dataDir := isolateAntigravityDataDir(t)
	stubAntigravityEnv(t, matchingExeEnv(t))

	repo := initTestGitRepo(t)
	nested := filepath.Join(repo, "pkg", "sub")
	require.NoError(t, os.MkdirAll(nested, 0o755))
	t.Chdir(nested)

	// Check before install: exits 1, reports missing JSON, creates no files.
	stdout, stderr, err := runAgentAntigravityCLI("check", "--json")
	require.Error(t, err)
	assert.Empty(t, stderr)
	assert.Equal(t, 1, reportCLIError(err, &bytes.Buffer{}))
	var rep antigravityCLIReport
	require.NoError(t, json.Unmarshal([]byte(stdout), &rep), stdout)
	assert.Equal(t, "check", rep.Action)
	assert.Equal(t, antigravityplugin.StatusMissing, rep.Status)
	assert.Equal(t, repo, rep.ProjectRoot)
	assert.Empty(t, rep.Warnings)
	assert.NoDirExists(t, filepath.Join(repo, ".agents"))

	// Install from nested subdir resolves git root.
	stdout, stderr, err = runAgentAntigravityCLI("install", "--format", "json")
	require.NoError(t, err, stderr)
	assert.Empty(t, stderr)
	require.NoError(t, json.Unmarshal([]byte(stdout), &rep), stdout)
	assert.Equal(t, "install", rep.Action)
	assert.Equal(t, antigravityplugin.StatusReady, rep.Status)
	assert.Equal(t, repo, rep.ProjectRoot)
	assert.True(t, rep.Changed)
	assert.Equal(t, antigravityplugin.SchemaVersion, rep.SchemaVersion)
	assert.Empty(t, rep.Warnings)

	pluginPath := filepath.Join(repo, ".agents", "plugins", antigravityplugin.PluginName, antigravityplugin.PluginFileName)
	mcpPath := filepath.Join(repo, ".agents", "plugins", antigravityplugin.PluginName, antigravityplugin.MCPConfigFileName)
	assert.FileExists(t, pluginPath)
	assert.FileExists(t, mcpPath)

	// Check in human mode: exits 0 when ready.
	stdout, stderr, err = runAgentAntigravityCLI("check")
	require.NoError(t, err, stderr)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "status: ready")
	assert.Contains(t, stdout, "plugin.json: current")
	assert.Contains(t, stdout, "mcp_config.json: current")

	// Install in human mode: idempotent and prints next step.
	stdout, stderr, err = runAgentAntigravityCLI("install")
	require.NoError(t, err, stderr)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "unchanged "+pluginPath)
	assert.Contains(t, stdout, "Next: reload or reopen the project in Antigravity")
	assert.Contains(t, stdout, "agentsview-traces_agentsview")

	// Remove in JSON mode.
	stdout, stderr, err = runAgentAntigravityCLI("remove", "--json")
	require.NoError(t, err, stderr)
	assert.Empty(t, stderr)
	require.NoError(t, json.Unmarshal([]byte(stdout), &rep), stdout)
	assert.Equal(t, "remove", rep.Action)
	assert.Equal(t, antigravityplugin.StatusMissing, rep.Status)
	assert.True(t, rep.Changed)
	assert.NoDirExists(t, rep.PluginDir)

	// Second remove in human mode: already absent.
	stdout, stderr, err = runAgentAntigravityCLI("remove")
	require.NoError(t, err, stderr)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "already absent:")

	// No config.toml or SQLite files created in AGENTSVIEW_DATA_DIR.
	entries, err := os.ReadDir(dataDir)
	require.NoError(t, err)
	assert.Empty(t, entries)
}

func TestAgentAntigravityValidationAndDirFlag(t *testing.T) {
	testutil.IsolateGit(t)
	isolateAntigravityDataDir(t)
	stubAntigravityEnv(t, matchingExeEnv(t))

	nonRepo := t.TempDir()
	resolvedNonRepo, err := pathutil.ResolveAbsolute(nonRepo)
	require.NoError(t, err)
	t.Chdir(resolvedNonRepo)

	// Outside git repo without --dir returns exit 65 and writes nothing.
	for _, sub := range []string{"install", "check", "remove"} {
		t.Run("outside git "+sub, func(t *testing.T) {
			stdout, stderr, err := runAgentAntigravityCLI(sub)
			require.Error(t, err)
			assert.Empty(t, stdout)
			var diag bytes.Buffer
			assert.Equal(t, cliValidationExitCode, reportCLIError(err, &diag))
			assert.Contains(t, diag.String(), "run inside a git repository or pass --dir <path>")
			assert.Empty(t, stderr)
			assert.NoDirExists(t, filepath.Join(resolvedNonRepo, ".agents"))
		})
	}

	// Missing --dir returns exit 65.
	missingDir := filepath.Join(resolvedNonRepo, "does-not-exist")
	_, _, err = runAgentAntigravityCLI("install", "--dir", missingDir)
	require.Error(t, err)
	assert.Equal(t, cliValidationExitCode, reportCLIError(err, &bytes.Buffer{}))

	// File as --dir returns exit 65.
	fileTarget := filepath.Join(resolvedNonRepo, "file.txt")
	require.NoError(t, os.WriteFile(fileTarget, []byte("x"), 0o644))
	_, _, err = runAgentAntigravityCLI("check", "--dir", fileTarget)
	require.Error(t, err)
	assert.Equal(t, cliValidationExitCode, reportCLIError(err, &bytes.Buffer{}))

	// Valid --dir succeeds outside git repo.
	targetDir := t.TempDir()
	resolvedTarget, err := pathutil.ResolveAbsolute(targetDir)
	require.NoError(t, err)
	stdout, stderr, err := runAgentAntigravityCLI("install", "--dir", targetDir, "--json")
	require.NoError(t, err, stderr)
	var rep antigravityCLIReport
	require.NoError(t, json.Unmarshal([]byte(stdout), &rep))
	assert.Equal(t, resolvedTarget, rep.ProjectRoot)
	assert.True(t, rep.Changed)
}

func TestAgentAntigravityConflictAndForce(t *testing.T) {
	testutil.IsolateGit(t)
	isolateAntigravityDataDir(t)
	stubAntigravityEnv(t, matchingExeEnv(t))

	repo := initTestGitRepo(t)
	t.Chdir(repo)

	_, _, err := runAgentAntigravityCLI("install")
	require.NoError(t, err)

	pluginPath := filepath.Join(repo, ".agents", "plugins", antigravityplugin.PluginName, antigravityplugin.PluginFileName)
	require.NoError(t, os.WriteFile(pluginPath, []byte(`{"name":"agentsview-traces","custom":true}`), 0o644))

	// Check exits 1 on modified file.
	stdout, _, err := runAgentAntigravityCLI("check", "--json")
	require.Error(t, err)
	assert.Equal(t, 1, reportCLIError(err, &bytes.Buffer{}))
	var rep antigravityCLIReport
	require.NoError(t, json.Unmarshal([]byte(stdout), &rep))
	assert.Equal(t, antigravityplugin.StatusModified, rep.Status)

	// Install refuses with exit 1 and --force hint.
	_, _, err = runAgentAntigravityCLI("install")
	require.Error(t, err)
	var diag bytes.Buffer
	assert.Equal(t, 1, reportCLIError(err, &diag))
	assert.Contains(t, diag.String(), "agentsview agent antigravity install --force")

	// Remove refuses with exit 1 and --force hint.
	_, _, err = runAgentAntigravityCLI("remove")
	require.Error(t, err)
	diag.Reset()
	assert.Equal(t, 1, reportCLIError(err, &diag))
	assert.Contains(t, diag.String(), "agentsview agent antigravity remove --force")

	// Force install restores ready state.
	stdout, _, err = runAgentAntigravityCLI("install", "--force", "--json")
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal([]byte(stdout), &rep))
	assert.Equal(t, antigravityplugin.StatusReady, rep.Status)

	// Force remove deletes even with extra files.
	extra := filepath.Join(repo, ".agents", "plugins", antigravityplugin.PluginName, "extra.txt")
	require.NoError(t, os.WriteFile(extra, []byte("extra"), 0o644))
	_, _, err = runAgentAntigravityCLI("remove", "--force")
	require.NoError(t, err)
	assert.NoDirExists(t, filepath.Join(repo, ".agents", "plugins", antigravityplugin.PluginName))
}

func TestAgentAntigravityPreflightWarnings(t *testing.T) {
	testutil.IsolateGit(t)
	isolateAntigravityDataDir(t)

	repo := initTestGitRepo(t)
	t.Chdir(repo)
	_, err := antigravityplugin.Install(repo, false)
	require.NoError(t, err)

	// Create .agents/plugins.json to trigger plugins_json_present.
	require.NoError(t, os.WriteFile(filepath.Join(repo, ".agents", "plugins.json"), []byte(`{"entries":[]}`), 0o644))

	t.Run("path missing, memory server, no daemon, plugins.json", func(t *testing.T) {
		t.Setenv("AGENTSVIEW_MEMORY_SERVER", "https://memory.example.com")
		t.Setenv("AGENTSVIEW_NO_DAEMON", "1")
		stubAntigravityEnv(t, antigravityEnv{
			lookPath:   func(string) (string, error) { return "", errors.New("not found") },
			runningExe: func() (string, error) { return "/bin/agentsview", nil },
			getenv:     os.Getenv,
		})

		stdout, stderr, err := runAgentAntigravityCLI("check", "--json")
		require.NoError(t, err, stderr)
		var rep antigravityCLIReport
		require.NoError(t, json.Unmarshal([]byte(stdout), &rep))
		assert.Equal(t, antigravityplugin.StatusReady, rep.Status)

		var codes []string
		var splitBrainMsg string
		for _, w := range rep.Warnings {
			codes = append(codes, w.Code)
			if w.Code == "memory_env_split_brain" {
				splitBrainMsg = w.Message
			}
		}
		assert.ElementsMatch(t, []string{
			"path_missing",
			"memory_env_split_brain",
			"daemon_auto_start_disabled",
			"plugins_json_present",
		}, codes)
		assert.Contains(t, splitBrainMsg, "agentsview-traces_agentsview")
		assert.Contains(t, splitBrainMsg, "concurrently")
		assert.Contains(t, splitBrainMsg, "local daemon/SQLite archive")
	})

	t.Run("path mismatch and memory pg", func(t *testing.T) {
		t.Setenv("AGENTSVIEW_MEMORY_SERVER", "")
		t.Setenv("AGENTSVIEW_MEMORY_PG", "1")
		t.Setenv("AGENTSVIEW_NO_DAEMON", "")

		dir := t.TempDir()
		binA := filepath.Join(dir, "a")
		binB := filepath.Join(dir, "b")
		require.NoError(t, os.WriteFile(binA, []byte("a"), 0o755))
		require.NoError(t, os.WriteFile(binB, []byte("b"), 0o755))

		stubAntigravityEnv(t, antigravityEnv{
			lookPath:   func(string) (string, error) { return binA, nil },
			runningExe: func() (string, error) { return binB, nil },
			getenv:     os.Getenv,
		})

		stdout, stderr, err := runAgentAntigravityCLI("install", "--json")
		require.NoError(t, err, stderr)
		var rep antigravityCLIReport
		require.NoError(t, json.Unmarshal([]byte(stdout), &rep))

		var codes []string
		for _, w := range rep.Warnings {
			codes = append(codes, w.Code)
		}
		assert.ElementsMatch(t, []string{
			"path_mismatch",
			"memory_env_split_brain",
			"plugins_json_present",
		}, codes)
	})
}

func TestAgentAntigravityCLISearchDiscovery(t *testing.T) {
	isolateCLISearch(t)
	got, stderr, err := runCLISearch("antigravity trace review", "--json")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var commands []string
	for _, r := range got.Results {
		commands = append(commands, r.Command)
	}
	assert.Contains(t, commands, "agentsview agent antigravity install")
	assert.NotContains(t, commands, "agentsview agent antigravity")
}

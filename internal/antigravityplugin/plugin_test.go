package antigravityplugin

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go.kenn.io/agentsview/internal/pathutil"
)

const wantPluginJSON = `{
  "name": "agentsview-traces",
  "displayName": "AgentsView Traces",
  "description": "Full-profile AgentsView MCP server for reviewing agent execution traces, tool calls, file edits, usage, quality signals, and friction findings.",
  "version": "0.1.0",
  "author": {
    "name": "Kenn Software LLC",
    "url": "https://agentsview.io"
  },
  "homepage": "https://agentsview.io/docs/mcp/",
  "repository": "https://github.com/kenn-io/agentsview"
}
`

const wantMCPConfigJSON = `{
  "mcpServers": {
    "agentsview": {
      "command": "agentsview",
      "args": [
        "mcp"
      ]
    }
  }
}
`

func canonicalTempDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	resolved, err := pathutil.ResolveAbsolute(dir)
	require.NoError(t, err)
	return resolved
}

func TestRenderExactJSON(t *testing.T) {
	pluginBytes, err := RenderPluginJSON()
	require.NoError(t, err)
	assert.Equal(t, wantPluginJSON, string(pluginBytes))

	mcpBytes, err := RenderMCPConfigJSON()
	require.NoError(t, err)
	assert.Equal(t, wantMCPConfigJSON, string(mcpBytes))
}

func TestClassifyFiles(t *testing.T) {
	t.Run("plugin.json", func(t *testing.T) {
		origPriors := priorPluginManifests
		priorPluginManifests = [][]byte{[]byte(`{"name":"agentsview-traces","version":"0.0.1"}`)}
		t.Cleanup(func() { priorPluginManifests = origPriors })

		tests := []struct {
			name string
			data []byte
			want FileState
		}{
			{name: "missing nil", data: nil, want: StateMissing},
			{name: "empty bytes invalid", data: []byte{}, want: StateInvalid},
			{name: "malformed json", data: []byte("{bad"), want: StateInvalid},
			{name: "exact current", data: []byte(wantPluginJSON), want: StateCurrent},
			{
				name: "reformatted whitespace still current",
				data: []byte(`{"repository":"https://github.com/kenn-io/agentsview","homepage":"https://agentsview.io/docs/mcp/","author":{"url":"https://agentsview.io","name":"Kenn Software LLC"},"version":"0.1.0","description":"Full-profile AgentsView MCP server for reviewing agent execution traces, tool calls, file edits, usage, quality signals, and friction findings.","displayName":"AgentsView Traces","name":"agentsview-traces"}`),
				want: StateCurrent,
			},
			{
				name: "known prior schema stale",
				data: []byte(`{"name": "agentsview-traces", "version": "0.0.1"}`),
				want: StateStale,
			},
			{
				name: "edited field modified",
				data: []byte(`{"name": "agentsview-traces", "version": "0.2.0"}`),
				want: StateModified,
			},
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				assert.Equal(t, tc.want, ClassifyPluginFile(tc.data))
			})
		}
	})

	t.Run("mcp_config.json", func(t *testing.T) {
		origPriors := priorMCPConfigs
		priorMCPConfigs = [][]byte{[]byte(`{"mcpServers":{"agentsview":{"command":"agentsview"}}}`)}
		t.Cleanup(func() { priorMCPConfigs = origPriors })

		tests := []struct {
			name string
			data []byte
			want FileState
		}{
			{name: "missing nil", data: nil, want: StateMissing},
			{name: "empty bytes invalid", data: []byte{}, want: StateInvalid},
			{name: "malformed json", data: []byte("["), want: StateInvalid},
			{name: "exact current", data: []byte(wantMCPConfigJSON), want: StateCurrent},
			{
				name: "minified current",
				data: []byte(`{"mcpServers":{"agentsview":{"args":["mcp"],"command":"agentsview"}}}`),
				want: StateCurrent,
			},
			{
				name: "known prior stale",
				data: []byte(`{"mcpServers":{"agentsview":{"command":"agentsview"}}}`),
				want: StateStale,
			},
			{
				name: "custom args modified",
				data: []byte(`{"mcpServers":{"agentsview":{"command":"agentsview","args":["mcp","--pg"]}}}`),
				want: StateModified,
			},
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				assert.Equal(t, tc.want, ClassifyMCPConfigFile(tc.data))
			})
		}
	})
}

func TestLifecycleAndPermissions(t *testing.T) {
	root := canonicalTempDir(t)

	// Initial Check: missing and strictly read-only.
	rep, err := Check(root)
	require.NoError(t, err)
	assert.Equal(t, "check", rep.Action)
	assert.Equal(t, StatusMissing, rep.Status)
	assert.Equal(t, root, rep.ProjectRoot)
	assert.Equal(t, filepath.Join(root, ".agents", "plugins", PluginName), rep.PluginDir)
	assert.False(t, rep.Changed)
	assert.Equal(t, []FileReport{
		{Name: PluginFileName, State: StateMissing},
		{Name: MCPConfigFileName, State: StateMissing},
	}, rep.Files)
	assert.NoDirExists(t, filepath.Join(root, ".agents"))

	// First Install: creates directory and both files.
	rep, err = Install(root, false)
	require.NoError(t, err)
	assert.Equal(t, "install", rep.Action)
	assert.Equal(t, StatusReady, rep.Status)
	assert.True(t, rep.Changed)
	assert.Equal(t, []FileReport{
		{Name: PluginFileName, State: StateCurrent, Action: "created"},
		{Name: MCPConfigFileName, State: StateCurrent, Action: "created"},
	}, rep.Files)

	pluginPath := filepath.Join(rep.PluginDir, PluginFileName)
	mcpPath := filepath.Join(rep.PluginDir, MCPConfigFileName)
	gotPlugin, err := os.ReadFile(pluginPath)
	require.NoError(t, err)
	assert.Equal(t, wantPluginJSON, string(gotPlugin))
	gotMCP, err := os.ReadFile(mcpPath)
	require.NoError(t, err)
	assert.Equal(t, wantMCPConfigJSON, string(gotMCP))

	if runtime.GOOS != "windows" {
		dirInfo, err := os.Stat(rep.PluginDir)
		require.NoError(t, err)
		assert.Equal(t, os.FileMode(0o755), dirInfo.Mode().Perm())

		for _, p := range []string{pluginPath, mcpPath} {
			fInfo, err := os.Stat(p)
			require.NoError(t, err)
			assert.Equal(t, os.FileMode(0o644), fInfo.Mode().Perm())
		}
	}

	// Check after Install: ready.
	rep, err = Check(root)
	require.NoError(t, err)
	assert.Equal(t, StatusReady, rep.Status)
	assert.Equal(t, []FileReport{
		{Name: PluginFileName, State: StateCurrent},
		{Name: MCPConfigFileName, State: StateCurrent},
	}, rep.Files)

	// Re-Install: idempotent, zero changes.
	rep, err = Install(root, false)
	require.NoError(t, err)
	assert.Equal(t, StatusReady, rep.Status)
	assert.False(t, rep.Changed)
	assert.Equal(t, []FileReport{
		{Name: PluginFileName, State: StateCurrent, Action: "unchanged"},
		{Name: MCPConfigFileName, State: StateCurrent, Action: "unchanged"},
	}, rep.Files)

	// Remove: removes plugin dir and files.
	rep, err = Remove(root, false)
	require.NoError(t, err)
	assert.Equal(t, "remove", rep.Action)
	assert.Equal(t, StatusMissing, rep.Status)
	assert.True(t, rep.Changed)
	assert.Equal(t, []FileReport{
		{Name: PluginFileName, State: StateMissing, Action: "removed"},
		{Name: MCPConfigFileName, State: StateMissing, Action: "removed"},
	}, rep.Files)
	assert.NoDirExists(t, rep.PluginDir)
	assert.DirExists(t, filepath.Join(root, ".agents", "plugins"))

	// Re-Remove: idempotent.
	rep, err = Remove(root, false)
	require.NoError(t, err)
	assert.Equal(t, StatusMissing, rep.Status)
	assert.False(t, rep.Changed)
	assert.Equal(t, []FileReport{
		{Name: PluginFileName, State: StateMissing, Action: "absent"},
		{Name: MCPConfigFileName, State: StateMissing, Action: "absent"},
	}, rep.Files)
}

func TestInstallDriftAndAtomicPreflight(t *testing.T) {
	t.Run("whitespace edit stays current without force and rewrites with force", func(t *testing.T) {
		root := canonicalTempDir(t)
		_, err := Install(root, false)
		require.NoError(t, err)

		pluginPath := filepath.Join(root, ".agents", "plugins", PluginName, PluginFileName)
		minified := `{"name":"agentsview-traces","displayName":"AgentsView Traces","description":"Full-profile AgentsView MCP server for reviewing agent execution traces, tool calls, file edits, usage, quality signals, and friction findings.","version":"0.1.0","author":{"name":"Kenn Software LLC","url":"https://agentsview.io"},"homepage":"https://agentsview.io/docs/mcp/","repository":"https://github.com/kenn-io/agentsview"}`
		require.NoError(t, os.WriteFile(pluginPath, []byte(minified), 0o644))

		rep, err := Install(root, false)
		require.NoError(t, err)
		assert.False(t, rep.Changed)
		assert.Equal(t, "unchanged", rep.Files[0].Action)
		raw, err := os.ReadFile(pluginPath)
		require.NoError(t, err)
		assert.Equal(t, minified, string(raw))

		rep, err = Install(root, true)
		require.NoError(t, err)
		assert.True(t, rep.Changed)
		assert.Equal(t, "updated", rep.Files[0].Action)
		raw, err = os.ReadFile(pluginPath)
		require.NoError(t, err)
		assert.Equal(t, wantPluginJSON, string(raw))
	})

	t.Run("stale prior schema upgrades without force", func(t *testing.T) {
		origPriors := priorPluginManifests
		priorPluginManifests = [][]byte{[]byte(`{"name":"agentsview-traces","version":"0.0.1"}`)}
		t.Cleanup(func() { priorPluginManifests = origPriors })

		root := canonicalTempDir(t)
		pluginDir := filepath.Join(root, ".agents", "plugins", PluginName)
		require.NoError(t, os.MkdirAll(pluginDir, 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(pluginDir, PluginFileName), []byte(`{"name":"agentsview-traces","version":"0.0.1"}`), 0o644))
		require.NoError(t, os.WriteFile(filepath.Join(pluginDir, MCPConfigFileName), []byte(wantMCPConfigJSON), 0o644))

		rep, err := Check(root)
		require.NoError(t, err)
		assert.Equal(t, StatusOutdated, rep.Status)
		assert.Equal(t, StateStale, rep.Files[0].State)

		rep, err = Install(root, false)
		require.NoError(t, err)
		assert.True(t, rep.Changed)
		assert.Equal(t, []FileReport{
			{Name: PluginFileName, State: StateCurrent, Action: "updated"},
			{Name: MCPConfigFileName, State: StateCurrent, Action: "unchanged"},
		}, rep.Files)
		raw, err := os.ReadFile(filepath.Join(pluginDir, PluginFileName))
		require.NoError(t, err)
		assert.Equal(t, wantPluginJSON, string(raw))
	})

	t.Run("modified mcp_config refuses atomically without creating plugin.json", func(t *testing.T) {
		root := canonicalTempDir(t)
		pluginDir := filepath.Join(root, ".agents", "plugins", PluginName)
		require.NoError(t, os.MkdirAll(pluginDir, 0o755))
		custom := `{"mcpServers":{"agentsview":{"command":"custom"}}}`
		mcpPath := filepath.Join(pluginDir, MCPConfigFileName)
		require.NoError(t, os.WriteFile(mcpPath, []byte(custom), 0o644))

		rep, err := Check(root)
		require.NoError(t, err)
		assert.Equal(t, StatusModified, rep.Status)

		_, err = Install(root, false)
		require.Error(t, err)
		conflict, ok := errors.AsType[*ConflictError](err)
		require.True(t, ok, "expected *ConflictError, got %T", err)
		assert.Equal(t, mcpPath, conflict.Path)
		assert.NoFileExists(t, filepath.Join(pluginDir, PluginFileName))
		got, readErr := os.ReadFile(mcpPath)
		require.NoError(t, readErr)
		assert.Equal(t, custom, string(got))

		rep, err = Install(root, true)
		require.NoError(t, err)
		assert.True(t, rep.Changed)
		assert.Equal(t, StatusReady, rep.Status)
		assert.Equal(t, []FileReport{
			{Name: PluginFileName, State: StateCurrent, Action: "created"},
			{Name: MCPConfigFileName, State: StateCurrent, Action: "updated"},
		}, rep.Files)
	})

	t.Run("malformed or empty file classifies invalid and requires force", func(t *testing.T) {
		for _, bad := range [][]byte{{}, []byte("{not-json")} {
			root := canonicalTempDir(t)
			pluginDir := filepath.Join(root, ".agents", "plugins", PluginName)
			require.NoError(t, os.MkdirAll(pluginDir, 0o755))
			pluginPath := filepath.Join(pluginDir, PluginFileName)
			require.NoError(t, os.WriteFile(pluginPath, bad, 0o644))

			rep, err := Check(root)
			require.NoError(t, err)
			assert.Equal(t, StatusInvalid, rep.Status)
			assert.Equal(t, StateInvalid, rep.Files[0].State)

			_, err = Install(root, false)
			require.Error(t, err)
			_, ok := errors.AsType[*ConflictError](err)
			require.True(t, ok)
			assert.NoFileExists(t, filepath.Join(pluginDir, MCPConfigFileName))

			rep, err = Install(root, true)
			require.NoError(t, err)
			assert.Equal(t, StatusReady, rep.Status)
		}
	})

	t.Run("directory at target file fails even with force", func(t *testing.T) {
		root := canonicalTempDir(t)
		pluginPath := filepath.Join(root, ".agents", "plugins", PluginName, PluginFileName)
		require.NoError(t, os.MkdirAll(pluginPath, 0o755))

		rep, err := Check(root)
		require.NoError(t, err)
		assert.Equal(t, StatusInvalid, rep.Status)

		_, err = Install(root, true)
		require.Error(t, err)
		_, isConflict := errors.AsType[*ConflictError](err)
		assert.False(t, isConflict)
		assert.DirExists(t, pluginPath)
	})

	t.Run("symlink inside root classifies invalid and force replaces without touching target", func(t *testing.T) {
		root := canonicalTempDir(t)
		target := filepath.Join(root, "keep.json")
		require.NoError(t, os.WriteFile(target, []byte("keep"), 0o644))

		pluginDir := filepath.Join(root, ".agents", "plugins", PluginName)
		require.NoError(t, os.MkdirAll(pluginDir, 0o755))
		pluginPath := filepath.Join(pluginDir, PluginFileName)
		if err := os.Symlink(target, pluginPath); err != nil {
			t.Skipf("symlinks unsupported: %v", err)
		}

		rep, err := Check(root)
		require.NoError(t, err)
		assert.Equal(t, StatusInvalid, rep.Status)
		assert.Equal(t, StateInvalid, rep.Files[0].State)

		_, err = Install(root, false)
		require.Error(t, err)
		_, isConflict := errors.AsType[*ConflictError](err)
		assert.True(t, isConflict)

		rep, err = Install(root, true)
		require.NoError(t, err)
		assert.Equal(t, StatusReady, rep.Status)

		kept, err := os.ReadFile(target)
		require.NoError(t, err)
		assert.Equal(t, "keep", string(kept))

		info, err := os.Lstat(pluginPath)
		require.NoError(t, err)
		assert.True(t, info.Mode().IsRegular())
	})
}

func TestRemoveSafetyAndSiblingPreservation(t *testing.T) {
	t.Run("refuses modified file and extra files without force", func(t *testing.T) {
		root := canonicalTempDir(t)
		_, err := Install(root, false)
		require.NoError(t, err)

		// Preserve sibling plugin and skills.
		otherPlugin := filepath.Join(root, ".agents", "plugins", "other-plugin", "plugin.json")
		skillFile := filepath.Join(root, ".agents", "skills", "custom", "SKILL.md")
		require.NoError(t, os.MkdirAll(filepath.Dir(otherPlugin), 0o755))
		require.NoError(t, os.MkdirAll(filepath.Dir(skillFile), 0o755))
		require.NoError(t, os.WriteFile(otherPlugin, []byte(`{"name":"other-plugin"}`), 0o644))
		require.NoError(t, os.WriteFile(skillFile, []byte("# skill\n"), 0o644))

		extraFile := filepath.Join(root, ".agents", "plugins", PluginName, "notes.txt")
		require.NoError(t, os.WriteFile(extraFile, []byte("user notes"), 0o644))

		_, err = Remove(root, false)
		require.Error(t, err)
		conflict, ok := errors.AsType[*ConflictError](err)
		require.True(t, ok)
		assert.Equal(t, extraFile, conflict.Path)
		assert.FileExists(t, filepath.Join(root, ".agents", "plugins", PluginName, PluginFileName))

		rep, err := Remove(root, true)
		require.NoError(t, err)
		assert.True(t, rep.Changed)
		assert.NoDirExists(t, filepath.Join(root, ".agents", "plugins", PluginName))
		assert.FileExists(t, otherPlugin)
		assert.FileExists(t, skillFile)
	})

	t.Run("refuses modified managed file without force", func(t *testing.T) {
		root := canonicalTempDir(t)
		_, err := Install(root, false)
		require.NoError(t, err)

		mcpPath := filepath.Join(root, ".agents", "plugins", PluginName, MCPConfigFileName)
		require.NoError(t, os.WriteFile(mcpPath, []byte(`{"mcpServers":{"agentsview":{"command":"other"}}}`), 0o644))

		_, err = Remove(root, false)
		require.Error(t, err)
		conflict, ok := errors.AsType[*ConflictError](err)
		require.True(t, ok)
		assert.Equal(t, mcpPath, conflict.Path)
		assert.FileExists(t, mcpPath)
	})
}

func TestSiblingNameCollision(t *testing.T) {
	root := canonicalTempDir(t)
	siblingDir := filepath.Join(root, ".agents", "plugins", "custom-traces")
	require.NoError(t, os.MkdirAll(siblingDir, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(siblingDir, PluginFileName), []byte(`{"name":"agentsview-traces"}`), 0o644))

	rep, err := Check(root)
	require.NoError(t, err)
	assert.Equal(t, StatusMissing, rep.Status)
	assert.Equal(t, siblingDir, rep.CollisionDir)

	_, err = Install(root, false)
	require.Error(t, err)
	conflict, ok := errors.AsType[*ConflictError](err)
	require.True(t, ok)
	assert.Equal(t, siblingDir, conflict.Path)
	assert.NoDirExists(t, filepath.Join(root, ".agents", "plugins", PluginName))

	rep, err = Install(root, true)
	require.NoError(t, err)
	assert.Equal(t, StatusReady, rep.Status)
	assert.Equal(t, siblingDir, rep.CollisionDir)
}

func TestSymlinkConfinementRejectsEscapes(t *testing.T) {
	outside := canonicalTempDir(t)
	outsideTarget := filepath.Join(outside, "escaped")
	require.NoError(t, os.MkdirAll(outsideTarget, 0o755))

	cases := []struct {
		name  string
		setup func(t *testing.T, root string)
	}{
		{
			name: "dot agents escapes",
			setup: func(t *testing.T, root string) {
				t.Helper()
				if err := os.Symlink(outsideTarget, filepath.Join(root, ".agents")); err != nil {
					t.Skipf("symlinks unsupported: %v", err)
				}
			},
		},
		{
			name: "plugins dir escapes",
			setup: func(t *testing.T, root string) {
				t.Helper()
				require.NoError(t, os.MkdirAll(filepath.Join(root, ".agents"), 0o755))
				if err := os.Symlink(outsideTarget, filepath.Join(root, ".agents", "plugins")); err != nil {
					t.Skipf("symlinks unsupported: %v", err)
				}
			},
		},
		{
			name: "plugin dir escapes",
			setup: func(t *testing.T, root string) {
				t.Helper()
				require.NoError(t, os.MkdirAll(filepath.Join(root, ".agents", "plugins"), 0o755))
				if err := os.Symlink(outsideTarget, filepath.Join(root, ".agents", "plugins", PluginName)); err != nil {
					t.Skipf("symlinks unsupported: %v", err)
				}
			},
		},
		{
			name: "plugin.json escapes",
			setup: func(t *testing.T, root string) {
				t.Helper()
				pluginDir := filepath.Join(root, ".agents", "plugins", PluginName)
				require.NoError(t, os.MkdirAll(pluginDir, 0o755))
				outsideFile := filepath.Join(outside, "outside.json")
				require.NoError(t, os.WriteFile(outsideFile, []byte("{}"), 0o644))
				if err := os.Symlink(outsideFile, filepath.Join(pluginDir, PluginFileName)); err != nil {
					t.Skipf("symlinks unsupported: %v", err)
				}
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := canonicalTempDir(t)
			tc.setup(t, root)

			_, err := Check(root)
			require.Error(t, err)

			_, err = Install(root, true)
			require.Error(t, err)
			_, isConflict := errors.AsType[*ConflictError](err)
			assert.False(t, isConflict)

			_, err = Remove(root, true)
			require.Error(t, err)
			_, isConflict = errors.AsType[*ConflictError](err)
			assert.False(t, isConflict)
		})
	}
}

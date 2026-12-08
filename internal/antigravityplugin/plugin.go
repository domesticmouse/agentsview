// Package antigravityplugin manages project-scoped Antigravity trace-review
// plugin manifests (plugin.json and mcp_config.json) with deterministic
// rendering, semantic JSON classification, symlink path confinement, and
// atomic preflight checks.
package antigravityplugin

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"

	"go.kenn.io/kit/atomicfile"

	"go.kenn.io/agentsview/internal/pathutil"
)

const (
	// PluginName is the Antigravity plugin directory and manifest name.
	PluginName = "agentsview-traces"
	// ServerName is the MCP server key registered in mcp_config.json.
	ServerName = "agentsview"
	// SchemaVersion is the pinned manifest version written to plugin.json.
	SchemaVersion = "0.1.0"
	// PluginFileName is the Antigravity plugin manifest filename.
	PluginFileName = "plugin.json"
	// MCPConfigFileName is the Antigravity MCP server config filename.
	MCPConfigFileName = "mcp_config.json"
)

// FileState classifies an individual managed plugin file on disk.
type FileState string

const (
	StateMissing  FileState = "missing"
	StateCurrent  FileState = "current"
	StateStale    FileState = "stale"
	StateModified FileState = "modified"
	StateInvalid  FileState = "invalid"
)

// PluginStatus summarizes the aggregate state of the workspace plugin.
type PluginStatus string

const (
	StatusReady    PluginStatus = "ready"
	StatusMissing  PluginStatus = "missing"
	StatusOutdated PluginStatus = "outdated"
	StatusModified PluginStatus = "modified"
	StatusInvalid  PluginStatus = "invalid"
)

// FileReport describes the state and action taken for one managed file.
type FileReport struct {
	Name   string    `json:"name"`
	State  FileState `json:"state"`
	Action string    `json:"action,omitempty"`
}

// Report describes the outcome of Check, Install, or Remove.
type Report struct {
	Action        string       `json:"action"`
	Status        PluginStatus `json:"status"`
	ProjectRoot   string       `json:"project_root"`
	PluginDir     string       `json:"plugin_dir"`
	SchemaVersion string       `json:"schema_version"`
	Changed       bool         `json:"changed"`
	Files         []FileReport `json:"files"`
	CollisionDir  string       `json:"collision_dir,omitempty"`
}

// ConflictError indicates that Install or Remove refused to overwrite or
// delete modified, invalid, or colliding state without force.
type ConflictError struct {
	Path   string
	Reason string
}

func (e *ConflictError) Error() string {
	if e.Path == "" {
		return e.Reason
	}
	return fmt.Sprintf("%s: %s", e.Path, e.Reason)
}

type pluginAuthor struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type pluginManifest struct {
	Name        string       `json:"name"`
	DisplayName string       `json:"displayName"`
	Description string       `json:"description"`
	Version     string       `json:"version"`
	Author      pluginAuthor `json:"author"`
	Homepage    string       `json:"homepage"`
	Repository  string       `json:"repository"`
}

type mcpServerEntry struct {
	Command string   `json:"command"`
	Args    []string `json:"args"`
}

type mcpConfigManifest struct {
	MCPServers map[string]mcpServerEntry `json:"mcpServers"`
}

// Append-only canonical JSON renders from prior schema versions so Install can
// upgrade unmodified older plugin files without --force. Empty in v0.1.0.
var (
	priorPluginManifests [][]byte
	priorMCPConfigs      [][]byte
)

// RenderPluginJSON renders the canonical plugin.json bytes with deterministic
// formatting and a trailing newline.
func RenderPluginJSON() ([]byte, error) {
	manifest := pluginManifest{
		Name:        PluginName,
		DisplayName: "AgentsView Traces",
		Description: "Full-profile AgentsView MCP server for reviewing agent execution traces, tool calls, file edits, usage, quality signals, and friction findings.",
		Version:     SchemaVersion,
		Author: pluginAuthor{
			Name: "Kenn Software LLC",
			URL:  "https://agentsview.io",
		},
		Homepage:   "https://agentsview.io/docs/mcp/",
		Repository: "https://github.com/kenn-io/agentsview",
	}
	return marshalCanonicalJSON(manifest)
}

// RenderMCPConfigJSON renders the canonical mcp_config.json bytes with
// deterministic formatting and a trailing newline.
func RenderMCPConfigJSON() ([]byte, error) {
	cfg := mcpConfigManifest{
		MCPServers: map[string]mcpServerEntry{
			ServerName: {
				Command: "agentsview",
				Args:    []string{"mcp"},
			},
		},
	}
	return marshalCanonicalJSON(cfg)
}

func marshalCanonicalJSON(v any) ([]byte, error) {
	data, err := json.Marshal(v, jsontext.WithIndent("  "), json.Deterministic(true))
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

// ClassifyPluginFile classifies raw plugin.json bytes semantically. A nil slice
// means absent (StateMissing); an empty non-nil slice or malformed JSON is
// classified as StateInvalid.
func ClassifyPluginFile(data []byte) FileState {
	want, err := RenderPluginJSON()
	if err != nil {
		return StateInvalid
	}
	return classifyJSONBytes(data, want, priorPluginManifests)
}

// ClassifyMCPConfigFile classifies raw mcp_config.json bytes semantically. A
// nil slice means absent (StateMissing); an empty non-nil slice or malformed
// JSON is classified as StateInvalid.
func ClassifyMCPConfigFile(data []byte) FileState {
	want, err := RenderMCPConfigJSON()
	if err != nil {
		return StateInvalid
	}
	return classifyJSONBytes(data, want, priorMCPConfigs)
}

func classifyJSONBytes(data, current []byte, priors [][]byte) FileState {
	if data == nil {
		return StateMissing
	}
	var gotVal any
	if err := json.Unmarshal(data, &gotVal); err != nil {
		return StateInvalid
	}
	var wantVal any
	if err := json.Unmarshal(current, &wantVal); err != nil {
		return StateInvalid
	}
	if reflect.DeepEqual(gotVal, wantVal) {
		return StateCurrent
	}
	for _, prior := range priors {
		var priorVal any
		if err := json.Unmarshal(prior, &priorVal); err != nil {
			continue
		}
		if reflect.DeepEqual(gotVal, priorVal) {
			return StateStale
		}
	}
	return StateModified
}

// AggregateStatus computes the overall plugin status from the two managed
// file states.
func AggregateStatus(pluginState, mcpState FileState) PluginStatus {
	if pluginState == StateInvalid || mcpState == StateInvalid {
		return StatusInvalid
	}
	if pluginState == StateModified || mcpState == StateModified {
		return StatusModified
	}
	if pluginState == StateCurrent && mcpState == StateCurrent {
		return StatusReady
	}
	if pluginState == StateMissing && mcpState == StateMissing {
		return StatusMissing
	}
	return StatusOutdated
}

type confinedPaths struct {
	canonicalRoot   string
	agentsDir       string
	pluginsDir      string
	pluginDir       string
	pluginFile      string
	mcpFile         string
	pluginDirExists bool
	pluginDirNotDir bool
}

func confinePluginPaths(projectRoot string) (confinedPaths, error) {
	if strings.TrimSpace(projectRoot) == "" {
		return confinedPaths{}, errors.New("project root is required")
	}
	canonicalRoot, err := pathutil.ResolveAbsolute(projectRoot)
	if err != nil {
		return confinedPaths{}, fmt.Errorf("resolve project root: %w", err)
	}
	rootInfo, err := os.Stat(canonicalRoot)
	if err != nil {
		return confinedPaths{}, fmt.Errorf("stat project root: %w", err)
	}
	if !rootInfo.IsDir() {
		return confinedPaths{}, fmt.Errorf("project root %q is not a directory", canonicalRoot)
	}

	paths := confinedPaths{
		canonicalRoot: canonicalRoot,
		agentsDir:     filepath.Join(canonicalRoot, ".agents"),
	}
	paths.pluginsDir = filepath.Join(paths.agentsDir, "plugins")
	paths.pluginDir = filepath.Join(paths.pluginsDir, PluginName)
	paths.pluginFile = filepath.Join(paths.pluginDir, PluginFileName)
	paths.mcpFile = filepath.Join(paths.pluginDir, MCPConfigFileName)

	for _, dirPath := range []string{paths.agentsDir, paths.pluginsDir} {
		exists, err := checkConfinedComponent(canonicalRoot, dirPath)
		if err != nil {
			return confinedPaths{}, err
		}
		if !exists {
			return paths, nil
		}
		info, err := os.Stat(dirPath)
		if err != nil {
			return confinedPaths{}, fmt.Errorf("stat %s: %w", dirPath, err)
		}
		if !info.IsDir() {
			return confinedPaths{}, fmt.Errorf("%s exists and is not a directory", dirPath)
		}
	}

	pluginDirExists, err := checkConfinedComponent(canonicalRoot, paths.pluginDir)
	if err != nil {
		return confinedPaths{}, err
	}
	if !pluginDirExists {
		return paths, nil
	}
	paths.pluginDirExists = true

	linfo, err := os.Lstat(paths.pluginDir)
	if err != nil {
		return confinedPaths{}, fmt.Errorf("lstat %s: %w", paths.pluginDir, err)
	}
	if !linfo.IsDir() {
		paths.pluginDirNotDir = true
		return paths, nil
	}

	for _, filePath := range []string{paths.pluginFile, paths.mcpFile} {
		if _, err := checkConfinedComponent(canonicalRoot, filePath); err != nil {
			return confinedPaths{}, err
		}
	}
	return paths, nil
}

func checkConfinedComponent(canonicalRoot, target string) (bool, error) {
	info, err := os.Lstat(target)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("lstat %s: %w", target, err)
	}
	if info.Mode()&os.ModeSymlink == 0 {
		return true, nil
	}
	resolved, err := pathutil.ResolveAbsolute(target)
	if err != nil {
		return false, fmt.Errorf("resolve symlink %s: %w", target, err)
	}
	within, err := isWithinRoot(canonicalRoot, resolved)
	if err != nil {
		return false, err
	}
	if !within {
		return false, fmt.Errorf("path %s resolves outside project root %s", target, canonicalRoot)
	}
	return true, nil
}

func isWithinRoot(canonicalRoot, candidate string) (bool, error) {
	rootKey, err := pathutil.LocalComparisonKey(canonicalRoot)
	if err != nil {
		return false, err
	}
	candKey, err := pathutil.LocalComparisonKey(candidate)
	if err != nil {
		return false, err
	}
	rel, err := filepath.Rel(rootKey, candKey)
	if err != nil {
		return false, nil
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)), nil
}

type fileInspection struct {
	state     FileState
	raw       []byte
	isDir     bool
	isSymlink bool
}

func inspectManagedFile(path string, classify func([]byte) FileState) (fileInspection, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return fileInspection{state: StateMissing}, nil
	}
	if err != nil {
		return fileInspection{}, fmt.Errorf("lstat %s: %w", path, err)
	}
	if info.IsDir() {
		return fileInspection{state: StateInvalid, isDir: true}, nil
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return fileInspection{state: StateInvalid, isSymlink: true}, nil
	}
	if !info.Mode().IsRegular() {
		return fileInspection{state: StateInvalid}, nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return fileInspection{}, fmt.Errorf("read %s: %w", path, err)
	}
	if raw == nil {
		raw = []byte{}
	}
	return fileInspection{
		state: classify(raw),
		raw:   raw,
	}, nil
}

func findSiblingNameCollision(canonicalRoot, pluginsDir string) (string, error) {
	entries, err := os.ReadDir(pluginsDir)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("read %s: %w", pluginsDir, err)
	}
	for _, entry := range entries {
		if entry.Name() == PluginName {
			continue
		}
		siblingDir := filepath.Join(pluginsDir, entry.Name())
		ok, err := checkConfinedComponent(canonicalRoot, siblingDir)
		if err != nil || !ok {
			continue
		}
		dirInfo, err := os.Stat(siblingDir)
		if err != nil || !dirInfo.IsDir() {
			continue
		}
		manifestPath := filepath.Join(siblingDir, PluginFileName)
		ok, err = checkConfinedComponent(canonicalRoot, manifestPath)
		if err != nil || !ok {
			continue
		}
		info, err := os.Lstat(manifestPath)
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		data, err := os.ReadFile(manifestPath)
		if err != nil {
			continue
		}
		var parsed struct {
			Name string `json:"name"`
		}
		if err := json.Unmarshal(data, &parsed); err != nil {
			continue
		}
		if strings.TrimSpace(parsed.Name) == PluginName {
			return siblingDir, nil
		}
	}
	return "", nil
}

// Check inspects the project-scoped Antigravity plugin without mutating the
// filesystem.
func Check(projectRoot string) (Report, error) {
	paths, err := confinePluginPaths(projectRoot)
	if err != nil {
		return Report{}, err
	}
	collisionDir, err := findSiblingNameCollision(paths.canonicalRoot, paths.pluginsDir)
	if err != nil {
		return Report{}, err
	}

	report := Report{
		Action:        "check",
		ProjectRoot:   paths.canonicalRoot,
		PluginDir:     paths.pluginDir,
		SchemaVersion: SchemaVersion,
		CollisionDir:  collisionDir,
	}

	if paths.pluginDirNotDir {
		report.Status = StatusInvalid
		report.Files = []FileReport{
			{Name: PluginFileName, State: StateInvalid},
			{Name: MCPConfigFileName, State: StateInvalid},
		}
		return report, nil
	}

	pluginIns, err := inspectManagedFile(paths.pluginFile, ClassifyPluginFile)
	if err != nil {
		return Report{}, err
	}
	mcpIns, err := inspectManagedFile(paths.mcpFile, ClassifyMCPConfigFile)
	if err != nil {
		return Report{}, err
	}

	report.Status = AggregateStatus(pluginIns.state, mcpIns.state)
	report.Files = []FileReport{
		{Name: PluginFileName, State: pluginIns.state},
		{Name: MCPConfigFileName, State: mcpIns.state},
	}
	return report, nil
}

// Install renders and atomically writes plugin.json and mcp_config.json under
// <projectRoot>/.agents/plugins/agentsview-traces/. Unless force is true, it
// refuses with *ConflictError before writing either file if any managed file
// is modified or invalid, or if a sibling plugin declares the same name.
func Install(projectRoot string, force bool) (Report, error) {
	paths, err := confinePluginPaths(projectRoot)
	if err != nil {
		return Report{}, err
	}
	if paths.pluginDirNotDir {
		return Report{}, fmt.Errorf("%s exists and is not a directory", paths.pluginDir)
	}

	collisionDir, err := findSiblingNameCollision(paths.canonicalRoot, paths.pluginsDir)
	if err != nil {
		return Report{}, err
	}
	if collisionDir != "" && !force {
		return Report{}, &ConflictError{
			Path:   collisionDir,
			Reason: fmt.Sprintf("sibling plugin already declares name %q", PluginName),
		}
	}

	pluginIns, err := inspectManagedFile(paths.pluginFile, ClassifyPluginFile)
	if err != nil {
		return Report{}, err
	}
	mcpIns, err := inspectManagedFile(paths.mcpFile, ClassifyMCPConfigFile)
	if err != nil {
		return Report{}, err
	}

	if pluginIns.isDir {
		return Report{}, fmt.Errorf("%s exists and is a directory", paths.pluginFile)
	}
	if mcpIns.isDir {
		return Report{}, fmt.Errorf("%s exists and is a directory", paths.mcpFile)
	}

	if !force {
		if pluginIns.state == StateModified || pluginIns.state == StateInvalid {
			return Report{}, &ConflictError{
				Path:   paths.pluginFile,
				Reason: fmt.Sprintf("existing file is %s", pluginIns.state),
			}
		}
		if mcpIns.state == StateModified || mcpIns.state == StateInvalid {
			return Report{}, &ConflictError{
				Path:   paths.mcpFile,
				Reason: fmt.Sprintf("existing file is %s", mcpIns.state),
			}
		}
	}

	wantPlugin, err := RenderPluginJSON()
	if err != nil {
		return Report{}, err
	}
	wantMCP, err := RenderMCPConfigJSON()
	if err != nil {
		return Report{}, err
	}

	writePlugin, pluginAction := planInstallFile(pluginIns, wantPlugin, force)
	writeMCP, mcpAction := planInstallFile(mcpIns, wantMCP, force)

	if writePlugin || writeMCP {
		if err := os.MkdirAll(paths.pluginDir, 0o755); err != nil {
			return Report{}, fmt.Errorf("create %s: %w", paths.pluginDir, err)
		}
	}
	if writePlugin {
		if err := writeManagedFile(paths.pluginFile, wantPlugin, pluginIns.isSymlink); err != nil {
			return Report{}, err
		}
	}
	if writeMCP {
		if err := writeManagedFile(paths.mcpFile, wantMCP, mcpIns.isSymlink); err != nil {
			return Report{}, err
		}
	}

	return Report{
		Action:        "install",
		Status:        StatusReady,
		ProjectRoot:   paths.canonicalRoot,
		PluginDir:     paths.pluginDir,
		SchemaVersion: SchemaVersion,
		Changed:       writePlugin || writeMCP,
		CollisionDir:  collisionDir,
		Files: []FileReport{
			{Name: PluginFileName, State: StateCurrent, Action: pluginAction},
			{Name: MCPConfigFileName, State: StateCurrent, Action: mcpAction},
		},
	}, nil
}

func writeManagedFile(path string, data []byte, replaceSymlink bool) error {
	if replaceSymlink {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("remove symlink %s: %w", path, err)
		}
	}
	if err := atomicfile.WriteFile(path, data, atomicfile.WithPerm(0o644)); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}

func planInstallFile(ins fileInspection, want []byte, force bool) (write bool, action string) {
	switch ins.state {
	case StateMissing:
		return true, "created"
	case StateStale:
		return true, "updated"
	case StateCurrent:
		if force && !bytes.Equal(ins.raw, want) {
			return true, "updated"
		}
		return false, "unchanged"
	default:
		// Reachable only with force=true for StateModified/StateInvalid.
		return true, "updated"
	}
}

// Remove deletes the project-scoped plugin directory when absent of user edits
// or unexpected entries (or unconditionally when force is true), leaving
// .agents/plugins/ and .agents/ intact.
func Remove(projectRoot string, force bool) (Report, error) {
	paths, err := confinePluginPaths(projectRoot)
	if err != nil {
		return Report{}, err
	}

	if !paths.pluginDirExists {
		return Report{
			Action:        "remove",
			Status:        StatusMissing,
			ProjectRoot:   paths.canonicalRoot,
			PluginDir:     paths.pluginDir,
			SchemaVersion: SchemaVersion,
			Changed:       false,
			Files: []FileReport{
				{Name: PluginFileName, State: StateMissing, Action: "absent"},
				{Name: MCPConfigFileName, State: StateMissing, Action: "absent"},
			},
		}, nil
	}

	if paths.pluginDirNotDir {
		if !force {
			return Report{}, &ConflictError{
				Path:   paths.pluginDir,
				Reason: "plugin path is not a directory",
			}
		}
		if err := os.Remove(paths.pluginDir); err != nil {
			return Report{}, fmt.Errorf("remove %s: %w", paths.pluginDir, err)
		}
		return Report{
			Action:        "remove",
			Status:        StatusMissing,
			ProjectRoot:   paths.canonicalRoot,
			PluginDir:     paths.pluginDir,
			SchemaVersion: SchemaVersion,
			Changed:       true,
			Files: []FileReport{
				{Name: PluginFileName, State: StateMissing, Action: "absent"},
				{Name: MCPConfigFileName, State: StateMissing, Action: "absent"},
			},
		}, nil
	}

	pluginIns, err := inspectManagedFile(paths.pluginFile, ClassifyPluginFile)
	if err != nil {
		return Report{}, err
	}
	mcpIns, err := inspectManagedFile(paths.mcpFile, ClassifyMCPConfigFile)
	if err != nil {
		return Report{}, err
	}

	entries, err := os.ReadDir(paths.pluginDir)
	if err != nil {
		return Report{}, fmt.Errorf("read %s: %w", paths.pluginDir, err)
	}
	var extra []string
	for _, entry := range entries {
		name := entry.Name()
		if name != PluginFileName && name != MCPConfigFileName {
			extra = append(extra, name)
		}
	}

	if !force {
		if pluginIns.state == StateModified || pluginIns.state == StateInvalid {
			return Report{}, &ConflictError{
				Path:   paths.pluginFile,
				Reason: fmt.Sprintf("existing file is %s", pluginIns.state),
			}
		}
		if mcpIns.state == StateModified || mcpIns.state == StateInvalid {
			return Report{}, &ConflictError{
				Path:   paths.mcpFile,
				Reason: fmt.Sprintf("existing file is %s", mcpIns.state),
			}
		}
		if len(extra) > 0 {
			return Report{}, &ConflictError{
				Path:   filepath.Join(paths.pluginDir, extra[0]),
				Reason: "unexpected entry in plugin directory",
			}
		}
	}

	if force {
		if err := os.RemoveAll(paths.pluginDir); err != nil {
			return Report{}, fmt.Errorf("remove %s: %w", paths.pluginDir, err)
		}
	} else {
		if pluginIns.state != StateMissing {
			if err := os.Remove(paths.pluginFile); err != nil {
				return Report{}, fmt.Errorf("remove %s: %w", paths.pluginFile, err)
			}
		}
		if mcpIns.state != StateMissing {
			if err := os.Remove(paths.mcpFile); err != nil {
				return Report{}, fmt.Errorf("remove %s: %w", paths.mcpFile, err)
			}
		}
		if err := os.Remove(paths.pluginDir); err != nil {
			return Report{}, fmt.Errorf("remove %s: %w", paths.pluginDir, err)
		}
	}

	return Report{
		Action:        "remove",
		Status:        StatusMissing,
		ProjectRoot:   paths.canonicalRoot,
		PluginDir:     paths.pluginDir,
		SchemaVersion: SchemaVersion,
		Changed:       true,
		Files: []FileReport{
			{Name: PluginFileName, State: StateMissing, Action: removeAction(pluginIns.state)},
			{Name: MCPConfigFileName, State: StateMissing, Action: removeAction(mcpIns.state)},
		},
	}, nil
}

func removeAction(prev FileState) string {
	if prev == StateMissing {
		return "absent"
	}
	return "removed"
}

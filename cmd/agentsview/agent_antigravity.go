package main

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"go.kenn.io/agentsview/internal/antigravityplugin"
)

const antigravityRuntimeServerName = antigravityplugin.PluginName + "_" + antigravityplugin.ServerName

type antigravityWarning struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type antigravityCLIReport struct {
	antigravityplugin.Report
	Warnings []antigravityWarning `json:"warnings"`
}

type antigravityEnv struct {
	lookPath   func(string) (string, error)
	runningExe func() (string, error)
	getenv     func(string) string
}

var defaultAntigravityEnv = antigravityEnv{
	lookPath:   exec.LookPath,
	runningExe: os.Executable,
	getenv:     os.Getenv,
}

func newAgentAntigravityCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "antigravity",
		Short: "Manage project-scoped Antigravity trace-review plugins",
		Long: "Install, check, or remove a config-only Antigravity workspace plugin under " +
			"<project>/.agents/plugins/agentsview-traces/ so Antigravity connects to the full " +
			"`agentsview mcp` server inside opted-in repositories without modifying ~/.gemini/config/.\n\n" +
			"Note: `agentsview mcp` provides read-only access to your entire local archive across " +
			"all repositories, not only the current project.",
		Example: "  agentsview agent antigravity install\n" +
			"  agentsview agent antigravity check --json\n" +
			"  agentsview agent antigravity remove",
	}
	cmd.AddCommand(
		newAgentAntigravityInstallCommand(),
		newAgentAntigravityCheckCommand(),
		newAgentAntigravityRemoveCommand(),
	)
	return cmd
}

func newAgentAntigravityInstallCommand() *cobra.Command {
	var (
		dir   string
		force bool
	)
	cmd := &cobra.Command{
		Use:   "install",
		Short: "Install or update the project-scoped Antigravity plugin",
		Long: "Write plugin.json and mcp_config.json into <project>/.agents/plugins/agentsview-traces/ " +
			"to expose the full-profile `agentsview mcp` server inside the project.\n\n" +
			"Refuses to overwrite manually edited or conflicting files unless --force is passed. " +
			"Note that `agentsview mcp` exposes read-only queries across your full local archive " +
			"(all archived repositories), not just this project.",
		Args:         cobra.NoArgs,
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runAgentAntigravityInstall(cmd, dir, force, defaultAntigravityEnv)
		},
	}
	flags := cmd.Flags()
	flags.StringVar(&dir, "dir", "", "Target project root directory (defaults to current git repository root)")
	flags.BoolVar(&force, "force", false, "Overwrite modified, invalid, or colliding plugin files")
	registerFormatFlags(flags)
	return cmd
}

func newAgentAntigravityCheckCommand() *cobra.Command {
	var dir string
	cmd := &cobra.Command{
		Use:   "check",
		Short: "Inspect the project-scoped Antigravity plugin without making changes",
		Long: "Check the state of <project>/.agents/plugins/agentsview-traces/, sibling plugin " +
			"name collisions, and local runtime warnings without modifying any files, " +
			"config.toml, or daemon state.",
		Args:         cobra.NoArgs,
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runAgentAntigravityCheck(cmd, dir, defaultAntigravityEnv)
		},
	}
	flags := cmd.Flags()
	flags.StringVar(&dir, "dir", "", "Target project root directory (defaults to current git repository root)")
	registerFormatFlags(flags)
	return cmd
}

func newAgentAntigravityRemoveCommand() *cobra.Command {
	var (
		dir   string
		force bool
	)
	cmd := &cobra.Command{
		Use:   "remove",
		Short: "Remove the project-scoped Antigravity plugin",
		Long: "Remove <project>/.agents/plugins/agentsview-traces/ while leaving .agents/plugins/, " +
			".agents/, and ~/.gemini/config/ untouched. Refuses to delete edited files or " +
			"unexpected directory entries unless --force is passed.",
		Args:         cobra.NoArgs,
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runAgentAntigravityRemove(cmd, dir, force)
		},
	}
	flags := cmd.Flags()
	flags.StringVar(&dir, "dir", "", "Target project root directory (defaults to current git repository root)")
	flags.BoolVar(&force, "force", false, "Remove even if plugin files were modified or extra entries exist")
	registerFormatFlags(flags)
	return cmd
}

func runAgentAntigravityInstall(cmd *cobra.Command, dir string, force bool, env antigravityEnv) error {
	projectRoot, err := resolveAntigravityProjectRoot(cmd.Context(), dir)
	if err != nil {
		return err
	}
	report, err := antigravityplugin.Install(projectRoot, force)
	if err != nil {
		return mapAntigravityConflictError(err, "install")
	}
	out := antigravityCLIReport{
		Report:   report,
		Warnings: collectAntigravityWarnings(report.ProjectRoot, env),
	}
	return writeAntigravityOutput(cmd, out)
}

func runAgentAntigravityCheck(cmd *cobra.Command, dir string, env antigravityEnv) error {
	projectRoot, err := resolveAntigravityProjectRoot(cmd.Context(), dir)
	if err != nil {
		return err
	}
	report, err := antigravityplugin.Check(projectRoot)
	if err != nil {
		return err
	}
	out := antigravityCLIReport{
		Report:   report,
		Warnings: collectAntigravityWarnings(report.ProjectRoot, env),
	}
	if err := writeAntigravityOutput(cmd, out); err != nil {
		return err
	}
	if report.Status != antigravityplugin.StatusReady || report.CollisionDir != "" {
		return withSilentExitCode(errors.New("antigravity plugin check failed"), 1)
	}
	return nil
}

func runAgentAntigravityRemove(cmd *cobra.Command, dir string, force bool) error {
	projectRoot, err := resolveAntigravityProjectRoot(cmd.Context(), dir)
	if err != nil {
		return err
	}
	report, err := antigravityplugin.Remove(projectRoot, force)
	if err != nil {
		return mapAntigravityConflictError(err, "remove")
	}
	out := antigravityCLIReport{
		Report:   report,
		Warnings: []antigravityWarning{},
	}
	return writeAntigravityOutput(cmd, out)
}

func mapAntigravityConflictError(err error, action string) error {
	conflict, ok := errors.AsType[*antigravityplugin.ConflictError](err)
	if !ok {
		return err
	}
	hint := fmt.Sprintf("inspect %s or rerun `agentsview agent antigravity %s --force`", conflict.Path, action)
	return withCLIHint(err, hint)
}

func resolveAntigravityProjectRoot(ctx context.Context, dirFlag string) (string, error) {
	if strings.TrimSpace(dirFlag) != "" {
		absDir, err := filepath.Abs(dirFlag)
		if err != nil {
			return "", cliValidationError(err, "pass an existing directory to --dir <path>")
		}
		info, err := os.Stat(absDir)
		if err != nil {
			return "", cliValidationError(
				fmt.Errorf("resolve --dir %q: %w", dirFlag, err),
				"pass an existing directory to --dir <path>",
			)
		}
		if !info.IsDir() {
			return "", cliValidationError(
				fmt.Errorf("--dir %q is not a directory", dirFlag),
				"pass an existing directory to --dir <path>",
			)
		}
		return absDir, nil
	}

	cwd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("resolve working directory: %w", err)
	}
	root, err := gitRootDir(ctx, cwd)
	if err != nil || root == "" {
		return "", cliValidationError(
			errors.New("not inside a git repository"),
			"run inside a git repository or pass --dir <path>",
		)
	}
	return root, nil
}

func collectAntigravityWarnings(projectRoot string, env antigravityEnv) []antigravityWarning {
	if env.lookPath == nil {
		env.lookPath = exec.LookPath
	}
	if env.runningExe == nil {
		env.runningExe = os.Executable
	}
	if env.getenv == nil {
		env.getenv = os.Getenv
	}

	warnings := make([]antigravityWarning, 0)

	found, lookErr := env.lookPath("agentsview")
	if lookErr != nil {
		warnings = append(warnings, antigravityWarning{
			Code: "path_missing",
			Message: "agentsview is not on PATH; GUI-launched Antigravity (especially on macOS) " +
				"may inherit a minimal PATH and fail to start the MCP server",
		})
	} else if self, selfErr := env.runningExe(); selfErr == nil {
		if absSelf, absErr := filepath.Abs(self); absErr == nil {
			self = absSelf
		}
		if !sameFile(found, self) {
			warnings = append(warnings, antigravityWarning{
				Code: "path_mismatch",
				Message: fmt.Sprintf(
					"PATH resolves agentsview to %s instead of %s; GUI-launched Antigravity may start a different binary",
					found, self,
				),
			})
		}
	}

	if strings.TrimSpace(env.getenv("AGENTSVIEW_MEMORY_SERVER")) != "" ||
		strings.TrimSpace(env.getenv("AGENTSVIEW_MEMORY_PG")) != "" {
		warnings = append(warnings, antigravityWarning{
			Code: "memory_env_split_brain",
			Message: fmt.Sprintf(
				"AGENTSVIEW_MEMORY_SERVER or AGENTSVIEW_MEMORY_PG is set; those targets apply only to "+
					"the global --profile memory server (%s), while the workspace full-profile server "+
					"(%s) runs concurrently and queries the local daemon/SQLite archive",
				antigravityplugin.ServerName,
				antigravityRuntimeServerName,
			),
		})
	}

	if strings.TrimSpace(env.getenv("AGENTSVIEW_NO_DAEMON")) == "1" {
		warnings = append(warnings, antigravityWarning{
			Code: "daemon_auto_start_disabled",
			Message: "AGENTSVIEW_NO_DAEMON=1 is set; agentsview mcp requires a running daemon and will " +
				"fail unless `agentsview serve` or `agentsview daemon start` is running",
		})
	}

	pluginsJSON := filepath.Join(projectRoot, ".agents", "plugins.json")
	if _, err := os.Lstat(pluginsJSON); err == nil {
		warnings = append(warnings, antigravityWarning{
			Code:    "plugins_json_present",
			Message: pluginsJSON + " is present; verify that Antigravity directory discovery under .agents/plugins/ remains active",
		})
	}

	return warnings
}

func writeAntigravityOutput(cmd *cobra.Command, out antigravityCLIReport) error {
	if outputFormat(cmd) == "json" {
		return json.MarshalEncode(
			jsontext.NewEncoder(cmd.OutOrStdout(), jsontext.WithIndent("  ")),
			out,
		)
	}
	return writeAntigravityHuman(cmd.OutOrStdout(), out)
}

func writeAntigravityHuman(w io.Writer, out antigravityCLIReport) error {
	switch out.Action {
	case "install":
		for _, f := range out.Files {
			path := filepath.Join(out.PluginDir, f.Name)
			if _, err := fmt.Fprintf(w, "%s %s\n",
				sanitizeTerminal(f.Action),
				sanitizeTerminal(path),
			); err != nil {
				return err
			}
		}
	case "check":
		if _, err := fmt.Fprintf(w, "status: %s (%s)\n",
			sanitizeTerminal(string(out.Status)),
			sanitizeTerminal(out.PluginDir),
		); err != nil {
			return err
		}
		for _, f := range out.Files {
			if _, err := fmt.Fprintf(w, "  %s: %s\n",
				sanitizeTerminal(f.Name),
				sanitizeTerminal(string(f.State)),
			); err != nil {
				return err
			}
		}
	case "remove":
		if !out.Changed {
			if _, err := fmt.Fprintf(w, "already absent: %s\n",
				sanitizeTerminal(out.PluginDir),
			); err != nil {
				return err
			}
		} else {
			if _, err := fmt.Fprintf(w, "removed %s\n",
				sanitizeTerminal(out.PluginDir),
			); err != nil {
				return err
			}
			for _, f := range out.Files {
				if f.Action == "removed" {
					if _, err := fmt.Fprintf(w, "  removed %s\n",
						sanitizeTerminal(f.Name),
					); err != nil {
						return err
					}
				}
			}
		}
	}

	if out.CollisionDir != "" {
		if _, err := fmt.Fprintf(w, "warning [collision]: sibling plugin %s also declares %q\n",
			sanitizeTerminal(out.CollisionDir),
			antigravityplugin.PluginName,
		); err != nil {
			return err
		}
	}
	for _, warn := range out.Warnings {
		if _, err := fmt.Fprintf(w, "warning [%s]: %s\n",
			sanitizeTerminal(warn.Code),
			sanitizeTerminal(warn.Message),
		); err != nil {
			return err
		}
	}
	if out.Action == "install" {
		if _, err := fmt.Fprintf(w, "Next: reload or reopen the project in Antigravity to activate the full-profile %s MCP server.\n", antigravityRuntimeServerName); err != nil {
			return err
		}
	}
	return nil
}

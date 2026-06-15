package main

import (
	"fmt"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/drakeafk/repolm/pkg/app"
	"github.com/drakeafk/repolm/pkg/config"
	"github.com/drakeafk/repolm/pkg/scanner"
	"github.com/drakeafk/repolm/pkg/tui"
	"github.com/spf13/cobra"
)

type flagValues struct {
	output                string
	mode                  string
	configPath            string
	include               []string
	exclude               []string
	pin                   []string
	deprioritize          []string
	maxFileBytes          int64
	maxTokens             int64
	interactive           bool
	dryRun                bool
	json                  bool
	allowSecret           []string
	unsafeAllowAllSecrets bool
	safety                string
}

func newRootCmd() *cobra.Command {
	var rootFlags flagValues
	rootCmd := &cobra.Command{
		Use:   "repolm [path]",
		Short: "Generate LLM-ready repository context",
		Long:  "repoLM scans a repository locally and writes a deterministic Markdown context capsule for LLM workflows.",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runGenerate(cmd, args, rootFlags, false)
		},
	}
	addSharedFlags(rootCmd, &rootFlags, false)

	rootCmd.AddCommand(newGenerateCmd())
	rootCmd.AddCommand(newSelectCmd())
	rootCmd.AddCommand(newInspectCmd())
	rootCmd.AddCommand(newInitCmd())
	return rootCmd
}

func newGenerateCmd() *cobra.Command {
	var flags flagValues
	cmd := &cobra.Command{
		Use:   "generate [path]",
		Short: "Generate project.context.md without opening the selector by default",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runGenerate(cmd, args, flags, false)
		},
	}
	addSharedFlags(cmd, &flags, false)
	return cmd
}

func newSelectCmd() *cobra.Command {
	var flags flagValues
	cmd := &cobra.Command{
		Use:   "select [path]",
		Short: "Open the interactive selector, then generate context",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runGenerate(cmd, args, flags, true)
		},
	}
	addSharedFlags(cmd, &flags, true)
	return cmd
}

func newInspectCmd() *cobra.Command {
	var flags flagValues
	cmd := &cobra.Command{
		Use:   "inspect [path]",
		Short: "Show the scan plan without writing a context file",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			opts, err := buildOptions(cmd, args, flags, false)
			if err != nil {
				return err
			}
			opts.DryRun = true
			result, err := app.BuildPlan(opts)
			if err != nil {
				return err
			}
			if err := app.Finalize(opts, result); err != nil {
				return err
			}
			return printResult(result, opts.JSON)
		},
	}
	addSharedFlags(cmd, &flags, false)
	return cmd
}

func newInitCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "init [path]",
		Short: "Create a .repolm.yaml config file",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			root, err := resolveRoot(args)
			if err != nil {
				return err
			}
			path := filepath.Join(root, config.DefaultConfigName)
			if _, err := os.Stat(path); err == nil {
				return fmt.Errorf("%s already exists", path)
			} else if !os.IsNotExist(err) {
				return err
			}
			if err := os.WriteFile(path, []byte(config.DefaultYAML()), 0644); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "created %s\n", path)
			return nil
		},
	}
}

func addSharedFlags(cmd *cobra.Command, flags *flagValues, interactiveDefault bool) {
	flags.output = config.DefaultOutput
	flags.mode = config.DefaultMode
	flags.maxFileBytes = config.DefaultMaxFileBytes
	flags.safety = config.DefaultSafetyMode
	flags.interactive = interactiveDefault

	cmd.Flags().StringVarP(&flags.output, "output", "o", flags.output, "output Markdown path")
	cmd.Flags().StringVar(&flags.mode, "mode", flags.mode, "render mode: auto, full, or delta")
	cmd.Flags().StringVar(&flags.configPath, "config", "", "config path (defaults to .repolm.yaml when present)")
	cmd.Flags().StringArrayVar(&flags.include, "include", nil, "include glob; repeatable")
	cmd.Flags().StringArrayVar(&flags.exclude, "exclude", nil, "exclude glob; repeatable")
	cmd.Flags().StringArrayVar(&flags.pin, "pin", nil, "pin glob ahead of token-budget trimming; repeatable")
	cmd.Flags().StringArrayVar(&flags.deprioritize, "deprioritize", nil, "deprioritize glob for token-budget trimming; repeatable")
	cmd.Flags().Int64Var(&flags.maxFileBytes, "max-file-bytes", flags.maxFileBytes, "maximum bytes per file; 0 disables")
	cmd.Flags().Int64Var(&flags.maxTokens, "max-tokens", 0, "maximum estimated tokens; 0 disables")
	cmd.Flags().BoolVar(&flags.interactive, "interactive", interactiveDefault, "open selector before writing")
	cmd.Flags().BoolVar(&flags.dryRun, "dry-run", false, "print the plan without writing")
	cmd.Flags().BoolVar(&flags.json, "json", false, "print machine-readable JSON")
	cmd.Flags().StringArrayVar(&flags.allowSecret, "allow-secret", nil, "allow suspected secret glob; repeatable")
	cmd.Flags().BoolVar(&flags.unsafeAllowAllSecrets, "unsafe-allow-all-secrets", false, "include all suspected secrets")
	cmd.Flags().StringVar(&flags.safety, "safety", flags.safety, "secret handling: block, warn, or off")
}

func runGenerate(cmd *cobra.Command, args []string, flags flagValues, interactiveDefault bool) error {
	opts, err := buildOptions(cmd, args, flags, interactiveDefault)
	if err != nil {
		return err
	}

	if !opts.Interactive {
		result, err := app.Generate(opts)
		if err != nil {
			return err
		}
		return printResult(result, opts.JSON)
	}

	result, err := app.BuildPlan(opts)
	if err != nil {
		return err
	}
	model := tui.NewModel(filepath.Base(result.Root), result.Files, len(result.Omitted), len(result.SafetyFindings))
	finalModel, err := tea.NewProgram(model).Run()
	if err != nil {
		return err
	}

	model, ok := finalModel.(tui.Model)
	if !ok {
		return fmt.Errorf("unexpected TUI model %T", finalModel)
	}
	if !model.Exported || model.Canceled {
		fmt.Fprintln(cmd.OutOrStdout(), "canceled; no context file written")
		return nil
	}

	result.ApplySelection(model.Selected)
	if err := app.Finalize(opts, result); err != nil {
		return err
	}
	if opts.DryRun {
		return printResult(result, opts.JSON)
	}
	if err := app.WriteResult(opts, result); err != nil {
		return err
	}
	if err := app.SaveState(result); err != nil {
		return err
	}
	result.Wrote = true
	return printResult(result, opts.JSON)
}

func buildOptions(cmd *cobra.Command, args []string, flags flagValues, interactiveDefault bool) (app.Options, error) {
	root, err := resolveRoot(args)
	if err != nil {
		return app.Options{}, err
	}

	opts := app.DefaultOptions(root)
	opts.Interactive = interactiveDefault

	configPath := filepath.Join(root, config.DefaultConfigName)
	explicitConfig := cmd.Flags().Changed("config")
	if explicitConfig {
		configPath = flags.configPath
		if !filepath.IsAbs(configPath) {
			configPath = filepath.Join(root, configPath)
		}
	}

	if cfg, err := config.Load(configPath); err == nil {
		opts.ConfigPath = configPath
		app.ApplyConfig(&opts, cfg)
	} else if explicitConfig || !config.IsNotExist(err) {
		return app.Options{}, err
	}

	if cmd.Flags().Changed("output") {
		opts.Output = flags.output
	}
	if cmd.Flags().Changed("mode") {
		opts.Mode = flags.mode
	}
	if cmd.Flags().Changed("include") {
		opts.Include = append([]string(nil), flags.include...)
	}
	if cmd.Flags().Changed("exclude") {
		opts.Exclude = append([]string(nil), flags.exclude...)
	}
	if cmd.Flags().Changed("pin") {
		opts.Pin = append([]string(nil), flags.pin...)
	}
	if cmd.Flags().Changed("deprioritize") {
		opts.Deprioritize = append([]string(nil), flags.deprioritize...)
	}
	if cmd.Flags().Changed("max-file-bytes") {
		opts.MaxFileBytes = flags.maxFileBytes
	}
	if cmd.Flags().Changed("max-tokens") {
		opts.MaxTokens = flags.maxTokens
	}
	if cmd.Flags().Changed("interactive") {
		opts.Interactive = flags.interactive
	}
	if cmd.Flags().Changed("dry-run") {
		opts.DryRun = flags.dryRun
	}
	if cmd.Flags().Changed("json") {
		opts.JSON = flags.json
	}
	if cmd.Flags().Changed("allow-secret") {
		opts.AllowSecret = append([]string(nil), flags.allowSecret...)
	}
	if cmd.Flags().Changed("unsafe-allow-all-secrets") {
		opts.UnsafeAllowAllSecrets = flags.unsafeAllowAllSecrets
	}
	if cmd.Flags().Changed("safety") {
		opts.SafetyMode = flags.safety
	}

	if err := app.ValidateOptions(opts); err != nil {
		return app.Options{}, err
	}
	return opts, nil
}

func resolveRoot(args []string) (string, error) {
	start := "."
	if len(args) > 0 {
		start = args[0]
	}
	abs, err := filepath.Abs(start)
	if err != nil {
		return "", err
	}
	return scanner.DetectRoot(abs)
}

func printResult(result *app.Result, asJSON bool) error {
	if asJSON {
		data, err := result.JSONBytes()
		if err != nil {
			return err
		}
		fmt.Println(string(data))
		return nil
	}
	fmt.Print(app.Summary(result))
	return nil
}

func main() {
	if err := newRootCmd().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/majade-software/passe-partout/internal/provider"
	"github.com/majade-software/passe-partout/internal/provider/proton"
	"github.com/spf13/cobra"
	"os"
)

func run(args []string) int {
	root := &cobra.Command{Use: "pp", Short: "Find credential references for agents", SilenceErrors: true, SilenceUsage: true}
	root.CompletionOptions.DisableDefaultCmd = true
	configCmd := &cobra.Command{Use: "config", Short: "Manage local provider configuration"}
	var providerName, vault, field string
	exitCode := 0
	set := &cobra.Command{Use: "set", Short: "Set the default Proton vault", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error {
		if providerName != "proton" || vault == "" {
			return errors.New("invalid configuration")
		}
		path, err := proton.ConfigPath()
		if err != nil {
			fmt.Fprintln(os.Stderr, "CONFIG_UNAVAILABLE")
			exitCode = 1
			return nil
		}
		if proton.SaveVault(path, vault) != nil {
			fmt.Fprintln(os.Stderr, "CONFIG_WRITE_FAILED")
			exitCode = 1
		}
		return nil
	}}
	set.Flags().StringVarP(&providerName, "provider", "p", "", "Provider to configure (proton)")
	set.Flags().StringVar(&vault, "vault", "", "Default vault name")
	set.MarkFlagRequired("provider")
	set.MarkFlagRequired("vault")
	find := &cobra.Command{Use: "find QUERY", Short: "Search for exact credential references", Run: func(cmd *cobra.Command, args []string) {
		r := provider.Result{Refs: []string{}}
		switch {
		case len(args) != 1 || args[0] == "" || (cmd.Flags().Changed("field") && field == ""):
			r.Errors = []provider.Issue{{Code: "INVALID_ARGUMENT"}}
		case cmd.Flags().Changed("provider") && providerName != "proton":
			r.Errors = []provider.Issue{{Code: "PROVIDER_NOT_CONFIGURED"}}
		default:
			path, err := proton.ConfigPath()
			if err != nil {
				r.Errors = []provider.Issue{{Code: "CONFIG_UNAVAILABLE"}}
			} else {
				var finder provider.Finder = proton.Finder{ConfigPath: path}
				r = finder.Find(cmd.Context(), args[0], field)
			}
		}
		if json.NewEncoder(os.Stdout).Encode(r) != nil || len(r.Errors) > 0 {
			exitCode = 1
		}
	}}
	find.Flags().StringVarP(&providerName, "provider", "p", "", "Restrict search to this provider")
	find.Flags().StringVar(&field, "field", "", "Exact field name to reference")
	configCmd.AddCommand(set)
	root.AddCommand(configCmd, find, runCommand(&exitCode))
	root.SetArgs(args)
	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "INVALID_ARGUMENT")
		return 1
	}
	return exitCode
}

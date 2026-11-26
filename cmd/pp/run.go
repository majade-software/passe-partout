package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"

	"github.com/majade-software/passe-partout/internal/provider/proton"
	"github.com/spf13/cobra"
)

var envName = regexp.MustCompile(`^[A-Za-z_][A-Za-z_0-9]*$`)

func runCommand(exitCode *int) *cobra.Command {
	var bindings []string
	cmd := &cobra.Command{Use: "run --env NAME=REFERENCE -- COMMAND [ARG...]", Short: "Run a trusted command with selected Proton credentials"}
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		if cmd.ArgsLenAtDash() != 0 || len(args) == 0 || len(bindings) == 0 {
			return errors.New("invalid invocation")
		}
		names := make(map[string]bool)
		for _, binding := range bindings {
			name, ref, _ := strings.Cut(binding, "=")
			if !envName.MatchString(name) || names[strings.ToUpper(name)] || !proton.ExactReference(ref) {
				return errors.New("invalid binding")
			}
			names[strings.ToUpper(name)] = true
		}
		child := exec.CommandContext(cmd.Context(), args[0], args[1:]...)
		child.Env = []string{}
		for _, entry := range os.Environ() {
			name, _, _ := strings.Cut(entry, "=")
			name = strings.ToUpper(name)
			if !names[name] && !strings.HasPrefix(name, "PROTON_PASS_") && !strings.HasPrefix(name, "SECRETOPS_") {
				child.Env = append(child.Env, entry)
			}
		}
		for _, binding := range bindings {
			name, ref, _ := strings.Cut(binding, "=")
			value, err := proton.Resolve(cmd.Context(), ref)
			if err != nil {
				fmt.Fprintln(os.Stderr, "proton:", err)
				*exitCode = 1
				return nil
			}
			child.Env = append(child.Env, name+"="+value)
		}
		// Nil output streams discard child diagnostics even before it exits.
		if err := child.Run(); err != nil {
			*exitCode = 1
			var status *exec.ExitError
			if errors.As(err, &status) && status.ExitCode() > 0 {
				*exitCode = status.ExitCode()
			}
			fmt.Fprintln(os.Stderr, "COMMAND_FAILED")
		}
		return nil
	}
	cmd.Flags().StringArrayVar(&bindings, "env", nil, "Bind a variable to an exact pass:// reference (repeatable)")
	return cmd
}

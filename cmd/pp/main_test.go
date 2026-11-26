package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"github.com/majade-software/passe-partout/internal/provider"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

func TestProtonDiscovery(t *testing.T) {
	dir := t.TempDir()
	suffix := ""
	if runtime.GOOS == "windows" {
		suffix = ".exe"
	}
	pp := filepath.Join(dir, "pp"+suffix)
	for name, src := range map[string]string{"pp": ".", "pass-cli": "./testdata/pass-cli", "consumer": "../../examples/credential-check"} {
		if out, err := exec.Command("go", "build", "-o", filepath.Join(dir, name+suffix), src).CombinedOutput(); err != nil {
			t.Fatalf("build %s: %v: %s", name, err, out)
		}
	}
	for _, key := range []string{"HOME", "XDG_CONFIG_HOME", "AppData", "PATH"} {
		t.Setenv(key, dir)
	}
	calls := filepath.Join(dir, "calls.jsonl")
	t.Setenv("PP_TEST_CALLS", calls)
	if out, err := exec.Command(pp, "config", "set", "-p", "proton", "--vault", "demo").CombinedOutput(); err != nil {
		t.Fatalf("configure: %v: %s", err, out)
	}
	if _, err := os.Stat(calls); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("configuration must not invoke the provider")
	}
	t.Run("run", func(t *testing.T) {
		t.Setenv("APP_KEY", "")
		t.Setenv("SECRETOPS_TOKEN", "inherited")
		t.Setenv("PROTON_PASS_PERSONAL_ACCESS_TOKEN", "inherited")
		consumer := filepath.Join(dir, "consumer"+suffix)
		for _, tc := range []struct {
			bindings   []string
			code       int
			diagnostic string
		}{
			{[]string{"APP_KEY=pass://demo/Stripe/api_key"}, 0, ""},
			{[]string{"OTHER=pass://demo/Stripe/api_key"}, 7, "COMMAND_FAILED"},
			{[]string{"APP_KEY=pass://demo/Stripe/api_key", "OTHER=pass://demo/Stripe/missing"}, 1, "proton: PROVIDER_UNAVAILABLE"},
			{[]string{"APP_KEY=synthetic-secret-canary"}, 1, "INVALID_ARGUMENT"},
		} {
			args := []string{"run"}
			for _, binding := range tc.bindings {
				args = append(args, "--env", binding)
			}
			cmd := exec.Command(pp, append(args, "--", consumer)...)
			out, _ := cmd.CombinedOutput()
			if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != tc.code || strings.TrimSpace(string(out)) != tc.diagnostic {
				t.Fatal("unexpected run status or unsanitized command output")
			}
		}
	})
	for _, tc := range []struct {
		name string
		args []string
		code int
		want provider.Result
	}{
		{"field required", []string{"stripe"}, 1, provider.Result{Refs: []string{}, Errors: []provider.Issue{{Provider: "proton", Code: "FIELD_REQUIRED", Item: "Stripe"}}}},
		{"explicit field", []string{"stripe", "--provider", "proton", "--field", "api_key"}, 0, provider.Result{Refs: []string{"pass://demo/Stripe/api_key"}}},
		{"no match", []string{"other"}, 0, provider.Result{Refs: []string{}}},
		{"malformed", []string{"stripe"}, 1, provider.Result{Refs: []string{}, Errors: []provider.Issue{{Provider: "proton", Code: "INVALID_PROVIDER_RESPONSE"}}}},
		{"locked", []string{"stripe"}, 1, provider.Result{Refs: []string{}, Errors: []provider.Issue{{Provider: "proton", Code: "AUTH_REQUIRED"}}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("PP_TEST_RESPONSE", tc.name)
			if err := os.WriteFile(calls, nil, 0600); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(pp, append([]string{"find"}, tc.args...)...)
			var stderr bytes.Buffer
			cmd.Stderr = &stderr
			out, err := cmd.Output()
			var exit *exec.ExitError
			if err != nil && !errors.As(err, &exit) {
				t.Fatal(err)
			}
			if bytes.Contains(out, []byte("synthetic-secret-canary")) || bytes.Contains(stderr.Bytes(), []byte("synthetic-secret-canary")) {
				t.Fatal("provider content appeared in CLI output")
			}
			trace, err := os.ReadFile(calls)
			if err != nil {
				t.Fatal(err)
			}
			var argv []string
			if json.Unmarshal(trace, &argv) != nil || !reflect.DeepEqual(argv, []string{"item", "list", "--vault-name", "demo", "--filter-state", "active", "--output", "json"}) {
				t.Fatal("expected exactly one scoped metadata-only call")
			}
			var got provider.Result
			if cmd.ProcessState.ExitCode() != tc.code || stderr.Len() != 0 || json.Unmarshal(out, &got) != nil || !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("exit=%d stdout=%q stderr=%q", cmd.ProcessState.ExitCode(), out, stderr.String())
			}
		})
	}
	t.Run("rejected input is not echoed or sent to the provider", func(t *testing.T) {
		if err := os.WriteFile(calls, nil, 0600); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(pp, "find", "--synthetic-secret-canary")
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err == nil || len(out) != 0 || strings.TrimSpace(stderr.String()) != "INVALID_ARGUMENT" {
			t.Fatal("expected sanitized argument failure")
		}
		trace, err := os.ReadFile(calls)
		if err != nil || len(trace) != 0 {
			t.Fatal("invalid input reached provider")
		}
	})
}

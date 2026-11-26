package proton

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/majade-software/passe-partout/internal/provider"
	"os"
	"os/exec"
	"strings"
	"time"
	"unicode"
)

func segment(s string) bool {
	return strings.TrimSpace(s) != "" && !strings.ContainsAny(s, "/?#") && strings.IndexFunc(s, unicode.IsControl) < 0
}

type Finder struct{ ConfigPath string }

func (f Finder) Find(ctx context.Context, query, field string) (r provider.Result) {
	r.Refs = []string{}
	if field != "" && !segment(field) {
		r.Errors = []provider.Issue{{Code: "INVALID_ARGUMENT"}}
		return
	}

	fail := func(code string) { r.Errors = append(r.Errors, provider.Issue{Provider: "proton", Code: code}) }
	b, err := os.ReadFile(f.ConfigPath)
	var c config
	if errors.Is(err, os.ErrNotExist) {
		fail("PROVIDER_NOT_CONFIGURED")
		return
	}
	if err != nil || json.Unmarshal(b, &c) != nil || c.Vault == "" {
		fail("CONFIG_UNAVAILABLE")
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "pass-cli", "item", "list", "--vault-name", c.Vault, "--filter-state", "active", "--output", "json")
	data, err := cmd.Output()
	if err != nil {
		fail(providerError(err))
		return
	}
	var list struct {
		Items []struct {
			Title   string
			ID      string
			ShareID string `json:"share_id"`
		}
	}
	if json.Unmarshal(data, &list) != nil || list.Items == nil {
		fail("INVALID_PROVIDER_RESPONSE")
		return
	}
	count := map[string]int{}
	for _, item := range list.Items {
		count[strings.ToLower(item.Title)]++
	}
	for _, item := range list.Items {
		if !strings.Contains(strings.ToLower(item.Title), strings.ToLower(query)) {
			continue
		}
		if field == "" {
			r.Errors = append(r.Errors, provider.Issue{Provider: "proton", Code: "FIELD_REQUIRED", Item: item.Title})
			continue
		}
		vault, name := c.Vault, item.Title
		if !segment(vault) {
			vault = item.ShareID
		}
		if !segment(name) || count[strings.ToLower(name)] > 1 {
			name = item.ID
		}
		if !segment(vault) || !segment(name) {
			fail("INVALID_PROVIDER_RESPONSE")
			continue
		}
		r.Refs = append(r.Refs, "pass://"+vault+"/"+name+"/"+field)
	}
	return
}

func providerError(err error) string {
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		msg := strings.ToLower(string(exit.Stderr))
		for _, hint := range []string{"not logged in", "no active session", "session expired", "please log in", "please login", "vault is locked"} {
			if strings.Contains(msg, hint) {
				return "AUTH_REQUIRED"
			}
		}
	}
	return "PROVIDER_UNAVAILABLE"
}

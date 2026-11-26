package proton

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"time"
)

func ExactReference(ref string) bool {
	path, ok := strings.CutPrefix(ref, "pass://")
	parts := strings.Split(path, "/")
	return ok && len(parts) == 3 && segment(parts[0]) && segment(parts[1]) && segment(parts[2])
}

func Resolve(ctx context.Context, ref string) (string, error) {
	if !ExactReference(ref) {
		return "", errors.New("INVALID_ARGUMENT")
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	value, err := exec.CommandContext(ctx, "pass-cli", "item", "view", ref).Output()
	if err != nil {
		return "", errors.New(providerError(err))
	}
	// pass-cli prints the selected field with Rust's println! (one LF).
	return strings.TrimSuffix(string(value), "\n"), nil
}

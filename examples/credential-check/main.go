// A disposable consumer for pp integration tests. No network or vault access.
package main

import "os"

func main() {
	if os.Getenv("APP_KEY") != "synthetic-secret-canary" || os.Getenv("SECRETOPS_TOKEN") != "" || os.Getenv("PROTON_PASS_PERSONAL_ACCESS_TOKEN") != "" {
		os.Exit(7)
	}
	// Simulate a dependency leaking a credential through both streams.
	// With pp run neither stream should reach the caller.
	println(os.Getenv("APP_KEY"))
	_, _ = os.Stdout.WriteString(os.Getenv("APP_KEY"))
}

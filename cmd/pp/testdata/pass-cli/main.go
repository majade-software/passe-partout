// This native test double never contacts a vault.
package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func main() {
	log, err := os.OpenFile(os.Getenv("PP_TEST_CALLS"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		os.Exit(3)
	}
	if json.NewEncoder(log).Encode(os.Args[1:]) != nil || log.Close() != nil {
		os.Exit(3)
	}
	fmt.Fprintln(os.Stderr, "synthetic-secret-canary")
	if len(os.Args) > 2 && os.Args[2] == "view" {
		if len(os.Args) != 4 || os.Args[3] != "pass://demo/Stripe/api_key" {
			os.Exit(1)
		}
		fmt.Println("synthetic-secret-canary")
		return
	}
	switch os.Getenv("PP_TEST_RESPONSE") {
	case "locked":
		fmt.Println("synthetic-secret-canary")
		fmt.Fprintln(os.Stderr, "not logged in")
		os.Exit(1)
	case "malformed":
		fmt.Println("invalid JSON: synthetic-secret-canary")
	default:
		fmt.Println(`{"items":[{"title":"Stripe","id":"item1","unexpected":"synthetic-secret-canary"}]}`)
	}
}

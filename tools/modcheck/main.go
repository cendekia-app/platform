// Command modcheck enforces the module shape and boundary rules (ADR 0004)
// that the Go compiler and golangci-lint cannot check on their own.
//
//	go run . ../../apps/backend
package main

import (
	"fmt"
	"os"
)

func main() {
	root := "../../apps/backend"
	if len(os.Args) > 1 {
		root = os.Args[1]
	}
	problems, err := Check(root)
	if err != nil {
		fmt.Fprintln(os.Stderr, "modcheck:", err)
		os.Exit(2)
	}
	for _, p := range problems {
		fmt.Fprintln(os.Stderr, p)
	}
	if len(problems) > 0 {
		fmt.Fprintf(os.Stderr, "modcheck: %d problem(s)\n", len(problems))
		os.Exit(1)
	}
	fmt.Println("modcheck: ok")
}

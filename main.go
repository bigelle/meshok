package main

import (
	"fmt"
	"os"

	"github.com/bigelle/meshok/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "FATAL: %s", err.Error())
		os.Exit(1)
	}
}

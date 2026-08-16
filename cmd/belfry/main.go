// Command belfry reads place notation and reports what a method rings.
package main

import (
	"os"

	"Belfry/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}

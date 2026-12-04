package main

import (
	"fmt"
	"os"

	"github.com/swaggo/swag/gen"
)

func main() {
	generator := gen.New()
	if err := generator.Build(&gen.Config{
		SearchDir:     ".",
		MainAPIFile:   "cmd/root.go",
		OutputDir:     "docs/api",
		OutputTypes:   []string{"go", "json", "yaml"},
		PackageName:   "api",
		ParseInternal: true,
	}); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

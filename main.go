package main

import (
	"fmt"
	"lunar_cli/internal/core"
	"lunar_cli/internal/plugins/header"
	"os"
)

func main() {
	app := core.New(os.Stdout,
		header.Plugin{},
	)

	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

package main

import (
	"bufio"
	"fmt"
	"lunar_cli/internal/core"
	"lunar_cli/internal/plugins/header"
	"lunar_cli/internal/plugins/projectname"
	"lunar_cli/internal/plugins/projecttype"
	"lunar_cli/internal/ui"
	"os"
)

func main() {
	input := bufio.NewReader(os.Stdin)
	menu := ui.Menu{In: input, TTY: os.Stdin}

	app := core.New(os.Stdout,
		header.Plugin{},
		projectname.Plugin{In: input},
		projecttype.Plugin{Menu: menu},
	)

	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

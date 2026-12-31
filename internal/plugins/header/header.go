package header

import (
	"fmt"
	"io"
	"lunar_cli/internal/core"
	"lunar_cli/internal/ui"
	"strings"
)

var moon = []string{
	`    .-''''''-.`,
	`  .'  .-.     '.`,
	` /   (   )   () \`,
	`|  ()  '-'       |`,
	`|        .--.  o |`,
	` \  o   (    )  /`,
	`  '.     '--'  .'`,
	`    '-......-'`,
}

var logo = []string{
	`  _    _   _ _   _    _    ____           ____ _     ___`,
	` | |  | | | | \ | |  / \  |  _ \         / ___| |   |_ _|`,
	` | |  | | | |  \| | / _ \ | |_) | _____ | |   | |    | |`,
	` | |__| |_| | |\  |/ ___ \|  _ < |_____|| |___| |___ | |`,
	` |_____\___/|_| \_/_/   \_\_| \_\        \____|_____|___|`,
}

const tagline = "Start projects from the terminal"

type Plugin struct{}

func (Plugin) Name() string { return "header" }

func (Plugin) Run(out io.Writer, _ *core.Project) error {
	painter := ui.NewPainter(out)

	var b strings.Builder
	b.WriteString("\n")
	for i, line := range moon {
		b.WriteString(painter.Paint(ui.Yellow, fmt.Sprintf("%-20s", line)))
		switch {
		case i >= 1 && i <= len(logo):
			b.WriteString(painter.Paint(ui.Cyan, logo[i-1]))
		case i == len(logo)+1:
			b.WriteString(painter.Paint(ui.White, "            "+tagline))
		}
		b.WriteString("\n")
	}
	b.WriteString("\n")

	_, err := io.WriteString(out, b.String())
	return err
}

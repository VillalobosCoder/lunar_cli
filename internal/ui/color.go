package ui

import (
	"io"
	"os"
)

type Color string

const (
	Cyan   Color = "\033[36m"
	Yellow Color = "\033[93m"
	White  Color = "\033[97m"

	reset = "\033[0m"
)

type Painter struct {
	enabled bool
}

func NewPainter(out io.Writer) Painter {
	file, ok := out.(*os.File)
	if !ok || os.Getenv("NO_COLOR") != "" {
		return Painter{}
	}
	info, err := file.Stat()
	return Painter{enabled: err == nil && info.Mode()&os.ModeCharDevice != 0}
}

func (p Painter) Paint(color Color, text string) string {
	if !p.enabled {
		return text
	}
	return string(color) + text + reset
}

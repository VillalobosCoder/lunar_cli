package core

import (
	"fmt"
	"io"
)

// Plugin is one independent piece of the CLI.
type Plugin interface {
	Name() string
	Run(out io.Writer) error
}

// App runs its plugins in the order they were given.
type App struct {
	out     io.Writer
	plugins []Plugin
}

// New builds an App that writes to out.
func New(out io.Writer, plugins ...Plugin) *App {
	return &App{out: out, plugins: plugins}
}

// Run executes every plugin and stops at the first error.
func (a *App) Run() error {
	for _, p := range a.plugins {
		if err := p.Run(a.out); err != nil {
			return fmt.Errorf("plugin %s: %w", p.Name(), err)
		}
	}
	return nil
}

package core

import (
	"fmt"
	"io"
)

type Plugin interface {
	Name() string
	Run(out io.Writer, project *Project) error
}

type App struct {
	out     io.Writer
	plugins []Plugin
}

func New(out io.Writer, plugins ...Plugin) *App {
	return &App{out: out, plugins: plugins}
}

func (a *App) Run() error {
	project := &Project{}
	for _, p := range a.plugins {
		if err := p.Run(a.out, project); err != nil {
			return fmt.Errorf("plugin %s: %w", p.Name(), err)
		}
	}
	return nil
}

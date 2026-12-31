// Package projecttype is the plugin that asks what kind of project to create.
package projecttype

import (
	"fmt"
	"io"

	"lunar_cli/internal/core"
)

// Selector shows options and returns the index of the chosen one.
type Selector interface {
	Select(out io.Writer, title string, options []string) (int, error)
}

var choices = []struct {
	label string
	value core.ProjectType
}{
	{"Server only", core.ServerOnly},
	{"Frontend only", core.FrontendOnly},
	{"App (server and frontend)", core.FullApp},
}

// Plugin asks for the project type.
type Plugin struct {
	Menu Selector
}

// Name identifies the plugin.
func (Plugin) Name() string { return "project-type" }

// Run shows the menu and stores the answer in project.
func (p Plugin) Run(out io.Writer, project *core.Project) error {
	labels := make([]string, len(choices))
	for i, choice := range choices {
		labels[i] = choice.label
	}

	i, err := p.Menu.Select(out, "What do you want to create?", labels)
	if err != nil {
		return err
	}

	project.Type = choices[i].value
	_, err = fmt.Fprintf(out, "Selected type: %s\n", project.Type)
	return err
}

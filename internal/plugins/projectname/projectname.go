package projectname

import (
	"bufio"
	"fmt"
	"io"
	"lunar_cli/internal/core"
	"regexp"
	"strings"
)

var validName = regexp.MustCompile(`^[a-z][a-z0-9_-]*$`)

type Plugin struct {
	In *bufio.Reader
}

func (Plugin) Name() string { return "project-name" }

func (p Plugin) Run(out io.Writer, project *core.Project) error {
	for {
		fmt.Fprint(out, "Project name: ")
		line, err := p.In.ReadString('\n')

		name := strings.TrimSpace(line)
		if validName.MatchString(name) {
			project.Name = name
			_, err := fmt.Fprintf(out, "Selected name: %s\n", project.Name)
			return err
		}
		if err != nil {
			return fmt.Errorf("no valid name received: %w", err)
		}
		fmt.Fprintln(out, "Use lowercase letters, numbers, - or _, starting with a letter.")
	}
}

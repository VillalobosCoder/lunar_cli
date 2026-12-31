```text
    .-''''''-.
  .'  .-.     '.      _    _   _ _   _    _    ____           ____ _     ___
 /   (   )   () \    | |  | | | | \ | |  / \  |  _ \         / ___| |   |_ _|
|  ()  '-'       |   | |  | | | |  \| | / _ \ | |_) | _____ | |   | |    | |
|        .--.  o |   | |__| |_| | |\  |/ ___ \|  _ < |_____|| |___| |___ | |
 \  o   (    )  /    |_____\___/|_| \_/_/   \_\_| \_\        \____|_____|___|
  '.     '--'  .'               Start projects from the terminal
    '-......-'
```

A command line tool to start new projects from the terminal.

Starting a project means repeating the same decisions and setup every time: server only or full app, architecture, database, backend, frontend, package manager and a Compose file.

## Status

Early development. **Today the CLI prints its banner and asks for the project name and type.** It does not create files yet. Planned:

| Choice | Planned options |
|---|---|
| Project type | Server only, frontend only, or both |
| Architecture | MVC, hexagonal, microservices |
| API gateway | Yes or no |
| Database | MySQL, SQL Server, PostgreSQL |
| Backend | Node, Go |
| Frontend | Angular, React (Next or Vite) |
| Package manager | pnpm, npm |

It will also generate a Compose file and a first endpoint for the server.

## Run it

You need Go 1.27.5 or later.

```bash
git clone https://github.com/VillalobosCoder/lunar_cli.git
cd lunar_cli
go run main.go
```

In menus, move with the arrow keys, `k`/`j` or `w`/`s`, select with Enter and cancel with `q` or Ctrl+C.

Set `NO_COLOR=1` to turn colors off.

## Architecture

LUNAR-CLI is built from plugins. The core runs them without knowing what each one does, so a new feature is a new package and not a change to the existing ones.

```text
lunar_cli/
├── main.go                  registers the plugins, in the order they run
└── internal/
    ├── core/app.go          the Plugin interface and the App that runs them
    ├── core/project.go      the answers that plugins share
    ├── ui/                  colors and the selection menu shared by plugins
    └── plugins/
        ├── header/          prints the banner
        ├── projectname/     asks for the project name
        └── projecttype/     asks what to create
```

A plugin is any type with these two methods:

```go
type Plugin interface {
	Name() string
	Run(out io.Writer, project *core.Project) error
}
```

`App` runs the plugins one by one and stops at the first error, which it reports with the plugin name. All plugins receive the same `project`: one writes an answer in it and the next ones can read it.

### Add a plugin

1. Create a package in `internal/plugins/`, for example `internal/plugins/hello/hello.go`:

```go
package hello

import (
	"fmt"
	"io"

	"lunar_cli/internal/core"
)

type Plugin struct{}

func (Plugin) Name() string { return "hello" }

func (Plugin) Run(out io.Writer, project *core.Project) error {
	_, err := fmt.Fprintf(out, "Hello from %s\n", project.Name)
	return err
}
```

2. Register it in `main.go`:

```go
import "lunar_cli/internal/plugins/hello"

app := core.New(os.Stdout,
	header.Plugin{},
	projectname.Plugin{In: input},
	hello.Plugin{},
)
```

### Guidelines

- One plugin, one responsibility, in its own package.
- Plugins do not import each other. Shared helpers go in `internal/`, like `ui`.
- Write to the `out` writer you receive, not directly to the terminal.
- Write code in English.

## License

[MIT](LICENSE)

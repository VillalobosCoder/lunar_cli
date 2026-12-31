package ui

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"

	"golang.org/x/term"
)

// ErrCancelled is returned when the user leaves a menu with q or Ctrl+C.
var ErrCancelled = errors.New("cancelled")

type key int

const (
	keyOther key = iota
	keyUp
	keyDown
	keyEnter
	keyCancel
)

// Menu is a list of options the user moves through with the keyboard.
type Menu struct {
	In  *bufio.Reader
	TTY *os.File // the terminal behind In
}

// Select shows the options and returns the index of the chosen one.
func (m Menu) Select(out io.Writer, title string, options []string) (int, error) {
	// Raw mode delivers each key at once, without waiting for Enter.
	// With piped input there is no terminal to configure or redraw.
	interactive := term.IsTerminal(int(m.TTY.Fd()))
	if interactive {
		state, err := term.MakeRaw(int(m.TTY.Fd()))
		if err != nil {
			return 0, err
		}
		defer term.Restore(int(m.TTY.Fd()), state)
		fmt.Fprint(out, "\033[?25l")       // hide the cursor
		defer fmt.Fprint(out, "\033[?25h") // show it again
	}

	painter := NewPainter(out)
	// Raw mode needs \r\n to start a new line.
	fmt.Fprintf(out, "\r\n%s\r\n", title)
	fmt.Fprintf(out, "%s\r\n", painter.Paint(White, "↑/↓ or k/j to move, Enter to select"))

	selected := 0
	draw := func() {
		for i, option := range options {
			line := painter.Paint(Yellow, "○") + " " + option
			if i == selected {
				line = painter.Paint(Cyan, "● "+option)
			}
			fmt.Fprintf(out, "  %s\r\n", line)
		}
	}
	draw()

	for {
		pressed, err := readKey(m.In)
		if err != nil {
			return 0, fmt.Errorf("no option selected: %w", err)
		}

		switch pressed {
		case keyUp:
			selected = (selected - 1 + len(options)) % len(options)
		case keyDown:
			selected = (selected + 1) % len(options)
		case keyEnter:
			return selected, nil
		case keyCancel:
			return 0, ErrCancelled
		default:
			continue
		}

		if interactive {
			fmt.Fprintf(out, "\033[%dA", len(options)) // back to the first option
			draw()
		}
	}
}

func readKey(in *bufio.Reader) (key, error) {
	b, err := in.ReadByte()
	if err != nil {
		return keyOther, err
	}

	switch b {
	case 'k', 'w':
		return keyUp, nil
	case 'j', 's':
		return keyDown, nil
	case '\r', '\n':
		return keyEnter, nil
	case 'q', 3: // 3 is Ctrl+C
		return keyCancel, nil
	case 27: // arrows arrive as ESC [ A or ESC O A
		return readArrow(in)
	}
	return keyOther, nil
}

func readArrow(in *bufio.Reader) (key, error) {
	prefix, err := in.ReadByte()
	if err != nil {
		return keyOther, err
	}
	if prefix != '[' && prefix != 'O' {
		return keyOther, in.UnreadByte()
	}

	direction, err := in.ReadByte()
	if err != nil {
		return keyOther, err
	}
	switch direction {
	case 'A':
		return keyUp, nil
	case 'B':
		return keyDown, nil
	}
	return keyOther, nil
}

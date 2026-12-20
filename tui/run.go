package tui

import (
	"errors"
	"os"
	"strings"
	"unicode/utf8"

	"golang.org/x/term"
)

// parseKeys translates raw terminal input into key names understood by Model.HandleKey.
func parseKeys(b []byte) (keys []string) {
	for len(b) > 0 {
		switch {
		case strings.HasPrefix(string(b), "\x1b[A"), strings.HasPrefix(string(b), "\x1bOA"):
			keys, b = append(keys, "up"), b[3:]
		case strings.HasPrefix(string(b), "\x1b[B"), strings.HasPrefix(string(b), "\x1bOB"):
			keys, b = append(keys, "down"), b[3:]
		case b[0] == 0x1b && len(b) >= 3 && b[1] == '[':
			// Other escape sequences (e.g. left/right) are ignored.
			b = b[3:]
		case b[0] == 0x1b:
			keys, b = append(keys, "esc"), b[1:]
		case b[0] == '\r' || b[0] == '\n':
			keys, b = append(keys, "enter"), b[1:]
		case b[0] == '\t':
			keys, b = append(keys, "tab"), b[1:]
		case b[0] == 0x7f || b[0] == 0x08:
			keys, b = append(keys, "backspace"), b[1:]
		case b[0] == 0x03:
			keys, b = append(keys, "ctrl+c"), b[1:]
		default:
			r, size := utf8.DecodeRune(b)
			if r >= ' ' {
				keys = append(keys, string(r))
			}
			b = b[size:]
		}
	}
	return
}

// Run starts the full screen view on the terminal.
func Run(backend Backend) (err error) {
	in, out := int(os.Stdin.Fd()), int(os.Stdout.Fd())
	if !term.IsTerminal(in) || !term.IsTerminal(out) {
		return errors.New("cod tui requires a terminal")
	}
	state, err := term.MakeRaw(in)
	if err != nil {
		return err
	}
	defer func() { _ = term.Restore(in, state) }()

	// Alternate screen and hidden cursor while the view is open.
	_, _ = os.Stdout.WriteString("\x1b[?1049h\x1b[?25l")
	defer func() { _, _ = os.Stdout.WriteString("\x1b[?25h\x1b[?1049l") }()

	m := New(backend)
	buf := make([]byte, 64)
	for {
		if _, h, sizeErr := term.GetSize(out); sizeErr == nil {
			m.height = h
		}
		_, _ = os.Stdout.WriteString("\x1b[H\x1b[2J" + strings.ReplaceAll(m.View(), "\n", "\r\n"))

		n, readErr := os.Stdin.Read(buf)
		if readErr != nil {
			return readErr
		}
		for _, key := range parseKeys(buf[:n]) {
			if m.HandleKey(key) {
				return nil
			}
		}
	}
}

// Package term reports the size of the controlling terminal.
package term

import (
	"os"

	"golang.org/x/term"
)

// Default size used when stdout is not a terminal (e.g. piped to a file).
const (
	DefaultCols = 80
	DefaultRows = 24
)

// Size returns the terminal width and height in character cells. If stdout is
// not a terminal or its size cannot be determined, it falls back to the
// Default values so callers always get a usable canvas.
func Size() (cols, rows int) {
	fd := int(os.Stdout.Fd())
	if !term.IsTerminal(fd) {
		return DefaultCols, DefaultRows
	}
	w, h, err := term.GetSize(fd)
	if err != nil || w <= 0 || h <= 0 {
		return DefaultCols, DefaultRows
	}
	return w, h
}

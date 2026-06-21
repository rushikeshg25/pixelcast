// Command pixelcast renders an image in the terminal using half-blocks.
package main

import (
	"fmt"
	"os"

	"github.com/rushikeshg25/pixelcast/internal/imgio"
	"github.com/rushikeshg25/pixelcast/internal/render"
	"github.com/rushikeshg25/pixelcast/internal/term"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "pixelcast:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: pixelcast <image>")
	}
	path := args[0]

	img, err := imgio.Load(path)
	if err != nil {
		return err
	}

	cols, rows := term.Size()
	pxW, pxH := render.Canvas(cols, rows)
	w, h := render.Fit(img.Bounds().Dx(), img.Bounds().Dy(), pxW, pxH)

	scaled := render.Resize(img, w, h)
	fmt.Print(render.Blocks(scaled))
	return nil
}

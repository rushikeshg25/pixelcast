// Command pixelcast renders an image in the terminal using half-blocks.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/rushikeshg25/pixelcast/internal/imgio"
	"github.com/rushikeshg25/pixelcast/internal/render"
	"github.com/rushikeshg25/pixelcast/internal/term"
)

type options struct {
	width   int  // override terminal columns (0 = auto)
	height  int  // override terminal rows (0 = auto)
	stretch bool // fill the canvas, ignoring aspect ratio
}

func main() {
	if err := main2(); err != nil {
		fmt.Fprintln(os.Stderr, "pixelcast:", err)
		os.Exit(1)
	}
}

func main2() error {
	var opts options
	fs := flag.NewFlagSet("pixelcast", flag.ContinueOnError)
	fs.IntVar(&opts.width, "width", 0, "output width in cells (0 = terminal width)")
	fs.IntVar(&opts.height, "height", 0, "output height in cells (0 = terminal height)")
	fs.BoolVar(&opts.stretch, "stretch", false, "fill the canvas, ignoring aspect ratio")
	if err := fs.Parse(os.Args[1:]); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		fs.Usage()
		return fmt.Errorf("expected exactly one image path")
	}
	return run(fs.Arg(0), opts)
}

func run(path string, opts options) error {
	img, err := imgio.Load(path)
	if err != nil {
		return err
	}

	cols, rows := term.Size()
	if opts.width > 0 {
		cols = opts.width
	}
	if opts.height > 0 {
		rows = opts.height
	}

	pxW, pxH := render.Canvas(cols, rows)
	w, h := pxW, pxH
	if !opts.stretch {
		w, h = render.Fit(img.Bounds().Dx(), img.Bounds().Dy(), pxW, pxH)
	}

	scaled := render.Resize(img, w, h)
	fmt.Print(render.Blocks(scaled))
	return nil
}

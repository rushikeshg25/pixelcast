// Command pixelcast renders an image in the terminal using half-blocks.
package main

import (
	"context"
	"flag"
	"fmt"
	"image"
	"os"
	"os/signal"

	"github.com/rushikeshg25/pixelcast/internal/imgio"
	"github.com/rushikeshg25/pixelcast/internal/render"
	"github.com/rushikeshg25/pixelcast/internal/term"
)

// version is the build version, overridable at link time with
// -ldflags "-X main.version=...".
var version = "dev"

type options struct {
	width   int  // override terminal columns (0 = auto)
	height  int  // override terminal rows (0 = auto)
	stretch bool // fill the canvas, ignoring aspect ratio
	once    bool // render only the first frame of a GIF
	noColor bool // ASCII luminance output instead of truecolor blocks
}

func main() {
	if err := main2(); err != nil {
		fmt.Fprintln(os.Stderr, "pixelcast:", err)
		os.Exit(1)
	}
}

func main2() error {
	var opts options
	var showVersion bool
	fs := flag.NewFlagSet("pixelcast", flag.ContinueOnError)
	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "usage: pixelcast [flags] <image|gif>\n\nflags:\n")
		fs.PrintDefaults()
	}
	fs.BoolVar(&showVersion, "version", false, "print version and exit")
	fs.IntVar(&opts.width, "width", 0, "output width in cells (0 = terminal width)")
	fs.IntVar(&opts.height, "height", 0, "output height in cells (0 = terminal height)")
	fs.BoolVar(&opts.stretch, "stretch", false, "fill the canvas, ignoring aspect ratio")
	fs.BoolVar(&opts.once, "once", false, "render only the first frame of a GIF")
	fs.BoolVar(&opts.noColor, "no-color", false, "ASCII luminance output instead of truecolor")
	if err := fs.Parse(os.Args[1:]); err != nil {
		return err
	}
	if showVersion {
		fmt.Println("pixelcast", version)
		return nil
	}
	if fs.NArg() != 1 {
		fs.Usage()
		return fmt.Errorf("expected exactly one image path, got %d", fs.NArg())
	}
	return run(fs.Arg(0), opts)
}

func run(path string, opts options) error {
	if imgio.IsGIF(path) {
		return playGIF(path, opts)
	}
	img, err := imgio.Load(path)
	if err != nil {
		return err
	}
	fmt.Print(toBlocks(img, opts))
	return nil
}

// playGIF animates a GIF on the alternate screen until the user interrupts it
// (Ctrl-C). Single-frame GIFs fall through to a one-shot static render.
func playGIF(path string, opts options) error {
	gifFrames, err := imgio.LoadGIF(path)
	if err != nil {
		return err
	}
	if opts.once || len(gifFrames) <= 1 {
		if len(gifFrames) >= 1 {
			fmt.Print(toBlocks(gifFrames[0].Image, opts))
		}
		return nil
	}

	frames := make([]render.AnimFrame, len(gifFrames))
	for i, gf := range gifFrames {
		frames[i] = render.AnimFrame{Body: toBlocks(gf.Image, opts), Delay: gf.Delay}
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	restore := term.Enter(os.Stdout)
	defer restore()

	return render.Animate(ctx, os.Stdout, frames)
}

// toBlocks resizes img to the target canvas (honoring overrides and --stretch)
// and renders it to a half-block string.
func toBlocks(img image.Image, opts options) string {
	cols, rows := term.Size()
	if opts.width > 0 {
		cols = opts.width
	}
	if opts.height > 0 {
		rows = opts.height
	}

	// Half-blocks pack two pixels per row; ASCII uses one pixel per row.
	pxW, pxH := render.Canvas(cols, rows)
	if opts.noColor {
		pxH = rows
	}
	w, h := pxW, pxH
	if !opts.stretch {
		w, h = render.Fit(img.Bounds().Dx(), img.Bounds().Dy(), pxW, pxH)
	}

	scaled := render.Resize(img, w, h)
	if opts.noColor {
		return render.ASCII(scaled)
	}
	return render.Blocks(scaled)
}

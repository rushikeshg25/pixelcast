# pixelcast

Render images and animated GIFs directly in your terminal using ANSI truecolor
and Unicode half-blocks. Single static binary, no runtime dependencies.

```sh
pixelcast photo.jpg          # render a still image
pixelcast spinner.gif        # play an animated GIF (Ctrl-C to stop)
pixelcast --no-color art.png # ASCII-luminance fallback
```

## How it works

Each terminal cell encodes **two vertical pixels** using the `▀` (U+2580 upper
half block) glyph: the glyph's **foreground** color is the top pixel and its
**background** color is the bottom pixel. This doubles vertical resolution and
keeps effective pixels roughly square.

Animated GIFs are decoded frame-by-frame with full disposal-method compositing,
then played on the terminal's alternate screen so your scrollback stays clean.

## Install

```sh
go install github.com/rushikeshg25/pixelcast@latest
```

Or build from source:

```sh
make build      # produces ./bin/pixelcast
make install    # go install with version stamping
```

## Usage

```
usage: pixelcast [flags] <image|gif>

flags:
  -height int    output height in cells (0 = terminal height)
  -no-color      ASCII luminance output instead of truecolor
  -once          render only the first frame of a GIF
  -stretch       fill the canvas, ignoring aspect ratio
  -version       print version and exit
  -width int     output width in cells (0 = terminal width)
```

Supported formats: **PNG**, **JPEG**, **GIF** (animated and still).

### Examples

```sh
# Fit to a fixed box regardless of terminal size
pixelcast --width 60 --height 30 photo.png

# Stretch to fill the whole terminal, ignoring aspect ratio
pixelcast --stretch wallpaper.jpg

# Grab a single frame of a GIF as a static picture
pixelcast --once loop.gif

# Try the bundled samples
pixelcast testdata/gradient.png
pixelcast testdata/spin.gif
```

## Notes

- Requires a terminal with **ANSI truecolor** (24-bit) support for color output;
  use `--no-color` otherwise.
- When output is piped (not a TTY), pixelcast falls back to an 80×24 canvas.

## License

MIT — see [LICENSE](LICENSE).

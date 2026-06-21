package imgio

import (
	"image"
	"image/draw"
	"image/gif"
	"os"
	"time"
)

// Frame is one fully-composited frame of an animation plus how long to show it.
type Frame struct {
	Image *image.RGBA
	Delay time.Duration
}

// IsGIF reports whether path has a .gif extension (case-insensitive).
func IsGIF(path string) bool {
	n := len(path)
	return n >= 4 &&
		(path[n-4] == '.') &&
		(path[n-3] == 'g' || path[n-3] == 'G') &&
		(path[n-2] == 'i' || path[n-2] == 'I') &&
		(path[n-1] == 'f' || path[n-1] == 'F')
}

// LoadGIF decodes an animated GIF, returning fully-composited RGBA frames. Each
// source frame may cover only part of the canvas and declare a disposal method;
// LoadGIF resolves those into standalone frames the renderer can draw directly.
func LoadGIF(path string) ([]Frame, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	g, err := gif.DecodeAll(f)
	if err != nil {
		return nil, err
	}

	canvas := image.NewRGBA(image.Rect(0, 0, g.Config.Width, g.Config.Height))
	frames := make([]Frame, 0, len(g.Image))

	for i, src := range g.Image {
		// A snapshot for the "restore to previous" disposal method.
		var prev *image.RGBA
		if g.Disposal[i] == gif.DisposalPrevious {
			prev = image.NewRGBA(canvas.Bounds())
			copy(prev.Pix, canvas.Pix)
		}

		draw.Draw(canvas, src.Bounds(), src, src.Bounds().Min, draw.Over)

		// Capture the composited result as this frame's image.
		out := image.NewRGBA(canvas.Bounds())
		copy(out.Pix, canvas.Pix)
		frames = append(frames, Frame{Image: out, Delay: delay(g.Delay[i])})

		switch g.Disposal[i] {
		case gif.DisposalBackground:
			clearRect(canvas, src.Bounds())
		case gif.DisposalPrevious:
			copy(canvas.Pix, prev.Pix)
		}
	}
	return frames, nil
}

// delay converts a GIF delay (hundredths of a second) to a Duration, clamping
// zero/missing delays to a sensible default so animations don't busy-spin.
func delay(hundredths int) time.Duration {
	if hundredths <= 0 {
		return 100 * time.Millisecond
	}
	return time.Duration(hundredths) * 10 * time.Millisecond
}

// clearRect resets a rectangle of the canvas to transparent.
func clearRect(dst *image.RGBA, r image.Rectangle) {
	draw.Draw(dst, r, image.Transparent, image.Point{}, draw.Src)
}

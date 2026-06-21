package render

import (
	"image"
	"strings"
)

// ramp maps brightness to characters from darkest to lightest. Used by the
// no-color fallback for terminals without ANSI truecolor support.
const ramp = " .:-=+*#%@"

// ASCII renders img as luminance-mapped characters, one character per pixel and
// one text row per pixel row (unlike half-blocks, which pack two rows per cell).
// Callers should size the image to the full cell grid, not the doubled canvas.
func ASCII(img image.Image) string {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()

	var sb strings.Builder
	sb.Grow((w + 1) * h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r, g, bl := rgb(img.At(b.Min.X+x, b.Min.Y+y))
			sb.WriteByte(rampChar(luminance(r, g, bl)))
		}
		sb.WriteByte('\n')
	}
	return sb.String()
}

// luminance returns perceived brightness in 0..255 using Rec. 601 weights.
func luminance(r, g, b uint8) uint8 {
	return uint8((299*int(r) + 587*int(g) + 114*int(b)) / 1000)
}

func rampChar(lum uint8) byte {
	idx := int(lum) * (len(ramp) - 1) / 255
	return ramp[idx]
}

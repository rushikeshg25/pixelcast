package render

import (
	"image"
	"image/color"
	"strconv"
	"strings"
)

// upperHalfBlock is U+2580; its foreground paints the top pixel of a cell and
// its background paints the bottom pixel.
const upperHalfBlock = "▀"

const reset = "\x1b[0m"

// Blocks renders img as a string of ANSI truecolor half-block rows. The image
// is consumed at its native bounds: every two image rows become one text row,
// so callers should resize to an even height first (see Fit).
func Blocks(img image.Image) string {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()

	var sb strings.Builder
	// Rough preallocation: ~20 bytes of escapes per cell.
	sb.Grow(w * (h / 2) * 22)

	for y := 0; y+1 < h; y += 2 {
		for x := 0; x < w; x++ {
			top := img.At(b.Min.X+x, b.Min.Y+y)
			bot := img.At(b.Min.X+x, b.Min.Y+y+1)
			writeCell(&sb, top, bot)
		}
		sb.WriteString(reset)
		sb.WriteByte('\n')
	}
	return sb.String()
}

// writeCell appends the foreground+background escape pair and the half-block
// glyph for a single character cell.
func writeCell(sb *strings.Builder, top, bottom color.Color) {
	tr, tg, tb := rgb(top)
	br, bg, bb := rgb(bottom)
	sb.WriteString("\x1b[38;2;")
	writeRGB(sb, tr, tg, tb)
	sb.WriteString(";48;2;")
	writeRGB(sb, br, bg, bb)
	sb.WriteByte('m')
	sb.WriteString(upperHalfBlock)
}

func writeRGB(sb *strings.Builder, r, g, b uint8) {
	sb.WriteString(strconv.Itoa(int(r)))
	sb.WriteByte(';')
	sb.WriteString(strconv.Itoa(int(g)))
	sb.WriteByte(';')
	sb.WriteString(strconv.Itoa(int(b)))
}

// rgb converts a color to 8-bit RGB, discarding alpha.
func rgb(c color.Color) (r, g, b uint8) {
	cr, cg, cb, _ := c.RGBA() // 16-bit per channel
	return uint8(cr >> 8), uint8(cg >> 8), uint8(cb >> 8)
}

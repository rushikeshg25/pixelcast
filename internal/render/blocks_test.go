package render

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

// solid builds a w x h image filled with a single color.
func solid(w, h int, c color.Color) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, c)
		}
	}
	return img
}

func TestBlocksRowCount(t *testing.T) {
	img := solid(4, 6, color.Black)
	out := Blocks(img)
	// 6 pixel rows -> 3 text rows, each terminated by a newline.
	if got := strings.Count(out, "\n"); got != 3 {
		t.Fatalf("got %d newlines; want 3", got)
	}
}

func TestBlocksEncodesColors(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 1, 2))
	img.Set(0, 0, color.RGBA{255, 0, 0, 255}) // top pixel red
	img.Set(0, 1, color.RGBA{0, 0, 255, 255}) // bottom pixel blue
	out := Blocks(img)

	if !strings.Contains(out, "\x1b[38;2;255;0;0") {
		t.Errorf("missing red foreground escape in %q", out)
	}
	if !strings.Contains(out, "48;2;0;0;255") {
		t.Errorf("missing blue background escape in %q", out)
	}
	if !strings.Contains(out, upperHalfBlock) {
		t.Errorf("missing half-block glyph in %q", out)
	}
	if !strings.HasSuffix(out, reset+"\n") {
		t.Errorf("row not reset-terminated: %q", out)
	}
}

func TestBlocksOddHeightDropsLastRow(t *testing.T) {
	img := solid(2, 3, color.White)
	// 3 rows: only the first pair renders, leftover single row is skipped.
	if got := strings.Count(Blocks(img), "\n"); got != 1 {
		t.Fatalf("got %d newlines for height 3; want 1", got)
	}
}

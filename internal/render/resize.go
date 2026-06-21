package render

import (
	"image"

	xdraw "golang.org/x/image/draw"
)

// Resize returns img scaled to w x h using high-quality Catmull-Rom
// interpolation. It always produces an *image.RGBA so downstream pixel access
// is uniform regardless of the source format.
func Resize(img image.Image, w, h int) *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), img, img.Bounds(), xdraw.Over, nil)
	return dst
}

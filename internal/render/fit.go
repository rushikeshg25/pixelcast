// Package render turns images into terminal half-block output.
package render

// Canvas describes the pixel grid a terminal of cols x rows cells can show.
// Half-block rendering packs two vertical pixels into each cell, so the usable
// height in pixels is twice the row count.
func Canvas(cols, rows int) (pxW, pxH int) {
	return cols, rows * 2
}

// Fit scales a srcW x srcH image to the largest size that fits inside a
// pxW x pxH pixel canvas while preserving aspect ratio. The returned height is
// rounded down to an even number so the two-pixels-per-row packing lines up.
func Fit(srcW, srcH, pxW, pxH int) (w, h int) {
	if srcW <= 0 || srcH <= 0 || pxW <= 0 || pxH <= 0 {
		return 0, 0
	}
	scale := float64(pxW) / float64(srcW)
	if s := float64(pxH) / float64(srcH); s < scale {
		scale = s
	}
	w = int(float64(srcW) * scale)
	h = int(float64(srcH) * scale)
	if w < 1 {
		w = 1
	}
	if h < 2 {
		h = 2
	}
	if h%2 != 0 {
		h--
	}
	return w, h
}

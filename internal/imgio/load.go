// Package imgio loads image files into in-memory images.
package imgio

import (
	"fmt"
	"image"
	"os"

	// Register the decoders we support so image.Decode recognizes them.
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
)

// Load decodes a single still image from path. For multi-frame GIFs it returns
// only the first frame; use LoadGIF for animation.
func Load(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	img, format, err := image.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("decode %s: %w", path, err)
	}
	_ = format
	return img, nil
}

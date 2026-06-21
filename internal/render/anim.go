package render

import (
	"context"
	"io"
	"time"
)

// AnimFrame is a pre-rendered half-block frame and how long to display it.
type AnimFrame struct {
	Body  string
	Delay time.Duration
}

// cursorHome moves the cursor to the top-left without clearing, so each frame
// overdraws the previous one in place.
const cursorHome = "\x1b[H"

// Animate loops the frames to w until ctx is cancelled. Frames are expected to
// share the same dimensions (true for composited GIF frames). It returns when
// the context is done so the caller can restore the terminal.
func Animate(ctx context.Context, w io.Writer, frames []AnimFrame) error {
	if len(frames) == 0 {
		return nil
	}
	for {
		for _, f := range frames {
			if _, err := io.WriteString(w, cursorHome+f.Body); err != nil {
				return err
			}
			select {
			case <-ctx.Done():
				return nil
			case <-time.After(f.Delay):
			}
		}
	}
}

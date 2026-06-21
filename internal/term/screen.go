package term

import "io"

// ANSI control sequences for switching to the alternate screen buffer and
// toggling cursor visibility. Using the alternate buffer keeps animation output
// out of the scrollback so the prompt is untouched after exit.
const (
	enterAlt   = "\x1b[?1049h"
	leaveAlt   = "\x1b[?1049l"
	hideCursor = "\x1b[?25l"
	showCursor = "\x1b[?25h"
)

// Enter switches w to the alternate screen and hides the cursor. The returned
// function restores both and should be deferred by the caller.
func Enter(w io.Writer) (restore func()) {
	io.WriteString(w, enterAlt+hideCursor)
	return func() {
		io.WriteString(w, showCursor+leaveAlt)
	}
}

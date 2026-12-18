package cli

import (
	"fmt"
	"os"
	"sync/atomic"
	"time"

	"golang.org/x/term"
)

// A scan publishes its current API operation. Rendering samples the latest
// stage independently so a slow API call never freezes the spinner.
type discoveryProgress struct{ stage atomic.Pointer[string] }

func (p *discoveryProgress) update(stage string) { p.stage.Store(&stage) }

const frameInterval = 110 * time.Millisecond

func (p *discoveryProgress) line(frame int) string {
	frames := [...]string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
	label := "Loading cluster context"
	if current := p.stage.Load(); current != nil {
		label = *current
	}
	return frames[frame%len(frames)] + " " + label + "…"
}

// Only animate an interactive text session. Never emit cursor controls
// into JSON, a pipe or a redirected diagnostic stream.
func (p *discoveryProgress) animate(out *os.File) func() {
	stop, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(frameInterval)
		defer ticker.Stop()
		width, _, err := term.GetSize(int(out.Fd()))
		if err != nil || width < 46 {
			return
		}
		for frame := 0; ; frame++ {
			_, _ = fmt.Fprint(out, "\r\x1b[2K", p.line(frame))
			select {
			case <-stop:
				_, _ = fmt.Fprint(out, "\r\x1b[2K")
				return
			case <-ticker.C:
			}
		}
	}()
	return func() { close(stop); <-done }
}

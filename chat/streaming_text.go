package chat

import (
	"reflect"
	"strings"
	"time"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

// StreamingTextOptions configure a StreamingText.
type StreamingTextOptions struct {
	// Streaming shows the cursor after the text while more is coming.
	Streaming func() bool
	// Smooth reveals new text gradually instead of at once.
	Smooth bool
	// Rate is the smooth reveal speed in characters per second; zero means 80.
	Rate float64
}

// streamingFrame is how often a smooth reveal moves.
const streamingFrame = time.Second / 60

// StreamingText shows text that grows as it streams; reduced motion shows it at once.
func StreamingText[S ui.StringValue](text S, opts StreamingTextOptions) ui.Element {
	if core.IsNil(text) {
		panic("mujica: StreamingText requires non-nil text")
	}
	if opts.Rate < 0 {
		panic("mujica: StreamingText Rate must not be negative")
	}
	rate := opts.Rate
	if rate == 0 {
		rate = 80
	}
	read := core.Str(text)
	c, k := ui.Current(), core.Tokens()
	length := func(t string) float64 { return float64(utf8.RuneCountInString(t)) }
	last := ui.Untrack(read)
	shown, at := ui.NewSignal(length(last)), c.Now()
	var stop func()
	var step func()
	step = func() {
		stop = nil
		total, now := length(ui.Untrack(read)), c.Now()
		shown.Set(min(total, shown.Peek()+now.Sub(at).Seconds()*rate))
		at = now
		if shown.Peek() < total {
			stop = c.After(streamingFrame, step)
		}
	}
	ui.OnCleanup(func() {
		if stop != nil {
			stop()
		}
	})
	// A plain string never changes.
	if reflect.TypeOf(text).Kind() != reflect.String {
		ui.Watch(read, func(next, _ string) {
			if !strings.HasPrefix(next, last) {
				// Replaced text starts over from what it shares.
				shown.Set(min(shown.Peek(), length(streamingCommon(last, next))))
			}
			last = next
			switch {
			case !opts.Smooth || c.Preferences().ReduceMotion:
				shown.Set(length(next))
			case stop == nil && shown.Peek() < length(next):
				at = c.Now()
				stop = c.After(streamingFrame, step)
			}
		})
	}
	spans := func() []ui.Span {
		full := read()
		part := full
		if n := int(shown.Get()); opts.Smooth && !c.Preferences().ReduceMotion && n < utf8.RuneCountInString(full) {
			part = string([]rune(full)[:n])
		}
		out := []ui.Span{{Text: part}}
		if opts.Streaming != nil && opts.Streaming() {
			out = append(out, ui.Span{Text: "▍", Style: s.TextColor(k.AccentText)})
		}
		return out
	}
	return ui.Box().Label(read).Children(func() { ui.Spans(spans) })
}

// streamingCommon returns the longest common prefix of a and b, on rune boundaries.
func streamingCommon(a, b string) string {
	n := 0
	for n < len(a) && n < len(b) && a[n] == b[n] {
		n++
	}
	for n > 0 && n < len(a) && !utf8.RuneStart(a[n]) {
		n--
	}
	return a[:n]
}

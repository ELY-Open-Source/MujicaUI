package media

import (
	"log/slog"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// MediaRange is a span of a media timeline.
type MediaRange struct{ Start, End time.Duration }

// VideoScrubberOptions configure a VideoScrubber.
type VideoScrubberOptions struct {
	// Duration is the timeline's length; required and followed.
	Duration func() time.Duration
	// Buffered spans show as a lighter fill; followed.
	Buffered func() []MediaRange
	// Preview builds the hover slot's content for a time.
	Preview func(at time.Duration)
	// PreviewWidth, PreviewHeight size the slot; zero means 160×90.
	PreviewWidth, PreviewHeight float32
	// Step is one arrow press; zero means 5 seconds.
	Step time.Duration
	// Label names the timeline for assistive technology.
	Label string
}

// VideoScrubber sets pos by dragging, clicking, arrows, Home and End.
func VideoScrubber(pos *ui.Signal[time.Duration], opts VideoScrubberOptions) ui.Element {
	const bad = "mujica: VideoScrubber needs Duration > 0 and no negative Step or preview size"
	if opts.Duration == nil || opts.Step < 0 || opts.PreviewWidth < 0 || opts.PreviewHeight < 0 {
		panic(bad)
	}
	need(pos, "mujica: VideoScrubber requires non-nil value signal")
	ui.Effect(func() {
		at, dur := pos.Get(), opts.Duration()
		if dur <= 0 {
			panic(bad)
		}
		if at < 0 || at > dur {
			panic("mujica: VideoScrubber position outside 0..Duration")
		}
	})
	label := opts.Label
	if label == "" {
		label = core.Msg("video_scrubber.label")
	}
	return videoScrubber(pos, opts, func() string { return label }, nil)
}

// videoScrubber is the timeline without the checks; onUser runs after each user edit.
func videoScrubber(pos *ui.Signal[time.Duration], opts VideoScrubberOptions, label func() string, onUser func()) ui.Element {
	step := opts.Step
	if step == 0 {
		step = 5 * time.Second
	}
	pw, ph := opts.PreviewWidth, opts.PreviewHeight
	if pw == 0 {
		pw, ph = 160, 90
	}
	k := core.Tokens()
	// g maps a fraction of the duration to the track.
	g, h := input.SliderSetup(0, 1, 0, nil, false)
	spans := ui.NewMemoFunc(opt(opts.Buffered), slices.Equal[[]MediaRange])
	duration := ui.NewMemo(opts.Duration)
	secs := mirror(func() float64 { return pos.Get().Seconds() })
	length := func() float64 { return opts.Duration().Seconds() }
	msg := core.Msg("video_scrubber.label")
	named := func() string {
		if l := label(); l != "" {
			return l
		}
		return msg
	}
	root := ui.Box().Style(s.MinWidth(120), s.NoShrink(true))
	return root.Children(func() {
		var bar ui.Element
		hover, over := ui.NewSignal(float32(0)), ui.NewSignal(false)
		bar = ui.SliderBase(secs, 0.0, length, ui.SliderOptions{Step: step.Seconds()}).FocusRing(false).Label(named)
		bar.Style(s.Height(h), s.Padding(0, input.SliderThumb/2), s.Cursor(s.CursorPointer))
		bar.OnChange(func() {
			dur := opts.Duration()
			next := secs.Peek()
			to := max(0, min(dur, time.Duration(next*float64(time.Second)).Round(time.Millisecond)))
			if next == dur.Seconds() {
				to = dur
			}
			if to != pos.Peek() {
				pos.Set(to)
				slog.Debug("mujica: video_scrubber seek", "pos", to)
				root.SetChanged()
				if onUser != nil {
					onUser()
				}
			}
		})
		bar.OnHover(over.Set).OnPointerMove(func(x, _ float32) { hover.Set(x) })
		width := bar.Size()
		bar.Draw(func(p *ui.Painter, r ui.Rect) {
			dur := duration.Peek()
			frac := func(d time.Duration) float32 { return g.X(r, float64(d)/float64(dur)) }
			y := r.Y + g.TrackY
			x0, x := g.X(r, 0), g.X(r, secs.Peek()/dur.Seconds())
			input.SliderTrackPaint(p, r, g, k, nil, 0, x0, x0)
			// Buffered spans fill the rail under the played part.
			for _, b := range spans.Peek() {
				b0, b1 := frac(b.Start), frac(b.End)
				p.Fill(ui.Rect{X: b0, Y: y - input.SliderTrack/2, W: b1 - b0, H: input.SliderTrack}, k.TextMuted.Alpha(0.45), 0)
			}
			p.Fill(ui.Rect{X: x0, Y: y - input.SliderTrack/2, W: x - x0, H: input.SliderTrack}, k.AccentText, 0)
			input.SliderThumbPaint(p, k, x, y, p.Hovered(), bar.FocusVisible())
		})
		ui.Effect(func() {
			secs.Get()
			spans.Get()
			duration.Get()
			bar.Repaint()
		})
		at := func() time.Duration {
			w, dur := width.Get().Width, opts.Duration()
			t := time.Duration(float64((hover.Get()-input.SliderThumb/2)/max(w-input.SliderThumb, 1)) * float64(dur))
			return max(0, min(dur, t))
		}
		ui.Show(over.Get, func() {
			scrubberHover(k, func() float32 { return width.Get().Width }, g, h-g.TrackY, at, opts, pw, ph)
		})
	})
}

// scrubberHover shows hover time and preview slot above the track.
func scrubberHover(k theme.Tokens, width func() float32, g input.SliderGeom, under float32, at func() time.Duration, opts VideoScrubberOptions, pw, ph float32) {
	w := pw
	if opts.Preview == nil {
		w = 64
	}
	left := func() float32 {
		x := g.X(ui.Rect{W: width()}, float64(at())/float64(opts.Duration()))
		return max(0, min(width()-w, x-w/2))
	}
	panel := ui.Column().PassThrough(true)
	panel.Style(core.OverlayStyle(), s.Position(s.Absolute), s.Left(left), s.Bottom(under+input.SliderThumb),
		s.Width(w), s.Padding(4), s.Gap(4), s.Align(s.Center))
	panel.Children(func() {
		if opts.Preview != nil {
			ui.Box().Style(s.Size(s.Length(pw-8), s.Length(ph)), s.Overflow(s.Clip), s.Radius(theme.ControlRadius), s.Background(k.Background)).Children(func() {
				ui.DynamicOn(at, opts.Preview)
			})
		}
		ui.Text(func() string { return core.MediaClock(at()) }).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.FontFeatures("tnum"), s.SingleLine(true))
	})
}

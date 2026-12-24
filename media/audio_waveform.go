package media

import (
	"log/slog"
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// AudioWaveformOptions configure an AudioWaveform.
type AudioWaveformOptions struct {
	// Duration is the audio's length, followed; required when data is ready.
	Duration func() time.Duration
	// Position draws the played part; OnSeek reports clicks and arrows.
	Position func() time.Duration
	OnSeek   func(time.Duration)
	// Selection, when set, is chosen by dragging or Shift+arrows.
	Selection *ui.Signal[MediaRange]
	// Height is the chart's height; zero means 96.
	Height float32
	Status func() data.DataStatus
	Error  func() string
	Label  string
}

// waveformPeaks caches column peaks until data or width change.
type waveformPeaks struct {
	first *float32
	n     int
	cols  int
	peaks []float32
}

type waveformPress struct {
	on, dragged bool
	x           float32
}

// waveformBuckets counts peak rebuilds, for tests.
var waveformBuckets int

// AudioWaveform draws samples with played part and selectable range.
func AudioWaveform[V ui.ListValue[float32]](samples V, opts AudioWaveformOptions) ui.Element {
	const negative = "mujica: AudioWaveform Height and Position must not be negative"
	h := opts.Height
	if h < 0 {
		panic(negative)
	}
	if h == 0 {
		h = 96
	}
	need(samples, "mujica: AudioWaveform requires non-nil samples")
	read := core.List[float32](samples)
	k := core.Tokens()
	label := opts.Label
	if label == "" {
		label = core.Msg("audio_waveform.label")
	}
	e := ui.Box().Focusable().Label(label)
	e.Style(s.Height(h), s.MinWidth(120), s.Radius(theme.ControlRadius), s.Background(k.Surface), s.BorderWidth(theme.BorderWidth),
		s.BorderColor(k.Border), s.Cursor(s.CursorText))
	state := mediaChartState(e, opts.Status, opts.Error, func() bool { return len(read()) == 0 }, "audio_waveform.empty")
	position, duration := opt(opts.Position), opt(opts.Duration)
	sel := func() MediaRange {
		if opts.Selection == nil {
			return MediaRange{}
		}
		return opts.Selection.Get()
	}
	// timing checks what a ready chart needs.
	timing := ui.NewMemo(func() [2]time.Duration {
		pos, dur := position(), duration()
		if pos < 0 {
			panic(negative)
		}
		if state.Get() != chartReady {
			return [2]time.Duration{}
		}
		if dur <= 0 || opts.OnSeek == nil || pos > dur {
			panic("mujica: AudioWaveform needs Duration > 0, OnSeek and Position <= Duration")
		}
		if v := sel(); v.Start < 0 || v.End < v.Start || v.End > dur {
			panic("mujica: AudioWaveform Selection outside 0..Duration")
		}
		return [2]time.Duration{pos, dur}
	})
	mediaChartDescription(e, state, opts.Error, "audio_waveform.empty", func() string {
		t := timing.Get()
		return core.MediaClock(t[0]) + " / " + core.MediaClock(t[1])
	})
	width := e.Size()
	cache := waveformPeaks{}
	peaks := ui.NewMemoFunc(func() []float32 {
		cols, all := int(width.Get().Width), read()
		if cols <= 0 || state.Get() != chartReady {
			return nil
		}
		if cache.first != &all[0] || cache.n != len(all) || cache.cols != cols {
			cache = waveformPeaks{&all[0], len(all), cols, waveformBucket(all, cols)}
		}
		return cache.peaks
	}, nil)
	waveformInput(e, state, timing, opts)
	e.Draw(func(p *ui.Painter, r ui.Rect) {
		if state.Peek() != chartReady {
			return
		}
		t, v := timing.Peek(), MediaRange{}
		if opts.Selection != nil {
			v = opts.Selection.Peek()
		}
		dur := float32(t[1])
		mid := r.Y + r.H/2
		amp := r.H/2 - 6
		if v.End > v.Start {
			x0, x1 := r.X+r.W*float32(v.Start)/dur, r.X+r.W*float32(v.End)/dur
			p.Fill(ui.Rect{X: x0, Y: r.Y, W: x1 - x0, H: r.H}, k.Selection, 0)
			p.Fill(ui.Rect{X: x0, Y: r.Y, W: 1, H: r.H}, k.AccentText, 0)
			p.Fill(ui.Rect{X: x1 - 1, Y: r.Y, W: 1, H: r.H}, k.AccentText, 0)
		}
		played := r.X + r.W*float32(t[0])/dur
		cols := peaks.Peek()
		for i, pk := range cols {
			x := r.X + r.W*float32(i)/float32(len(cols))
			col := k.TextMuted
			if x < played {
				col = k.AccentText
			}
			ph := max(1, amp*pk)
			p.Fill(ui.Rect{X: x, Y: mid - ph, W: max(1, r.W/float32(len(cols))-0.5), H: 2 * ph}, col, 0)
		}
		px := played
		p.Fill(ui.Rect{X: px - 1, Y: r.Y, W: 2, H: r.H}, k.Text, 0)
		p.FillPath(internal.Diamond(px, r.Y+5, 8), k.Text)
	})
	ui.Effect(func() {
		peaks.Get()
		timing.Get()
		sel()
		e.Repaint()
	})
	return e
}

// waveformBucket returns the largest magnitude in each of cols spans.
func waveformBucket(samples []float32, cols int) []float32 {
	waveformBuckets++
	peaks := make([]float32, cols)
	for i, v := range samples {
		col := i * cols / len(samples)
		peaks[col] = max(peaks[col], float32(math.Abs(float64(v))))
	}
	return peaks
}

// waveformInput seeks and selects by pointer and keys.
func waveformInput(e ui.Element, state *ui.Memo[chartState], timing *ui.Memo[[2]time.Duration], opts AudioWaveformOptions) {
	at := func(x float32) time.Duration {
		f := max(0, min(1, x/max(1, e.Bounds().W)))
		return time.Duration(float64(f) * float64(timing.Peek()[1])).Round(time.Millisecond)
	}
	seek := func(t time.Duration) {
		t = max(0, min(timing.Peek()[1], t))
		slog.Debug("mujica: audio_waveform seek", "pos", t)
		opts.OnSeek(t)
	}
	sel := opts.Selection
	pick := func(v MediaRange) {
		if v != sel.Peek() {
			sel.Set(v)
			slog.Debug("mujica: audio_waveform select", "start", v.Start, "end", v.End)
			e.SetChanged()
		}
	}
	press := waveformPress{}
	e.OnPointer(func(ev ui.PointerEvent) {
		if ev.Button != 0 || state.Peek() != chartReady {
			return
		}
		switch ev.Kind {
		case ui.PointerPress:
			press = waveformPress{on: true, x: ev.X}
		case ui.PointerMove:
			if press.on && sel != nil && (press.dragged || math.Abs(float64(ev.X-press.x)) > 3) {
				press.dragged = true
				a, b := at(press.x), at(ev.X)
				pick(MediaRange{min(a, b), max(a, b)})
			}
		case ui.PointerRelease:
			if press.on && !press.dragged {
				seek(at(press.x))
			}
			press = waveformPress{}
		case ui.PointerCancel:
			press = waveformPress{}
		}
	})
	const step = 5 * time.Second
	e.OnKey(func(ev ui.KeyEvent) bool {
		if state.Peek() != chartReady {
			return false
		}
		t := timing.Peek()
		switch {
		case ev.Mods == 0 && ev.Key == ui.KeyLeft:
			seek(t[0] - step)
		case ev.Mods == 0 && ev.Key == ui.KeyRight:
			seek(t[0] + step)
		case sel != nil && ev.Mods == ui.Shift && ev.Key == ui.KeyRight:
			pick(waveformExtend(sel.Peek(), t[0], step, t[1]))
		case sel != nil && ev.Mods == ui.Shift && ev.Key == ui.KeyLeft:
			pick(waveformExtend(sel.Peek(), t[0], -step, t[1]))
		case sel != nil && ev.Mods == 0 && ev.Key == ui.KeyEscape:
			pick(MediaRange{})
		default:
			return false
		}
		return true
	})
}

// waveformExtend starts a selection at pos or moves its end.
func waveformExtend(v MediaRange, pos, d, dur time.Duration) MediaRange {
	if v.End <= v.Start {
		v = MediaRange{pos, pos}
	}
	v.End = max(v.Start, min(dur, v.End+d))
	return v
}

package media

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// AudioSpectrumOptions configure an AudioSpectrum.
type AudioSpectrumOptions struct {
	// Height is the chart's height; zero means 120.
	Height float32
	// BandLabel names band i in the readout; nil numbers them.
	BandLabel func(i int) string
	// Status and Error follow and show loading and failure at one size.
	Status func() data.DataStatus
	Error  func() string
	// Label names the chart for assistive technology.
	Label string
}

// AudioSpectrum draws caller bands as bars; it never animates itself.
func AudioSpectrum[V ui.ListValue[float32]](bands V, opts AudioSpectrumOptions) ui.Element {
	h := opts.Height
	if h < 0 {
		panic("mujica: AudioSpectrum Height must not be negative")
	}
	if h == 0 {
		h = 120
	}
	need(bands, "mujica: AudioSpectrum requires non-nil bands")
	values := checked(core.List[float32](bands), func(all []float32) {
		for _, b := range all {
			if b < 0 || b > 1 || math.IsNaN(float64(b)) {
				panic("mujica: AudioSpectrum band outside 0..1")
			}
		}
	})
	ui.Untrack(values.Get)
	k := core.Tokens()
	label := opts.Label
	if label == "" {
		label = core.Msg("audio_spectrum.label")
	}
	e := ui.Box().Focusable().Label(label)
	e.Style(s.Height(h), s.MinWidth(120), s.Radius(theme.ControlRadius), s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border))
	state := mediaChartState(e, opts.Status, opts.Error, func() bool { return len(values.Get()) == 0 }, "audio_spectrum.empty")
	cur := ui.NewSignal(-1)
	// at is the chosen band inside the bands there are now.
	at := func() int { return min(cur.Get(), len(values.Get())-1) }
	band := core.Msg("audio_spectrum.band")
	name := func(i int) string {
		if opts.BandLabel != nil {
			return opts.BandLabel(i)
		}
		return fmt.Sprintf(band, i+1)
	}
	readout := func() string {
		if i := at(); i >= 0 && state.Get() == chartReady {
			return spectrumReadout(name(i), values.Get()[i])
		}
		return ""
	}
	mediaChartDescription(e, state, opts.Error, "audio_spectrum.empty", readout)
	c := ui.Current()
	e.OnKey(func(ev ui.KeyEvent) bool {
		n := len(values.Peek())
		if ev.Mods != 0 || state.Peek() != chartReady || n == 0 {
			return false
		}
		i := min(cur.Peek(), n-1)
		next, ok := chartCursor(ev.Key, i, n)
		if !ok {
			return false
		}
		cur.Set(next)
		if next != i {
			c.Announce(spectrumReadout(name(next), values.Peek()[next]))
		}
		return true
	})
	size := core.FontSize(theme.CaptionSize)
	e.Draw(func(p *ui.Painter, r ui.Rect) {
		all := values.Peek()
		if state.Peek() != chartReady {
			return
		}
		pad := float32(8)
		w := (r.W - 2*pad) / float32(len(all))
		base := r.Y + r.H - pad
		sel := min(cur.Peek(), len(all)-1)
		for i, b := range all {
			x := r.X + pad + float32(i)*w
			bh := (r.H - 2*pad - 16) * b
			col := k.AccentText
			if i == sel {
				col = k.Text
			}
			p.Fill(ui.Rect{X: x + 1, Y: base - bh, W: max(1, w-2), H: bh}, col, 0)
		}
		p.Fill(ui.Rect{X: r.X + pad, Y: base, W: r.W - 2*pad, H: 1}, k.Border, 0)
		if sel >= 0 {
			x := r.X + pad + float32(sel)*w
			p.StrokeDashed(ui.Rect{X: x, Y: r.Y + pad, W: w, H: base - r.Y - pad}, k.TextMuted, 0, 1)
			p.Text(p.ShapeText(spectrumReadout(name(sel), all[sel]), s.FontSize(size), 0), r.X+pad, r.Y+4, k.Text)
		}
	})
	ui.Effect(func() {
		values.Get()
		state.Get()
		cur.Get()
		e.Repaint()
	})
	return e
}

func spectrumReadout(name string, v float32) string {
	return fmt.Sprintf("%s: %d%%", name, int(math.Round(float64(v*100))))
}

// chartCursor moves i among n by arrows, Home and End.
func chartCursor(key ui.Key, i, n int) (int, bool) {
	switch key {
	case ui.KeyRight:
		return min(n-1, i+1), true
	case ui.KeyLeft:
		return max(0, i-1), true
	case ui.KeyHome:
		return 0, true
	case ui.KeyEnd:
		return n - 1, true
	}
	return i, false
}

type chartState int

const (
	chartReady chartState = iota
	chartLoading
	chartFailed
	chartEmpty
)

// mediaChartState fills e with a loading, error or empty state.
func mediaChartState(e ui.Element, status func() data.DataStatus, errText func() string, empty func() bool, emptyKey string) *ui.Memo[chartState] {
	read, message := opt(status), opt(errText)
	state := ui.NewMemo(func() chartState {
		st := read()
		switch {
		case st == data.DataLoading:
			return chartLoading
		case st == data.DataFailed:
			if message() == "" {
				panic("mujica: a failed media chart needs Error")
			}
			return chartFailed
		case st != data.DataReady:
			panic(fmt.Sprintf("mujica: media chart Status %d is not Ready, Loading or Failed", st))
		case empty():
			return chartEmpty
		}
		return chartReady
	})
	k, none := core.Tokens(), core.Msg(emptyKey)
	e.Style(s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		ui.DynamicOn(state.Get, func(st chartState) {
			switch st {
			case chartLoading:
				core.Spinner(core.SpinnerOptions{ShowLabel: true})
			case chartFailed:
				ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
					ui.Icon(icons.Must("circle-alert")).Style(s.Size(16, 16), s.TextColor(k.Danger))
					ui.Text(message).Style(s.TextColor(k.Danger), s.MaxLines(2))
				})
			case chartEmpty:
				ui.Text(none).Style(s.TextColor(k.TextMuted))
			}
		})
	})
	return state
}

// mediaChartDescription tells the state of a chart, or ready's readout.
func mediaChartDescription(e ui.Element, state *ui.Memo[chartState], errText func() string, emptyKey string, ready func() string) {
	message, none := opt(errText), core.Msg(emptyKey)
	e.Description(func() string {
		switch state.Get() {
		case chartFailed:
			return message()
		case chartEmpty:
			return none
		case chartReady:
			return ready()
		}
		return ""
	})
}

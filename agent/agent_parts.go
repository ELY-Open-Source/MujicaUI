package agent

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// AgentState is an agent or step state; zero is pending.
type AgentState int

const (
	AgentPending AgentState = iota
	AgentPlanning
	AgentRunning
	AgentWaiting
	AgentDone
	AgentFailed
	AgentSkipped
)

func (v AgentState) String() string {
	switch v {
	case AgentPending:
		return "pending"
	case AgentPlanning:
		return "planning"
	case AgentRunning:
		return "running"
	case AgentWaiting:
		return "waiting"
	case AgentDone:
		return "done"
	case AgentFailed:
		return "failed"
	case AgentSkipped:
		return "skipped"
	}
	panic(fmt.Sprintf("mujica: unknown AgentState %d", int(v)))
}

// agentTone returns the color and icon marking s.
func agentTone(k theme.Tokens, v AgentState) (s.Color, *ui.SVG) {
	switch v {
	case AgentPlanning:
		return k.Info, icons.Must("list")
	case AgentRunning:
		return k.AccentText, icons.Must("loader-circle")
	case AgentWaiting:
		return k.Warning, icons.Must("clock")
	case AgentDone:
		return k.Success, icons.Must("circle-check")
	case AgentFailed:
		return k.Danger, icons.Must("circle-x")
	case AgentSkipped:
		return k.TextMuted, icons.Must("ban")
	}
	return k.TextMuted, icons.Must("circle")
}

// agentMark draws state, followed; running spins unless still.
func agentMark(state func() AgentState, size float32, still bool) ui.Element {
	k := core.Tokens()
	running := core.Msg("agent_status.running")
	return ui.Box().Style(s.NoShrink(true)).Children(func() {
		ui.DynamicOn(state, func(v AgentState) {
			tone, icon := agentTone(k, v)
			if v == AgentRunning && !still {
				core.Spinner(core.SpinnerOptions{Size: size, Color: tone, Label: func() string { return running }})
				return
			}
			ui.Icon(icon).Style(s.Width(size), s.Height(size), s.TextColor(tone), s.NoShrink(true))
		})
	})
}

// agentFixed is agentMark for one state.
func agentFixed(v AgentState, size float32, still bool) ui.Element {
	return agentMark(func() AgentState { return v }, size, still)
}

// agentWord is the built-in word for s.
func agentWord(v AgentState) string { return core.Msg("agent_status." + v.String()) }

// AgentDuration formats d like "320 ms" or "4.2 s".
func AgentDuration(d time.Duration) string {
	if d < 0 {
		panic(fmt.Sprintf("mujica: negative duration %v", d))
	}
	switch {
	case d < time.Second:
		return fmt.Sprintf("%d ms", d.Milliseconds())
	case d < time.Minute:
		return fmt.Sprintf("%.1f s", d.Seconds())
	case d < time.Hour:
		return fmt.Sprintf("%d m %02d s", int(d.Minutes()), int(d.Seconds())%60)
	}
	return fmt.Sprintf("%d h %02d m", int(d.Hours()), int(d.Minutes())%60)
}

// AgentCard is the bordered surface every agent card sits on.
func AgentCard() ui.Element {
	k := core.Tokens()
	u := core.Density().Unit()
	return ui.Column().Style(s.NoShrink(true), s.Padding(u*3), s.Gap(u*2), s.Radius(theme.CardRadius),
		s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border))
}

// AgentCaption is small muted text.
func AgentCaption[V ui.StringValue](text V) ui.Element {
	return ui.Text(text).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(core.Tokens().TextMuted))
}

// agentWell is the look of a sunken monospace well.
func agentWell(maxHeight float32) s.Attr {
	k := core.Tokens()
	u := core.Density().Unit()
	return s.Of(s.Shrink(1), s.MaxHeight(maxHeight), s.Padding(u*2, u*3), s.Radius(theme.ControlRadius),
		s.Background(k.Background), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border), s.Font(theme.MonoFont),
		s.FontSize(core.FontSize(theme.CaptionSize+1)))
}

// AgentWellRows builds a row for each item in a well.
func AgentWellRows[T any, K comparable, V ui.ListValue[T]](items V, key func(T) K, row func(item T), maxHeight float32) ui.Element {
	return AgentRows(items, key, row).Style(agentWell(maxHeight))
}

// AgentRows builds scrolling rows, only those in view.
func AgentRows[T any, K comparable, V ui.ListValue[T]](items V, key func(T) K, row func(item T)) ui.Element {
	read := core.List[T](items)
	if read == nil {
		panic("mujica: AgentRows requires non-nil items")
	}
	if key == nil {
		panic("mujica: AgentRows requires non-nil key")
	}
	if row == nil {
		panic("mujica: AgentRows requires non-nil row")
	}
	all := func() []T {
		v := read()
		core.Unique(v, key, "mujica: AgentRows")
		return v
	}
	return ui.List(all, key, func(it T, _ ui.ListRow) { row(it) }).Element
}

// agentNumbered is a value with its place, the key of rows that are only lines.
type agentNumbered[T comparable] struct {
	n int
	v T
}

func agentNumber[T comparable](in []T) []agentNumbered[T] {
	out := make([]agentNumbered[T], len(in))
	for i, v := range in {
		out[i] = agentNumbered[T]{i, v}
	}
	return out
}

func agentPlace[T comparable](v agentNumbered[T]) int { return v.n }

// agentByID lists the ids of items and reads each by id, so that its row is kept as it changes.
func agentByID[T any](read func() []T, id func(T) string) (ids func() []string, at func(string) func() T) {
	type table struct {
		ids  []string
		byID map[string]T
	}
	all := ui.NewMemoFunc(func() table {
		v := read()
		t := table{make([]string, len(v)), make(map[string]T, len(v))}
		for i, it := range v {
			t.ids[i] = id(it)
			t.byID[t.ids[i]] = it
		}
		return t
	}, nil)
	ids = func() []string { return all.Get().ids }
	at = func(key string) func() T {
		var last T
		return func() T {
			if it, ok := all.Get().byID[key]; ok {
				last = it
			}
			return last
		}
	}
	return ids, at
}

func agentSame(id string) string { return id }

// agentPrettyJSON indents valid JSON; anything else comes back unchanged.
func agentPrettyJSON(s string) string {
	var b bytes.Buffer
	if json.Indent(&b, []byte(s), "", "  ") != nil {
		return s
	}
	return b.String()
}

// agentTokenColor colors a highlight token from the theme.
func agentTokenColor(k theme.Tokens, kind internal.TokenKind) s.Color {
	switch kind {
	case internal.TokKeyword:
		return k.AccentText
	case internal.TokString:
		return k.Success
	case internal.TokNumber, internal.TokType:
		return k.Info
	case internal.TokComment, internal.TokPunct:
		return k.TextMuted
	}
	return k.Text
}

// agentLine is one line of code and whether it starts inside a block comment.
type agentLine struct {
	text string
	open bool
}

func agentLines(language, text string) []agentLine {
	lines := internal.SplitLines(text)
	out := make([]agentLine, len(lines))
	block := false
	for i, line := range lines {
		out[i] = agentLine{line, block}
		_, block = internal.Highlight(language, line, block)
	}
	return out
}

// agentCodeLine builds one highlighted line of language.
func agentCodeLine(language string, line agentLine) {
	k := core.Tokens()
	toks, _ := internal.Highlight(language, line.text, line.open)
	spans := make([]ui.Span, 0, len(toks))
	for _, t := range toks {
		spans = append(spans, ui.Span{Text: t.Text, Style: s.TextColor(agentTokenColor(k, t.Kind))})
	}
	if len(spans) == 0 {
		spans = append(spans, ui.Span{Text: " "})
	}
	ui.RichText(func() { ui.Spans(spans) })
}

// AgentCode shows highlighted text in a capped well.
func AgentCode[V ui.StringValue](language string, text V, maxHeight float32) ui.Element {
	if core.IsNil(text) {
		panic("mujica: AgentCode requires non-nil text")
	}
	read := core.Str(text)
	lines := ui.NewMemoFunc(func() []agentNumbered[agentLine] { return agentNumber(agentLines(language, read())) }, nil)
	return ui.Column().Style(s.Shrink(1)).Children(func() {
		AgentWellRows(lines.Get, agentPlace[agentLine], func(l agentNumbered[agentLine]) { agentCodeLine(language, l.v) }, maxHeight)
	})
}

// agentAnsiColor maps a terminal color onto the theme.
func agentAnsiColor(k theme.Tokens, a internal.AnsiColor, fallback s.Color) s.Color {
	switch a.Kind {
	case internal.AnsiRGB:
		return s.RGB(a.R, a.G, a.B)
	case internal.AnsiIndexed:
		switch a.Index % 8 {
		case 0:
			return k.TextMuted
		case 1:
			return k.Danger
		case 2:
			return k.Success
		case 3:
			return k.Warning
		case 4, 6:
			return k.Info
		case 5:
			return k.AccentText
		case 7:
			return k.Text
		}
	}
	return fallback
}

// agentAnsiSpans turns parsed terminal spans into rich text spans.
func agentAnsiSpans(k theme.Tokens, in []internal.AnsiSpan) []ui.Span {
	out := make([]ui.Span, 0, len(in)+1)
	for _, v := range in {
		fg := agentAnsiColor(k, v.Style.FG, k.Text)
		bg := agentAnsiColor(k, v.Style.BG, s.Transparent)
		if v.Style.Inverse {
			fg, bg = agentAnsiColor(k, v.Style.BG, k.Background), fg
		}
		if v.Style.Dim {
			fg = fg.Alpha(0.7)
		}
		look := s.Of(s.TextColor(fg), s.Background(bg), s.Italic(v.Style.Italic), s.Underline(v.Style.Underline),
			s.Strikethrough(v.Style.Strike))
		if v.Style.Bold {
			look = s.Of(look, s.FontWeight(700))
		}
		out = append(out, ui.Span{Text: v.Text, Style: look})
	}
	if len(out) == 0 {
		out = append(out, ui.Span{Text: " "})
	}
	return out
}

// agentBar is a thin progress bar named label.
func agentBar[V ui.StringValue](value func() float64, label V) ui.Element {
	frac := ui.NewMemo(func() float64 {
		v := value()
		if v < 0 || v > 1 || v != v {
			panic(fmt.Sprintf("mujica: progress %v outside 0..1", v))
		}
		return v
	})
	k := core.Tokens()
	bar := ui.Box().Style(s.Width(s.Fill), s.Height(4), s.NoShrink(true)).Role(ui.RoleProgress).Label(label)
	bar.Draw(func(p *ui.Painter, r ui.Rect) {
		p.Fill(r, k.Border, 2)
		if f := frac.Peek(); f > 0 {
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * float32(f), H: r.H}, k.AccentText, 2)
		}
	})
	ui.Effect(func() {
		frac.Get()
		bar.Repaint()
	})
	return bar
}

// AgentToggle is a small text button; its label and icon follow.
func AgentToggle[L, I ui.StringValue](label L, icon I, onClick func()) ui.Element {
	if core.IsNil(label) {
		panic("mujica: AgentToggle requires non-nil label")
	}
	if onClick == nil {
		panic("mujica: AgentToggle requires non-nil onClick")
	}
	k := core.Tokens()
	u := core.Density().Unit()
	name := core.Str(icon)
	b := ui.ButtonBase().Style(s.MinHeight(theme.MinHitSize), s.MinWidth(theme.MinHitSize), s.Padding(0, u*2), s.Gap(u),
		s.Radius(theme.ControlRadius), s.TextColor(k.AccentText), s.Hover(s.Background(k.SurfaceHover))).OnClick(onClick)
	return b.Children(func() {
		ui.DynamicOn(name, func(v string) {
			if v != "" {
				ui.Icon(icons.Must(v)).Style(s.Size(14, 14))
			}
		})
		ui.Text(label).Style(s.FontSize(core.FontSize(theme.CaptionSize+1)), s.SingleLine(true))
	})
}

// agentSnap rounds v to a quarter of a physical pixel, so that thin strokes stay sharp.
func agentSnap(p *ui.Painter, v float32) float32 {
	g := 4 * p.Scale()
	return float32(math.Round(float64(v*g))) / g
}

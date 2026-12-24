package chat

import (
	"fmt"
	"log/slog"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/overlay"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// Source is a document an answer cites.
type Source struct {
	// Title and URL are required.
	Title, URL string
	Site       string
	Snippet    string
	Published  time.Time
}

// CitationState links citations and sources through caller-owned state; the zero value is ready, and it must not be copied once used.
type CitationState struct {
	// Active selects a 1-based source; zero clears selection.
	Active ui.Signal[int]
	hover  ui.Signal[int]
	owner  uint64
	// locate counts the badge clicks, so that the sources scroll again to the same one.
	locate ui.Signal[uint64]
}

// lit reports whether source n is chosen or hovered anywhere.
func (st *CitationState) lit(n int) bool {
	active, hover := st.Active.Get(), st.hover.Get()
	return n > 0 && (active == n || hover == n)
}

// track makes e light source n while the pointer is on it; it takes e's OnHover.
func (st *CitationState) track(e ui.Element, n int) {
	id := e.ID()
	leave := func() {
		if st.owner == id {
			st.owner = 0
			st.hover.Set(0)
		}
	}
	off := core.Disabled(e)
	e.OnHover(func(in bool) {
		if in && !off() {
			st.owner = id
			st.hover.Set(n)
		} else {
			leave()
		}
	})
	ui.OnCleanup(leave)
}

// citationPreviewDelay sets the hover and focus wait.
const citationPreviewDelay = 500 * time.Millisecond

// CitationBadge previews and locates a numbered source.
func CitationBadge(n int, src Source, st *CitationState) ui.Element {
	if n < 1 || st == nil || src.Title == "" || src.URL == "" {
		panic("mujica: CitationBadge needs n >= 1, a state and a Source with Title and URL")
	}
	k := core.Tokens()
	label := fmt.Sprintf(core.Msg("citation_badge.label"), n, src.Title)
	lit := func() bool { return st.lit(n) }
	b := ui.ButtonBase().Style(s.MinWidth(theme.MinHitSize), s.MinHeight(theme.MinHitSize), s.Padding(0, 4), s.Radius(theme.ControlRadius),
		s.Background(k.SurfaceHover), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border), s.TextColor(k.TextMuted), core.ColorFade,
		s.When(lit, s.Background(k.Selection), s.BorderColor(k.AccentText), s.TextColor(k.AccentText))).Label(label)
	st.track(b, n)
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		if ui.Untrack(lit) {
			p.Fill(ui.Rect{X: r.X + 4, Y: r.Y + r.H - 4, W: r.W - 8, H: 2}, k.AccentText, 0)
		}
	})
	ui.Effect(func() {
		lit()
		b.Repaint()
	})
	b.OnClick(func() {
		changed := st.Active.Peek() != n
		st.Active.Set(n)
		st.locate.Set(st.locate.Peek() + 1)
		slog.Debug("mujica: citation_badge activate", "n", n)
		if changed {
			b.SetChanged()
		}
	})
	b.Children(func() {
		ui.Text(fmt.Sprint(n)).Style(s.FontSize(core.FontSize(theme.CaptionSize-1)), s.FontFeatures("tnum"), s.FontWeight(600), s.SingleLine(true))
	})
	overlay.HoverCard(b, overlay.HoverCardOptions{OpenDelay: citationPreviewDelay, CloseDelay: time.Millisecond, Width: 300,
		Label: core.Msg("citation_badge.preview")}, func() { sourceSummary(n, src) })
	return b
}

// sourceSummary shows a source's number, site, title, time and snippet.
func sourceSummary(n int, src Source) {
	k := core.Tokens()
	u := core.Density().Unit()
	small := core.FontSize(theme.CaptionSize)
	muted := s.Of(s.FontSize(small), s.TextColor(k.TextMuted))
	ui.Column().Style(s.Gap(u), s.MinWidth(0), s.Grow(1)).Children(func() {
		ui.Row().Style(s.Gap(u*2), s.Align(s.Center)).Children(func() {
			ui.Text(fmt.Sprintf("[%d]", n)).Style(s.FontSize(small), s.FontFeatures("tnum"), s.TextColor(k.AccentText), s.SingleLine(true))
			site := src.Site
			if site == "" {
				site = src.URL
			}
			ui.Text(site).Style(muted, s.SingleLine(true), s.Shrink(1), s.MinWidth(0))
			if !src.Published.IsZero() {
				ui.Text(src.Published.Format("2006-01-02")).Style(muted, s.FontFeatures("tnum"), s.SingleLine(true))
			}
		})
		ui.Text(src.Title).Style(s.FontWeight(600), s.MaxLines(2))
		if src.Snippet != "" {
			ui.Text(src.Snippet).Style(muted, s.MaxLines(3))
		}
	})
}

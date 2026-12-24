package diagram

import (
	"errors"
	"fmt"
	"log/slog"

	pele "github.com/Broderick-Westrope/pele-go"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/feedback"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// MermaidOptions configure a Mermaid.
type MermaidOptions struct {
	// Label names the diagram; empty takes the source's accTitle.
	Label string
}

// inputs are what a scene is made from.
type inputs struct {
	source string
	pal    palette
	size   float32
}

// drawn is a scene, or its error, and its source's length.
type drawn struct {
	bytes int
	sc    *scene
	err   error
}

// Mermaid draws Mermaid source in the window's colors, shrunk to fit.
func Mermaid[S ui.StringValue](source S, opts MermaidOptions) ui.Element {
	if core.IsNil(source) {
		if opts.Label != "" {
			panic(fmt.Sprintf("mujica: Mermaid %q requires non-nil source", opts.Label))
		}
		panic("mujica: Mermaid requires non-nil source")
	}
	read, size := core.Str(source), core.FontSize(theme.BodySize)
	in := ui.NewMemo(func() inputs { return inputs{source: read(), pal: tokens(core.Resolved()), size: size} })
	made := ui.NewMemoFunc(func() drawn {
		v := in.Get()
		sc, err := render(v.source, v.pal, v.size, "")
		return drawn{len(v.source), sc, err}
	}, nil)
	ui.Effect(func() { report(made.Get()) })
	root := ui.Column().Style(s.Width(s.Fill))
	return root.Children(func() {
		ui.Show(func() bool { return made.Get().err == nil },
			func() { drawing(made, opts.Label) },
			func() { failed(made) })
	})
}

// picture shows the scene, which a leaving branch keeps.
func drawing(made *ui.Memo[drawn], label string) {
	fallback := core.Msg("mermaid.label")
	last := &scene{}
	shown := func() *scene {
		if sc := made.Get().sc; sc != nil {
			last = sc
		}
		return last
	}
	name := func() string {
		if label != "" {
			return label
		}
		if title := shown().title; title != "" {
			return title
		}
		return fallback
	}
	box := ui.Box().Style(s.Width(s.Fill), s.MaxWidth(func() float32 { return shown().w }),
		s.AspectRatio(func() float32 {
			if sc := shown(); sc.h > 0 {
				return sc.w / sc.h
			}
			return 0
		})).Role(ui.RoleImage).Label(name)
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		if sc := made.Peek().sc; sc != nil {
			p.Clip(r, 0, func() { sc.paint(p, r) })
		}
	})
	ui.Effect(func() {
		made.Get()
		box.Repaint()
	})
}

// report logs one render, never the source.
func report(d drawn) {
	var pe *pele.Error
	switch {
	case d.err == nil:
		slog.Debug("mujica: mermaid drew", "bytes", d.bytes, "runs", len(d.sc.runs), "width", d.sc.w, "height", d.sc.h)
	case errors.As(d.err, &pe):
		slog.Debug("mujica: mermaid failed", "bytes", d.bytes, "code", pe.Code, "line", pe.Line, "column", pe.Column)
	default:
		slog.Debug("mujica: mermaid failed", "bytes", d.bytes, "code", "walk")
	}
}

// failed shows the error; Pele's gets its line and column.
func failed(made *ui.Memo[drawn]) {
	said := ""
	body := func() string {
		err := made.Get().err
		if err == nil {
			return said
		}
		said = err.Error()
		var pe *pele.Error
		if errors.As(err, &pe) && pe.Line > 0 {
			said = fmt.Sprintf("%d:%d %s", pe.Line, pe.Column, said)
		}
		return said
	}
	feedback.Alert(nil, body, feedback.AlertOptions{Severity: core.SeverityError, Title: core.Msg("mermaid.failed")})
}

// halo is where an outlined text's stroke is stamped.
var halo = [8][2]float32{{-1, 0}, {1, 0}, {0, -1}, {0, 1}, {-0.7, -0.7}, {0.7, -0.7}, {-0.7, 0.7}, {0.7, 0.7}}

// paint draws the scene scaled to r's width.
func (sc *scene) paint(p *ui.Painter, r ui.Rect) {
	k := r.W / sc.w
	view := ui.Scaling(k, k).Then(ui.Translation(r.X, r.Y))
	for _, run := range sc.runs {
		p.Transform(run.t.Then(view), func() {
			for _, m := range run.marks {
				switch {
				case m.text != nil && m.halo > 0:
					for _, at := range halo {
						p.TextSpans(m.text, m.spans, m.x+at[0]*m.halo, m.y+at[1]*m.halo, m.fill)
					}
				case m.text != nil:
					p.TextSpans(m.text, m.spans, m.x, m.y, m.fill)
				default:
					if m.fill.A > 0 {
						p.FillPath(m.path, m.fill)
					}
					if m.stroke.A > 0 {
						p.StrokePath(m.path, m.width, m.stroke)
					}
				}
			}
		})
	}
}

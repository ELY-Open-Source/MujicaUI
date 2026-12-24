package agent

import (
	"fmt"
	"log/slog"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// MultiFileDiffReviewOptions configure a MultiFileDiffReview.
type MultiFileDiffReviewOptions struct {
	// Height is 420 DIPs when zero.
	Height float32
}

// MultiFileDiffReview reviews many file changes, one diff at a time.
func MultiFileDiffReview[V ui.ListValue[FileChange]](decisions *ui.Signal[[]FileDecision], files V, opts MultiFileDiffReviewOptions) ui.Element {
	const need = "mujica: MultiFileDiffReview needs one decision per file"
	read := core.List[FileChange](files)
	if decisions == nil || read == nil {
		panic(need)
	}
	if opts.Height < 0 {
		panic("mujica: MultiFileDiffReview Height is negative")
	}
	h := opts.Height
	if h == 0 {
		h = 420
	}
	type review struct {
		files    []FileChange
		places   map[string]int
		reviewed int
		done     []FileDecision
	}
	all := ui.NewMemoFunc(func() review {
		v := review{files: read(), done: decisions.Get()}
		if len(v.done) != len(v.files) {
			panic(need)
		}
		v.places = make(map[string]int, len(v.files))
		for i, f := range v.files {
			if _, twin := v.places[f.Path]; f.Path == "" || twin {
				panic(fmt.Sprintf("mujica: MultiFileDiffReview file %d needs a unique Path", i))
			}
			v.places[f.Path] = i
			v.reviewed += agentB2I(v.done[i] != FilePending)
		}
		return v
	}, nil)
	paths := func() []string {
		out := make([]string, len(all.Get().files))
		for i, f := range all.Get().files {
			out[i] = f.Path
		}
		return out
	}
	file := func(path string) func() FileChange {
		var last FileChange
		return func() FileChange {
			v := all.Get()
			if i, ok := v.places[path]; ok {
				last = v.files[i]
			}
			return last
		}
	}
	decision := func(path string) func() FileDecision {
		return func() FileDecision {
			v := all.Get()
			if i, ok := v.places[path]; ok {
				return v.done[i]
			}
			return FilePending
		}
	}
	chosen := ui.NewSignal("")
	at := 0
	selected := ui.NewMemo(func() string {
		v, path := all.Get(), chosen.Get()
		if i, ok := v.places[path]; ok {
			at = i
			return path
		}
		if len(v.files) == 0 {
			return ""
		}
		return v.files[min(at, len(v.files)-1)].Path
	})
	k := core.Tokens()
	u := core.Density().Unit()
	title, format := core.Msg("multi_file_diff_review.title"), core.Msg("multi_file_diff_review.progress")
	progress := func() string { return fmt.Sprintf(format, all.Get().reviewed, len(all.Get().files)) }
	frac := func() float64 {
		v := all.Get()
		if len(v.files) == 0 {
			return 0
		}
		return float64(v.reviewed) / float64(len(v.files))
	}
	root := AgentCard().Style(s.Height(h)).Label(title)
	set := func(next []FileDecision) {
		decisions.Set(next)
		slog.Debug("mujica: multi_file_diff_review decide", "reviewed", all.Peek().reviewed)
		root.SetChanged()
	}
	return root.Children(func() {
		ui.Row().Style(s.Gap(u*3), s.Align(s.Center)).Children(func() {
			ui.Text(title).Style(s.Font(theme.SerifFont), s.FontSize(core.FontSize(theme.H3Size)), s.FontWeight(600))
			AgentCaption(progress).Style(s.Grow(1))
			input.Button(core.Msg("multi_file_diff_review.accept_all"), func() {
				next := slices.Clone(decisions.Peek())
				for i := range next {
					if next[i] == FilePending {
						next[i] = FileAccepted
					}
				}
				set(next)
			}, input.ButtonOptions{Variant: agentVariant(input.Secondary)}).
				Disabled(func() bool { return all.Get().reviewed >= len(all.Get().files) })
		})
		agentBar(frac, progress)
		ui.Show(func() bool { return len(all.Get().files) == 0 }, func() {
			AgentCaption(core.Msg("multi_file_diff_review.empty"))
		}, func() {
			ui.Row().Style(s.Grow(1), s.Shrink(1), s.Gap(u*3), s.Align(s.Stretch)).Children(func() {
				AgentRows(paths, agentSame, func(path string) {
					multiFileRow(path, file(path), decision(path), func() bool { return selected.Get() == path }, func() {
						chosen.Set(path)
						slog.Debug("mujica: multi_file_diff_review select", "path", path)
					})
				}).Style(s.Width(240), s.NoShrink(true), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border),
					s.Radius(theme.ControlRadius), s.Padding(u)).FocusGroup(ui.Vertical)
				ui.Column().Style(s.Grow(1), s.Shrink(1), s.Gap(u*2)).Children(func() {
					ui.DynamicOn(selected.Get, func(path string) {
						fileChangeDecide(path, file(path), decision(path), func(d FileDecision) {
							next := slices.Clone(decisions.Peek())
							next[all.Peek().places[path]] = d
							set(next)
						})
					})
				})
			})
		})
	})
}

// multiFileRow is one listed file; choose takes a click.
func multiFileRow(path string, file func() FileChange, d func() FileDecision, selected func() bool, choose func()) {
	k := core.Tokens()
	u := core.Density().Unit()
	row := ui.ButtonBase().Style(s.Justify(s.Start), s.Gap(u*2), s.MinHeight(core.Density().ControlHeight()),
		s.Padding(0, u*2), s.Radius(theme.ControlRadius), s.Hover(s.Background(k.SurfaceHover)),
		s.When(selected, s.Background(k.Selection))).Label(path).OnClick(choose)
	row.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if ui.Untrack(selected) {
			p.Fill(ui.Rect{X: r.X, Y: r.Y + 4, W: 2, H: r.H - 8}, k.AccentText, 1)
		}
	})
	ui.Effect(func() {
		selected()
		row.Repaint()
	})
	diff := agentDiffOf(file)
	row.Children(func() {
		agentDecisionIcon(d)
		ui.Text(path).Style(s.Font(theme.MonoFont), s.FontSize(core.FontSize(theme.CaptionSize+1)), s.SingleLine(true), s.Grow(1), s.Shrink(1))
		agentDiffStats(diff)
	})
}

// fileChangeDecide shows a full diff and its decision buttons.
func fileChangeDecide(path string, file func() FileChange, d func() FileDecision, set func(FileDecision)) {
	u := core.Density().Unit()
	diff := agentDiffOf(file)
	ui.Column().Style(s.Grow(1), s.Shrink(1), s.Gap(u*2)).Children(func() {
		ui.Row().Style(s.Gap(u*2), s.Align(s.Center)).Children(func() {
			ui.Text(path).Style(s.Font(theme.MonoFont), s.FontWeight(600), s.SingleLine(true), s.Grow(1), s.Shrink(1))
			agentDecisionMark(d)
		})
		agentDiffView(func() []internal.DiffLine { return diff.Get().lines }, 1e5).Style(s.Grow(1), s.Font(theme.MonoFont))
		ui.Row().Style(s.Gap(u*2), s.Justify(s.End)).Children(func() { fileDecideButtons(d, set) })
	})
}

package git

import (
	"fmt"
	"log/slog"
	"reflect"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ConflictResolverState holds conflict blocks and their choices.
type ConflictResolverState struct {
	text    string
	parts   []conflictPart
	choices []MergeChoice
	bad     int
	built   bool
	// gen follows each parse, tick each choice.
	gen, tick ui.Signal[int]
}

// conflictPart is plain text or a conflict block.
type conflictPart struct {
	lines              []string
	ours, theirs       []string
	oursRef, theirsRef string
	line               int
	conflict           bool
}

// Resolved returns chosen blocks and all blocks.
func (st *ConflictResolverState) Resolved() (done, total int) {
	st.gen.Get()
	st.tick.Get()
	return st.count()
}

// count is Resolved for a Draw or a body, which follow nothing.
func (st *ConflictResolverState) count() (done, total int) {
	for i, p := range st.parts {
		if p.conflict {
			total++
			if st.choices[i] != MergeUnresolved {
				done++
			}
		}
	}
	return done, total
}

// Result applies the choices; unresolved blocks keep markers.
func (st *ConflictResolverState) Result() string {
	st.gen.Get()
	st.tick.Get()
	var out []string
	for i, p := range st.parts {
		if !p.conflict {
			out = append(out, p.lines...)
			continue
		}
		switch st.choices[i] {
		case MergeOurs:
			out = append(out, p.ours...)
		case MergeTheirs:
			out = append(out, p.theirs...)
		case MergeBoth:
			out = append(append(out, p.ours...), p.theirs...)
		default:
			out = append(out, p.lines...)
		}
	}
	return strings.Join(out, "\n")
}

// load parses text unless it is what the state holds.
func (st *ConflictResolverState) load(text string) bool {
	if st.built && st.text == text {
		return false
	}
	st.parts, st.bad = conflictParse(internal.SplitLines(text))
	st.choices = make([]MergeChoice, len(st.parts))
	st.text, st.built = text, true
	total := 0
	for _, p := range st.parts {
		if p.conflict {
			total++
		}
	}
	slog.Debug("mujica: conflict resolver parse", "conflicts", total, "badLine", st.bad)
	return true
}

// choice follows block i.
func (st *ConflictResolverState) choice(i int) MergeChoice {
	st.tick.Get()
	return st.choices[i]
}

// ConflictResolver resolves the git conflict blocks of text.
func ConflictResolver[T ui.StringValue](state *ConflictResolverState, text T) ui.Element {
	if state == nil {
		panic("mujica: ConflictResolver requires non-nil state")
	}
	if core.IsNil(text) {
		panic("mujica: ConflictResolver requires non-nil text")
	}
	read := core.Str(text)
	state.load(ui.Untrack(read))
	if reflect.TypeOf(text).Kind() != reflect.String {
		ui.Watch(read, func(t, _ string) {
			if state.load(t) {
				state.gen.Set(state.gen.Peek() + 1)
			}
		})
	}
	k := core.Tokens()
	u := core.Density().Unit()
	col := ui.Column().Style(s.Align(s.Stretch), s.Gap(u*3))
	return col.Children(func() {
		ui.DynamicOn(state.gen.Get, func(int) {
			_, total := state.count()
			ui.Row().Style(s.Align(s.Center), s.Gap(u*3)).Children(func() {
				msg := core.Msg("conflict_resolver.resolved")
				ui.Text(func() string { done, all := state.Resolved(); return fmt.Sprintf(msg, done, all) }).Style(s.FontWeight(600)).Role(ui.RoleStatus)
				if total > 0 {
					bar := ui.Box().Style(s.Height(4), s.Grow(1), s.Radius(2), s.Background(k.Border)).Role(ui.RoleNone).Draw(func(p *ui.Painter, r ui.Rect) {
						done, all := state.count()
						p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * float32(done) / float32(all), H: r.H}, k.Success, 2)
					})
					ui.Effect(func() {
						state.tick.Get()
						bar.Repaint()
					})
				}
			})
			if state.bad > 0 {
				ui.Row().Style(s.Gap(u*2), s.Align(s.Center), s.TextColor(k.Danger)).Children(func() {
					ui.Icon(icons.Must("circle-alert")).Style(s.Size(16, 16))
					ui.Text(fmt.Sprintf(core.Msg("conflict_resolver.broken"), state.bad)).Role(ui.RoleStatus)
				})
			}
			if total == 0 && state.bad == 0 {
				ui.Text(core.Msg("conflict_resolver.none")).Style(s.TextColor(k.TextMuted))
			}
			n := 0
			for i, p := range state.parts {
				if !p.conflict {
					continue
				}
				n++
				conflictBlock(state, col, i, n)
			}
		})
	})
}

// conflictBlock shows one conflict and its choice buttons.
func conflictBlock(st *ConflictResolverState, root ui.Element, i, n int) {
	k := core.Tokens()
	u := core.Density().Unit()
	p := st.parts[i]
	small := core.FontSize(theme.CaptionSize)
	ui.Column().Style(s.Align(s.Stretch), s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border),
		s.Radius(theme.CardRadius), s.Overflow(s.Clip)).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(u*2), s.Padding(u*2, u*3), s.Background(k.Background)).Children(func() {
			ui.DynamicOn(func() bool { return st.choice(i) != MergeUnresolved }, func(done bool) {
				icon, colr, key := "triangle-alert", k.Warning, "conflict_resolver.open"
				if done {
					icon, colr, key = "circle-check", k.Success, "conflict_resolver.done"
				}
				ui.Icon(icons.Must(icon)).Style(s.Size(14, 14), s.TextColor(colr))
				ui.Text(fmt.Sprintf(core.Msg("conflict_resolver.title"), n, p.line)).Style(s.Font(theme.SerifFont), s.FontWeight(600))
				ui.Text(core.Msg(key)).Style(s.FontSize(small), s.TextColor(colr))
			})
		})
		ui.Box().Style(s.Columns(s.Tracks(s.Fr(1), s.Fr(1)))).Children(func() {
			side := func(title, ref string, lines []string, col s.Color, alone MergeChoice) {
				on := func() bool { c := st.choice(i); return c == alone || c == MergeBoth }
				ui.Column().Style(s.Gap(u), s.Padding(u*2, u*3), s.MinWidth(0), s.Overflow(s.Clip), s.When(on, s.Background(col.Alpha(0.12)))).Children(func() {
					ui.Row().Style(s.Gap(u), s.Align(s.Center)).Children(func() {
						ui.Show(on, func() { ui.Icon(icons.Must("check")).Style(s.Size(14, 14), s.TextColor(k.AccentText)) })
						ui.Text(title).Style(s.FontSize(small), s.FontWeight(600), s.TextColor(col))
						ui.Text(ref).Style(s.FontSize(small), s.TextColor(k.TextMuted), s.SingleLine(true))
					})
					mergeLines(lines, false)
				})
			}
			side(core.Msg("conflict_resolver.current"), p.oursRef, p.ours, k.Info, MergeOurs)
			side(core.Msg("conflict_resolver.incoming"), p.theirsRef, p.theirs, k.Warning, MergeTheirs)
		})
		ui.Row().Style(s.Gap(u*2), s.Padding(u*2, u*3), s.Wrap(true)).Children(func() {
			for _, opt := range []struct {
				choice MergeChoice
				key    string
			}{{MergeOurs, "take_current"}, {MergeTheirs, "take_incoming"}, {MergeBoth, "take_both"}, {MergeUnresolved, "reset"}} {
				button := func() {
					on := func() bool { return opt.choice != MergeUnresolved && st.choice(i) == opt.choice }
					mergeChoiceButton(core.Msg("conflict_resolver."+opt.key), on, func() {
						if st.choices[i] == opt.choice {
							return
						}
						st.choices[i] = opt.choice
						st.tick.Set(st.tick.Peek() + 1)
						slog.Debug("mujica: conflict resolver choose", "block", n, "choice", opt.key)
						root.SetChanged()
					})
				}
				if opt.choice != MergeUnresolved {
					button()
					continue
				}
				ui.Show(func() bool { return st.choice(i) != MergeUnresolved }, button)
			}
		})
	})
}

// conflictParse splits at markers; bad is an unclosed block's line.
func conflictParse(lines []string) (parts []conflictPart, bad int) {
	var plain []string
	for i := 0; i < len(lines); i++ {
		if !strings.HasPrefix(lines[i], "<<<<<<<") {
			plain = append(plain, lines[i])
			continue
		}
		start := i
		p := conflictPart{conflict: true, line: i + 1, oursRef: strings.TrimSpace(lines[i][7:])}
		stage, j := 0, i+1
		for ; j < len(lines); j++ {
			l := lines[j]
			switch {
			case stage == 0 && strings.HasPrefix(l, "|||||||"):
				stage = 1
			case stage < 2 && l == "=======":
				stage = 2
			case stage == 2 && strings.HasPrefix(l, ">>>>>>>"):
				p.theirsRef = strings.TrimSpace(l[7:])
				stage = 3
			case stage == 0:
				p.ours = append(p.ours, l)
			case stage == 2:
				p.theirs = append(p.theirs, l)
			}
			if stage == 3 {
				break
			}
		}
		if stage != 3 {
			return []conflictPart{{lines: lines}}, start + 1
		}
		if len(plain) > 0 {
			parts = append(parts, conflictPart{lines: plain})
			plain = nil
		}
		p.lines = lines[start : j+1]
		parts = append(parts, p)
		i = j
	}
	if len(plain) > 0 {
		parts = append(parts, conflictPart{lines: plain})
	}
	return parts, 0
}

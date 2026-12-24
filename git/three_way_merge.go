package git

import (
	"fmt"
	"log/slog"
	"reflect"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// MergeChoice is how a conflict is resolved.
type MergeChoice int

const (
	MergeUnresolved MergeChoice = iota
	// MergeOurs takes the local (current) side.
	MergeOurs
	// MergeTheirs takes the remote (incoming) side.
	MergeTheirs
	// MergeBoth takes ours, then theirs.
	MergeBoth
	// MergeBase keeps the common ancestor.
	MergeBase
)

// mergeChunk is a merge run; stable when all three agree.
type mergeChunk struct {
	base, ours, theirs []string
	conflict           bool
	// auto is the merged text of a non-conflicting change.
	auto   []string
	stable bool
}

// ThreeWayMergeState holds a merge's chunks and conflict choices.
type ThreeWayMergeState struct {
	base, ours, theirs string
	chunks             []mergeChunk
	choices            []MergeChoice
	built              bool
	// gen follows each merge, tick each choice.
	gen, tick ui.Signal[int]
}

// Resolved returns chosen conflicts and all conflicts.
func (s *ThreeWayMergeState) Resolved() (done, total int) {
	s.gen.Get()
	s.tick.Get()
	for i, ch := range s.chunks {
		if ch.conflict {
			total++
			if s.choices[i] != MergeUnresolved {
				done++
			}
		}
	}
	return done, total
}

// Result is the merged text; unresolved conflicts keep conflict markers.
func (s *ThreeWayMergeState) Result() string {
	s.gen.Get()
	s.tick.Get()
	var out []string
	for i, ch := range s.chunks {
		out = append(out, mergeChunkText(ch, s.choices[i])...)
	}
	return strings.Join(out, "\n")
}

func mergeChunkText(ch mergeChunk, choice MergeChoice) []string {
	switch {
	case ch.stable:
		return ch.base
	case !ch.conflict:
		return ch.auto
	}
	switch choice {
	case MergeOurs:
		return ch.ours
	case MergeTheirs:
		return ch.theirs
	case MergeBoth:
		return slices.Concat(ch.ours, ch.theirs)
	case MergeBase:
		return ch.base
	}
	return slices.Concat([]string{"<<<<<<< ours"}, ch.ours, []string{"======="}, ch.theirs, []string{">>>>>>> theirs"})
}

// load merges the three texts unless the state holds them.
func (st *ThreeWayMergeState) load(base, ours, theirs string) bool {
	if st.built && st.base == base && st.ours == ours && st.theirs == theirs {
		return false
	}
	st.chunks = mergeChunks(internal.SplitLines(base), internal.SplitLines(ours), internal.SplitLines(theirs))
	st.choices = make([]MergeChoice, len(st.chunks))
	st.base, st.ours, st.theirs, st.built = base, ours, theirs, true
	total := 0
	for _, ch := range st.chunks {
		if ch.conflict {
			total++
		}
	}
	slog.Debug("mujica: three way merge chunks", "chunks", len(st.chunks), "conflicts", total)
	return true
}

// choice follows chunk i.
func (st *ThreeWayMergeState) choice(i int) MergeChoice {
	st.tick.Get()
	return st.choices[i]
}

// ThreeWayMerge shows four columns per chunk; give it a height.
func ThreeWayMerge[B, O, T ui.StringValue](state *ThreeWayMergeState, base B, ours O, theirs T) ui.Element {
	if state == nil {
		panic("mujica: ThreeWayMerge requires non-nil state")
	}
	if core.IsNil(base) || core.IsNil(ours) || core.IsNil(theirs) {
		panic("mujica: ThreeWayMerge requires non-nil text")
	}
	rb, ro, rt := core.Str(base), core.Str(ours), core.Str(theirs)
	all := func() [3]string { return [3]string{rb(), ro(), rt()} }
	first := ui.Untrack(all)
	state.load(first[0], first[1], first[2])
	plain := func(v any) bool { return reflect.TypeOf(v).Kind() == reflect.String }
	if !plain(base) || !plain(ours) || !plain(theirs) {
		ui.Watch(all, func(v, _ [3]string) {
			if state.load(v[0], v[1], v[2]) {
				state.gen.Set(state.gen.Peek() + 1)
			}
		})
	}
	k := core.Tokens()
	u := core.Density().Unit()
	col := ui.Column().Style(s.Align(s.Stretch), s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border),
		s.Radius(theme.ControlRadius), s.Overflow(s.Clip))
	// chunks are made anew with each merge, so a row never shows an old chunk.
	chunks := ui.NewMemoFunc(func() [][2]int {
		g := state.gen.Get()
		out := make([][2]int, len(state.chunks))
		for i := range out {
			out[i] = [2]int{g, i}
		}
		return out
	}, nil)
	four := s.Columns(s.Tracks(s.Fr(1), s.Fr(1), s.Fr(1), s.Fr(1)))
	return col.Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(u*3), s.Padding(u*2, u*3), s.Background(k.Background)).Children(func() {
			msg := core.Msg("three_way_merge.resolved")
			ui.Text(func() string { done, total := state.Resolved(); return fmt.Sprintf(msg, done, total) }).Style(s.FontWeight(600)).Role(ui.RoleStatus)
		})
		ui.Box().Style(four, s.Background(k.Background)).Children(func() {
			for _, key := range []string{"ours", "base", "theirs", "result"} {
				ui.Text(core.Msg("three_way_merge."+key)).Style(s.Font(theme.SerifFont), s.FontSize(core.FontSize(theme.CaptionSize)),
					s.TextColor(gitOrnamentText), s.Padding(u, u*3))
			}
		})
		ui.List(chunks, func(v [2]int) [2]int { return v }, func(v [2]int, _ ui.ListRow) {
			threeWayMergeChunk(state, col, v[1])
		}).Style(s.Grow(1), s.MinHeight(0))
	})
}

// threeWayMergeChunk builds chunk i.
func threeWayMergeChunk(st *ThreeWayMergeState, root ui.Element, i int) {
	k := core.Tokens()
	u := core.Density().Unit()
	ch := st.chunks[i]
	ui.Column().Style(s.Align(s.Stretch)).Children(func() {
		grid := ui.Box().Style(s.Columns(s.Tracks(s.Fr(1), s.Fr(1), s.Fr(1), s.Fr(1))))
		grid.Draw(func(p *ui.Painter, r ui.Rect) { p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: 1}, k.Border, 0) })
		grid.Children(func() {
			tint := func(lines []string, col s.Color, on func() bool) {
				cell := ui.Column().Style(s.Padding(u, u*3), s.MinWidth(0), s.Overflow(s.Clip))
				if on != nil {
					cell.Style(s.When(on, s.Background(col.Alpha(0.12))))
				}
				cell.Children(func() { mergeLines(lines, ch.stable) })
			}
			if ch.stable {
				for range 4 {
					tint(ch.base, k.Text, nil)
				}
				return
			}
			took := func(side MergeChoice, lines []string) func() bool {
				return func() bool {
					if !ch.conflict {
						return slices.Equal(ch.auto, lines)
					}
					c := st.choice(i)
					return c == side || c == MergeBoth
				}
			}
			tint(ch.ours, k.Info, took(MergeOurs, ch.ours))
			tint(ch.base, k.TextMuted, func() bool { return st.choice(i) == MergeBase })
			tint(ch.theirs, k.Warning, took(MergeTheirs, ch.theirs))
			ui.Column().Style(s.Padding(u, u*3), s.MinWidth(0), s.Overflow(s.Clip)).Children(func() {
				ui.DynamicOn(func() MergeChoice { return st.choice(i) }, func(choice MergeChoice) {
					if ch.conflict && choice == MergeUnresolved {
						ui.Row().Style(s.Gap(u), s.Align(s.Center), s.TextColor(k.Danger)).Children(func() {
							ui.Icon(icons.Must("triangle-alert")).Style(s.Size(14, 14))
							ui.Text(core.Msg("three_way_merge.unresolved")).Style(s.FontSize(core.FontSize(theme.CaptionSize)))
						})
						return
					}
					mergeLines(mergeChunkText(ch, choice), false)
				})
			})
		})
		if !ch.conflict {
			return
		}
		ui.Row().Style(s.Gap(u*2), s.Padding(u, u*3, u*2, u*3), s.Wrap(true)).Children(func() {
			for _, opt := range []struct {
				choice MergeChoice
				key    string
			}{{MergeOurs, "take_ours"}, {MergeTheirs, "take_theirs"}, {MergeBoth, "take_both"}, {MergeBase, "take_base"}} {
				mergeChoiceButton(core.Msg("three_way_merge."+opt.key), func() bool { return st.choice(i) == opt.choice }, func() {
					if st.choices[i] == opt.choice {
						return
					}
					st.choices[i] = opt.choice
					st.tick.Set(st.tick.Peek() + 1)
					slog.Debug("mujica: three way merge choose", "chunk", i, "choice", opt.key)
					root.SetChanged()
				})
			}
		})
	})
}

// mergeChoiceButton is a toggle marking the chosen side.
func mergeChoiceButton(label string, on func() bool, click func()) {
	k := core.Tokens()
	u := core.Density().Unit()
	ui.ButtonBase().OnClick(click).Label(label).Style(s.MinHeight(theme.MinHitSize), s.Padding(0, u*3), s.Gap(u*1.5),
		s.Radius(theme.ControlRadius), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.ControlBorder), s.TextColor(k.Text),
		s.Hover(s.Background(k.SurfaceHover)), s.Pressed(s.Background(k.Selection)),
		s.When(on, s.Background(k.Selection), s.BorderColor(k.AccentText), s.FontWeight(600)), core.ColorFade).Children(func() {
		ui.Show(on, func() { ui.Icon(icons.Must("check")).Style(s.Size(14, 14), s.TextColor(k.AccentText)) })
		ui.Text(label).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.SingleLine(true))
	})
}

// mergeLines shows code lines, folding long stable runs.
func mergeLines(lines []string, fold bool) {
	k := core.Tokens()
	show := func(ls []string) {
		for _, l := range ls {
			if l == "" {
				l = " "
			}
			t := ui.Text(l).Style(s.Font(theme.MonoFont), s.NoWrap(true), s.FontSize(core.FontSize(theme.CaptionSize)))
			if fold {
				t.Style(s.TextColor(k.TextMuted))
			}
		}
	}
	if len(lines) == 0 {
		ui.Text("∅").Style(s.TextColor(k.TextMuted)).Label(core.Msg("three_way_merge.empty"))
		return
	}
	if !fold || len(lines) <= 5 {
		show(lines)
		return
	}
	show(lines[:2])
	ui.Text(fmt.Sprintf(core.Msg("diff_viewer.fold"), len(lines)-4)).Style(s.Font(theme.SerifFont),
		s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted))
	show(lines[len(lines)-2:])
}

// mergeHunk replaces base lines [from, to) with lines.
type mergeHunk struct {
	from, to int
	lines    []string
}

// mergeHunks lists the changes a diff makes to base.
func mergeHunks(d []internal.DiffLine) []mergeHunk {
	var out []mergeHunk
	at, open := 0, -1
	for _, l := range d {
		if l.Op == internal.DiffEqual {
			at = l.Old
			open = -1
			continue
		}
		if open < 0 {
			out = append(out, mergeHunk{from: at, to: at})
			open = len(out) - 1
		}
		h := &out[open]
		if l.Op == internal.DiffDelete {
			h.to = l.Old
		} else {
			h.lines = append(h.lines, l.Text)
		}
	}
	return out
}

// mergeChunks splits a merge into stable, clean and conflicting runs.
func mergeChunks(base, ours, theirs []string) []mergeChunk {
	type tagged struct {
		mergeHunk
		side int
	}
	var all []tagged
	for side, other := range [][]string{ours, theirs} {
		for _, h := range mergeHunks(internal.LineDiff(base, other)) {
			all = append(all, tagged{h, side})
		}
	}
	slices.SortStableFunc(all, func(a, b tagged) int { return a.from - b.from })
	var chunks []mergeChunk
	at := 0
	for i := 0; i < len(all); {
		from, to := all[i].from, all[i].to
		j := i + 1
		for j < len(all) && (all[j].from < to || all[j].from == to && (all[j].from == all[j].to || from == to)) {
			to = max(to, all[j].to)
			j++
		}
		if from > at {
			chunks = append(chunks, mergeChunk{base: base[at:from], stable: true})
		}
		sides := [2][]string{}
		touched := [2]bool{}
		for s := range 2 {
			cur := from
			for _, h := range all[i:j] {
				if h.side != s {
					continue
				}
				touched[s] = true
				sides[s] = append(sides[s], base[cur:h.from]...)
				sides[s] = append(sides[s], h.lines...)
				cur = h.to
			}
			sides[s] = append(sides[s], base[cur:to]...)
		}
		ch := mergeChunk{base: base[from:to], ours: sides[0], theirs: sides[1]}
		switch {
		case !touched[1]:
			ch.auto = ch.ours
		case !touched[0], slices.Equal(ch.ours, ch.theirs):
			ch.auto = ch.theirs
		default:
			ch.conflict = true
		}
		chunks = append(chunks, ch)
		at, i = to, j
	}
	if at < len(base) {
		chunks = append(chunks, mergeChunk{base: base[at:], stable: true})
	}
	return chunks
}

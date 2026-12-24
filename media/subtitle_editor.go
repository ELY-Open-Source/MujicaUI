package media

import (
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// SubtitleCue is one subtitle: shown from Start until End.
type SubtitleCue struct {
	// ID identifies the cue; unique.
	ID         string
	Start, End time.Duration
	Text       string
}

// SubtitleIssueKind is what is wrong with a cue.
type SubtitleIssueKind int

const (
	// SubtitleEndBeforeStart: End is not after Start.
	SubtitleEndBeforeStart SubtitleIssueKind = iota
	// SubtitleOverlap: Start is before the previous cue's End.
	SubtitleOverlap
)

// SubtitleIssue is a problem with cue Index.
type SubtitleIssue struct {
	Index int
	Kind  SubtitleIssueKind
}

// CheckSubtitles lists misordered cues and cues overlapping the previous.
func CheckSubtitles(cues []SubtitleCue) []SubtitleIssue {
	var out []SubtitleIssue
	for i, q := range cues {
		if q.End <= q.Start {
			out = append(out, SubtitleIssue{i, SubtitleEndBeforeStart})
		}
		if i > 0 && q.Start < cues[i-1].End {
			out = append(out, SubtitleIssue{i, SubtitleOverlap})
		}
	}
	return out
}

// SubtitleEditorOptions configure a SubtitleEditor.
type SubtitleEditorOptions struct {
	// Height is the visible list's height; zero means 360.
	Height float32
}

type subtitleField struct {
	id   string
	part int
}

// subtitles is one editor: its cues and the times still being typed.
type subtitles struct {
	root   ui.Element
	cues   *ui.Signal[[]SubtitleCue]
	all    *ui.Memo[[]SubtitleCue]
	issues *ui.Memo[map[string]string]
	// drafts are the typed times that do not read yet.
	drafts *ui.Signal[map[subtitleField]string]
}

// SubtitleEditor edits cue times and text, building visible rows.
func SubtitleEditor(cues *ui.Signal[[]SubtitleCue], opts SubtitleEditorOptions) ui.Element {
	if opts.Height < 0 {
		panic("mujica: SubtitleEditor Height must not be negative")
	}
	h := opts.Height
	if h == 0 {
		h = 360
	}
	need(cues, "mujica: SubtitleEditor requires non-nil value signal")
	k := core.Tokens()
	u := core.Density().Unit()
	rowH := core.Density().ControlHeight() + core.FontSize(theme.CaptionSize)*theme.LineHeight + u*3
	e := &subtitles{cues: cues, drafts: ui.NewSignalFunc(map[subtitleField]string{}, nil)}
	id := func(q SubtitleCue) string { return q.ID }
	e.all = checked(cues.Get, func(list []SubtitleCue) { core.Unique(list, id, "mujica: SubtitleEditor") })
	ui.Untrack(e.all.Get)
	overlap, order := core.Msg("subtitle_editor.overlap"), core.Msg("subtitle_editor.order")
	e.issues = ui.NewMemoFunc(func() map[string]string {
		list, out := e.all.Get(), map[string]string{}
		for _, is := range CheckSubtitles(list) {
			if is.Kind == SubtitleOverlap {
				out[list[is.Index].ID] = fmt.Sprintf(overlap, is.Index)
			} else {
				out[list[is.Index].ID] = order
			}
		}
		return out
	}, nil)
	e.root = ui.Column().Style(s.Gap(u * 2))
	empty := core.Msg("subtitle_editor.empty")
	// The list goes over IDs, so that an edited cue keeps its row and the focus.
	ids := ui.NewMemoFunc(func() []string {
		all := e.all.Get()
		out := make([]string, len(all))
		for i, q := range all {
			out[i] = q.ID
		}
		return out
	}, slices.Equal[[]string])
	same := func(key string) string { return key }
	return e.root.Children(func() {
		var list *ui.ListElement[string, string]
		box := ui.Column().Style(s.Height(h), s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border), s.Radius(theme.ControlRadius))
		box.Children(func() {
			ui.Show(func() bool { return len(e.all.Get()) == 0 }, func() {
				ui.Text(empty).Style(s.TextColor(k.TextMuted), s.Padding(u*3))
			}, func() {
				list = ui.List(ids, same, func(key string, _ ui.ListRow) { e.row(k, key, rowH) }).RowHeight(rowH)
				list.Style(s.Grow(1), s.MinHeight(0))
				ui.OnCleanup(func() { list = nil })
			})
		})
		input.Button(core.Msg("subtitle_editor.add"), func() {
			now := cues.Peek()
			var at time.Duration
			if n := len(now); n > 0 {
				at = now[n-1].End
			}
			e.set(append(slices.Clone(now), SubtitleCue{ID: subtitleID(now), Start: at, End: at + 2*time.Second}))
			if list != nil {
				list.ScrollToEnd()
			}
		}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }, Icon: func() *ui.SVG { return icons.Must("plus") }})
	})
}

// subtitleID is an ID no cue has.
func subtitleID(cues []SubtitleCue) string {
	for n := len(cues) + 1; ; n++ {
		id := fmt.Sprintf("cue-%d", n)
		if !slices.ContainsFunc(cues, func(q SubtitleCue) bool { return q.ID == id }) {
			return id
		}
	}
}

// set stores list as the user's edit.
func (e *subtitles) set(list []SubtitleCue) {
	if slices.Equal(list, e.cues.Peek()) {
		return
	}
	e.cues.Set(list)
	slog.Debug("mujica: subtitle_editor changed", "cues", len(list))
	e.root.SetChanged()
}

// update edits the cue with id.
func (e *subtitles) update(id string, edit func(*SubtitleCue)) {
	list := slices.Clone(e.cues.Peek())
	if i := slices.IndexFunc(list, func(q SubtitleCue) bool { return q.ID == id }); i >= 0 {
		edit(&list[i])
		e.set(list)
	}
}

// keep stores the draft of f, or drops it.
func (e *subtitles) keep(f subtitleField, draft string, typed bool) {
	next := maps.Clone(e.drafts.Peek())
	if !typed {
		delete(next, f)
	} else {
		next[f] = draft
	}
	e.drafts.Set(next)
}

// badDraft reports whether drafts hold a time for f that cannot be read.
func badDraft(drafts map[subtitleField]string, f subtitleField) bool {
	d, typed := drafts[f]
	_, ok := subtitleParse(d)
	return typed && !ok
}

// row edits one cue.
func (e *subtitles) row(k theme.Tokens, id string, rowH float32) {
	u := core.Density().Unit()
	var last SubtitleCue
	at := func() int { return slices.IndexFunc(e.all.Get(), func(q SubtitleCue) bool { return q.ID == id }) }
	cue := func() SubtitleCue {
		if i := at(); i >= 0 {
			last = e.all.Get()[i]
		}
		return last
	}
	issue := func() string { return e.issues.Get()[id] }
	badTime := core.Msg("subtitle_editor.badTime")
	named := func(name string) func() string {
		return func() string { return fmt.Sprintf("%s %d", name, at()+1) }
	}
	row := ui.Column().Style(s.Width(s.Fill), s.Height(rowH), s.Padding(u*1.5, u*2), s.Gap(2), s.BorderWidth(0, 0, 1, 0), s.BorderColor(k.Border))
	row.Children(func() {
		ui.Row().Style(s.Gap(u*2), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return fmt.Sprintf("%d", at()+1) }).Style(s.Width(28), s.TextColor(k.TextMuted), s.FontFeatures("tnum"))
			for part, key := range []string{"subtitle_editor.start", "subtitle_editor.end"} {
				e.time(subtitleField{id, part}, cue, issue, named(core.Msg(key)))
			}
			text := mirror(func() string { return cue().Text })
			field, in := input.TextInput(text, input.TextInputOptions{})
			in.Label(named(core.Msg("subtitle_editor.text")))
			field.Style(s.Grow(1))
			field.OnChange(func() { e.update(id, func(q *SubtitleCue) { q.Text = text.Peek() }) })
			core.IconAction(icons.Must("trash-2"), named(core.Msg("subtitle_editor.remove")), func() {
				e.keep(subtitleField{id, 0}, "", false)
				e.keep(subtitleField{id, 1}, "", false)
				e.set(slices.DeleteFunc(slices.Clone(e.cues.Peek()), func(q SubtitleCue) bool { return q.ID == id }))
			})
		})
		note := func() string {
			drafts := e.drafts.Get()
			if badDraft(drafts, subtitleField{id, 0}) || badDraft(drafts, subtitleField{id, 1}) {
				return badTime
			}
			return issue()
		}
		ui.Row().Style(s.Gap(u), s.PaddingX(28+u*2)).Children(func() {
			ui.Show(func() bool { return note() != "" }, func() {
				ui.Text(note).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.Danger), s.SingleLine(true))
			})
		})
	})
}

// time is the field of a cue's start (part 0) or end.
func (e *subtitles) time(f subtitleField, cue func() SubtitleCue, issue, label func() string) {
	value := func() time.Duration {
		if f.part == 0 {
			return cue().Start
		}
		return cue().End
	}
	draft, typed := e.drafts.Peek()[f]
	if !typed {
		draft = subtitleClock(ui.Untrack(value))
	}
	text := ui.NewSignal(draft)
	ui.Watch(value, func(v, _ time.Duration) {
		if _, typed := e.drafts.Peek()[f]; !typed {
			text.Set(subtitleClock(v))
		}
	})
	badTime := core.Msg("subtitle_editor.badTime")
	field, in := input.TextInput(text, input.TextInputOptions{})
	// The row below shows the message once; the field only tells it.
	in.Label(label).Error(func() string {
		if badDraft(e.drafts.Get(), f) {
			return badTime
		}
		return issue()
	})
	field.Style(s.Width(112))
	field.OnChange(func() {
		v, ok := subtitleParse(text.Peek())
		if !ok {
			e.keep(f, text.Peek(), true)
		} else {
			e.keep(f, "", false)
			e.update(f.id, func(q *SubtitleCue) {
				if f.part == 0 {
					q.Start = v
				} else {
					q.End = v
				}
			})
		}
	})
}

// subtitleClock writes d as m:ss.mmm.
func subtitleClock(d time.Duration) string {
	ms := d.Milliseconds()
	return fmt.Sprintf("%d:%02d.%03d", ms/60000, ms/1000%60, ms%1000)
}

// subtitleParse reads m:ss.mmm or h:mm:ss.mmm; the fraction is optional.
func subtitleParse(s string) (time.Duration, bool) {
	parts := strings.Split(strings.TrimSpace(s), ":")
	if len(parts) < 2 || len(parts) > 3 {
		return 0, false
	}
	acc := 0
	for i, p := range parts[:len(parts)-1] {
		n, err := strconv.Atoi(p)
		if err != nil || !subtitleDigits(p) || (i > 0 && n > 59) {
			return 0, false
		}
		acc = acc*60 + n
	}
	sec := parts[len(parts)-1]
	whole, frac, _ := strings.Cut(sec, ".")
	s0, err := strconv.Atoi(whole)
	if err != nil || len(whole) != 2 || s0 < 0 || s0 > 59 || len(frac) > 3 || !subtitleDigits(whole+frac) {
		return 0, false
	}
	ms := 0
	if frac != "" {
		ms, _ = strconv.Atoi(frac + strings.Repeat("0", 3-len(frac)))
	}
	return time.Duration(acc*60+s0)*time.Second + time.Duration(ms)*time.Millisecond, true
}

// subtitleDigits reports whether s is ASCII digits only.
func subtitleDigits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

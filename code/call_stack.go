package code

import (
	"fmt"
	"log/slog"
	"path"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
)

// StackFrame is one call of a thread's stack, innermost first.
type StackFrame struct {
	ID, Name, File string
	Line           int
}

// DebugThread is a thread and its stack.
type DebugThread struct {
	ID, Name string
	Frames   []StackFrame
}

// callKey names a thread's header row or one of its frames.
type callKey struct {
	thread, frame string
	head          bool
}

type callRow struct {
	key    callKey
	name   string
	frame  StackFrame
	depth  int
	frames int
}

// CallStack lists frames by thread; choosing sets current, the frame's ID, and collapsed holds folded thread IDs.
func CallStack[V ui.ListValue[DebugThread]](threads V, current *ui.Signal[string], collapsed *ui.Set[string]) ui.Element {
	read := core.List[DebugThread](threads)
	if read == nil {
		panic("mujica: CallStack requires non-nil threads")
	}
	if current == nil || collapsed == nil {
		panic("mujica: CallStack needs a state")
	}
	rows := ui.NewMemoFunc(func() []callRow {
		var out []callRow
		for _, t := range read() {
			out = append(out, callRow{key: callKey{thread: t.ID, head: true}, name: t.Name, frames: len(t.Frames)})
			if collapsed.Has(t.ID) {
				continue
			}
			for i, f := range t.Frames {
				out = append(out, callRow{key: callKey{thread: t.ID, frame: f.ID}, name: t.Name, frame: f, depth: i})
			}
		}
		core.Unique(out, func(r callRow) callKey { return r.key }, "mujica: CallStack")
		return out
	}, nil)
	ui.Effect(func() { rows.Get() })
	// at is the row of the current frame, the zero key while none shows.
	at := func() callKey {
		id := current.Get()
		for _, r := range rows.Get() {
			if !r.key.head && r.key.frame == id {
				return r.key
			}
		}
		return callKey{}
	}
	chosen := ui.NewSignal(ui.Untrack(at))
	ui.Watch(func() string { return current.Get() }, func(string, string) { chosen.Set(at()) })
	// A fold chooses the current frame's row again.
	ui.Watch(collapsed.Len, func(int, int) { chosen.Set(at()) })
	fold := func(id string) {
		collapsed.Toggle(id)
		slog.Debug("mujica: call_stack fold", "thread", id, "folded", collapsed.PeekHas(id))
	}
	root := CodePanel()
	return root.Children(func() {
		ui.Show(func() bool { return len(read()) == 0 }, func() {
			CodeCaption(core.Msg("call_stack.empty")).Style(s.Padding(core.Density().Unit() * 4))
		}, func() {
			list := CodeRows(rows, func(r callRow) callKey { return r.key }, chosen, func(r callRow) { callRowView(r, collapsed, fold) })
			list.RowLabel(callLabel)
			list.OnActivate(func(r callRow) {
				if r.key.head {
					fold(r.key.thread)
				}
			})
			list.OnKey(func(ev ui.KeyEvent) bool {
				key := chosen.Peek()
				if !key.head || ev.Mods != 0 {
					return false
				}
				folded := collapsed.PeekHas(key.thread)
				if ev.Key == ui.KeyLeft && !folded || ev.Key == ui.KeyRight && folded {
					fold(key.thread)
					return true
				}
				return false
			})
			list.Element.OnChange(func() {
				key := chosen.Peek()
				if key.head || key == (callKey{}) || key.frame == current.Peek() {
					return
				}
				current.Set(key.frame)
				root.SetChanged()
				slog.Debug("mujica: call_stack frame", "thread", key.thread, "frame", key.frame)
			})
		})
	})
}

func callLabel(r callRow) string {
	if r.key.head {
		return r.name
	}
	return fmt.Sprintf("%s %s:%d", r.frame.Name, path.Base(r.frame.File), r.frame.Line)
}

func callRowView(r callRow, collapsed *ui.Set[string], fold func(string)) {
	if r.key.head {
		id := r.key.thread
		icon := func() *ui.SVG {
			if collapsed.Has(id) {
				return icons.Must("chevron-right")
			}
			return icons.Must("chevron-down")
		}
		open, shut := core.Msg("search_panel.fold"), core.Msg("search_panel.unfold")
		core.IconAction(icon, func() string {
			if collapsed.Has(id) {
				return fmt.Sprintf(shut, r.name)
			}
			return fmt.Sprintf(open, r.name)
		}, func() { fold(id) })
		ui.Text(r.name).Style(s.FontWeight(600), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
		CodeCaption(fmt.Sprintf(core.Msg("call_stack.frames"), r.frames)).Style(s.NoShrink(true))
		return
	}
	CodeMono(r.frame.Name).Style(s.Grow(1), s.MinWidth(0), s.Margin(0, 0, 0, 20))
	CodeCaption(fmt.Sprintf("%s:%d", path.Base(r.frame.File), r.frame.Line)).Style(s.NoShrink(true))
}

package messaging

import (
	"fmt"
	"log/slog"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chat"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ThreadPanelOptions configure a ThreadPanel.
type ThreadPanelOptions struct {
	// Width is the panel's width; zero means 360.
	Width float32
}

// threadRow is a reply and whether it continues the one before.
type threadRow struct {
	entry     ChatEntry
	continued bool
}

// ThreadPanel displays a root message, replies and an editor; onSend hears a reply the user sent.
func ThreadPanel[V ui.ListValue[ChatEntry]](open *ui.Signal[bool], root ChatEntry, replies V, onSend func(text string), opts ThreadPanelOptions) ui.Element {
	if opts.Width < 0 {
		panic("mujica: ThreadPanel Width must not be negative")
	}
	if open == nil {
		panic("mujica: ThreadPanel requires non-nil open")
	}
	if core.IsNil(replies) {
		panic("mujica: ThreadPanel requires non-nil replies")
	}
	if onSend == nil {
		panic("mujica: ThreadPanel requires non-nil onSend")
	}
	w := opts.Width
	if w == 0 {
		w = 360
	}
	window := ui.Current().Size()
	k := core.Tokens()
	u := core.Density().Unit()
	read := core.List[ChatEntry](replies)
	rows := ui.NewMemoFunc(func() []threadRow {
		all := read()
		out := make([]threadRow, len(all))
		for i, m := range all {
			out[i] = threadRow{m, i > 0 && ChatContinues(all[i-1], m)}
		}
		return out
	}, nil)
	closed := func() bool { return !open.Get() }
	panel := ui.Column().Style(core.OverlayStyle(), s.Width(func() float32 { return min(w, window.Get().Width) }), s.Height(s.Fill),
		s.NoShrink(true), s.BorderWidth(0, 0, 0, 1), s.BorderColor(k.Border), s.Invisible(closed), s.When(closed, s.Opacity(0))).
		Role(ui.RoleGroup).Label(core.Msg("thread_panel.title"))
	shut := func() {
		open.Set(false)
		slog.Debug("mujica: thread_panel close")
		panel.SetChanged()
	}
	// A disabled panel closes.
	core.CloseBlocked(panel, open, nil, func() {})
	panel.OnShortcut(0, ui.KeyEscape, shut)
	draft := ui.NewSignal("")
	st := &chat.MessageListState{}
	return panel.Children(func() {
		ui.Show(open.Get, func() {
			ui.Row().Style(s.Padding(u*3, u*3, u*2, u*4), s.Align(s.Center)).Children(func() {
				ui.Text(core.Msg("thread_panel.title")).Style(s.Font(theme.SerifFont), s.FontSize(core.FontSize(theme.H3Size)),
					s.FontWeight(600), s.Grow(1))
				core.IconAction(msgClose, core.Msg("thread_panel.close"), shut)
			})
			ui.ScrollView().Style(s.MaxHeight(160), s.Shrink(1), s.Padding(0, u*2)).Children(func() { ChatMessage(root, ChatMessageOptions{}) })
			ui.Row().Style(s.Gap(u*2), s.Padding(u*2, u*4), s.Align(s.Center)).Children(func() {
				count := core.Msg("thread_panel.replies")
				ui.Text(func() string { return fmt.Sprintf(count, len(rows.Get())) }).Style(s.FontSize(core.FontSize(theme.CaptionSize)),
					s.TextColor(k.TextMuted), s.SingleLine(true))
				ui.Box().Style(s.Height(1), s.Grow(1), s.Background(k.Border))
			})
			chat.MessageList(st, rows, func(r threadRow) string { return r.entry.ID },
				chat.MessageListOptions[threadRow]{Label: func(r threadRow) string { return r.entry.Author + ": " + r.entry.Text }},
				func(r threadRow) { ChatMessage(r.entry, ChatMessageOptions{Continued: r.continued}) })
			threadEditor(draft, st, onSend)
		})
	})
}

// threadEditor is the reply field and its send button.
func threadEditor(draft *ui.Signal[string], st *chat.MessageListState, onSend func(string)) {
	k := core.Tokens()
	u := core.Density().Unit()
	var in ui.Element
	send := func() {
		text := strings.TrimSpace(draft.Peek())
		if text == "" {
			return
		}
		draft.Set("")
		// The send button turns off now, and would drop the focus.
		in.Focus()
		st.ScrollToEnd()
		slog.Debug("mujica: thread_panel send", "len", len(text))
		onSend(text)
	}
	ui.Row().Style(s.Gap(u*2), s.Padding(u*3), s.Align(s.Center), s.BorderWidth(1, 0, 0, 0), s.BorderColor(k.Border)).Children(func() {
		reply := core.Msg("thread_panel.reply")
		field, editor := input.TextInput(draft, input.TextInputOptions{Placeholder: reply, Label: reply, OnSubmit: send})
		field.Style(s.Grow(1))
		in = editor
		input.IconButton(msgSend, core.Msg("thread_panel.send"), send, input.IconButtonOptions{}).
			Disabled(func() bool { return strings.TrimSpace(draft.Get()) == "" })
	})
}

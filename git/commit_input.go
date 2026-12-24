package git

import (
	"fmt"
	"log/slog"
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// CommitMessage is a commit's title and body.
type CommitMessage struct {
	Title string
	Body  string
}

// CommitInputOptions configure a CommitInput.
type CommitInputOptions struct {
	// TitleLimit warns past this many title characters; zero means 50.
	TitleLimit int
	// Busy follows, shows a commit in progress and blocks another.
	Busy func() bool
	// OnAmend runs on Amend.
	OnAmend func()
}

// CommitInput edits a commit message and commits, on Commit or Cmd+Enter, or amends once.
func CommitInput(m *ui.Signal[CommitMessage], onCommit func(), opts CommitInputOptions) ui.Element {
	if m == nil {
		panic("mujica: CommitInput requires non-nil m")
	}
	if onCommit == nil {
		panic("mujica: CommitInput requires non-nil onCommit")
	}
	limit := opts.TitleLimit
	if limit == 0 {
		limit = 50
	}
	if limit < 0 {
		panic("mujica: CommitInput TitleLimit is negative")
	}
	k := core.Tokens()
	u := core.Density().Unit()
	busy := func() bool { return opts.Busy != nil && opts.Busy() }
	// pending blocks commits until Busy comes and goes.
	pending := ui.NewSignal(false)
	if opts.Busy != nil {
		ui.Watch(busy, func(on, was bool) {
			if was && !on {
				pending.Set(false)
			}
		})
	}
	blocked := func() bool { return busy() || pending.Get() }
	title, body := ui.NewSignal(m.Peek().Title), ui.NewSignal(m.Peek().Body)
	ui.Watch(m.Get, func(v, _ CommitMessage) {
		title.Set(v.Title)
		body.Set(v.Body)
	})
	empty := func() bool { return strings.TrimSpace(title.Get()) == "" }
	send := func(amend bool, run func()) {
		if busy() || pending.Peek() || strings.TrimSpace(title.Peek()) == "" {
			return
		}
		pending.Set(true)
		slog.Debug("mujica: commit input submit", "amend", amend)
		if run != nil {
			run()
		}
	}
	commit := func() { send(false, onCommit) }
	col := ui.Column().Style(s.Align(s.Stretch), s.Gap(u*2)).Busy(busy)
	edit := func() {
		m.Set(CommitMessage{Title: title.Peek(), Body: body.Peek()})
		col.SetChanged()
	}
	over := func() int { return utf8.RuneCountInString(title.Get()) - limit }
	name := func() string {
		if n := over(); n > 0 {
			return fmt.Sprintf(core.Msg("commit_input.long"), n)
		}
		return fmt.Sprintf(core.Msg("commit_input.count"), utf8.RuneCountInString(title.Get()), limit)
	}
	return col.Children(func() {
		titleName, bodyName := core.Msg("commit_input.title"), core.Msg("commit_input.body")
		tr, _ := input.TextInput(title, input.TextInputOptions{Placeholder: titleName, Label: titleName, ReadOnly: blocked, OnSubmit: commit,
			Trailing: func() {
				ui.Text(func() string { return fmt.Sprintf("%d/%d", utf8.RuneCountInString(title.Get()), limit) }).
					Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.FontFeatures("tnum"), s.NoShrink(true), s.TextColor(func() s.Color {
						if over() > 0 {
							return k.Warning
						}
						return k.TextMuted
					})).Label(name).Tooltip(name)
			}})
		tr.OnChange(edit)
		br, _ := input.TextArea(body, input.TextAreaOptions{Placeholder: bodyName, Label: bodyName,
			MinHeight: 72, MaxHeight: 200, ReadOnly: blocked, OnSubmit: commit})
		br.OnChange(edit)
		ui.Row().Style(s.Gap(u*2), s.Justify(s.End)).Children(func() {
			input.Button(core.Msg("commit_input.amend"), func() { send(true, opts.OnAmend) }, input.ButtonOptions{
				Variant: func() input.ButtonVariant { return input.Secondary }, Icon: func() *ui.SVG { return icons.Must("rotate-ccw") }}).
				Disabled(empty)
			input.Button(core.Msg("commit_input.commit"), commit, input.ButtonOptions{
				Icon: func() *ui.SVG { return icons.Must("check") }, Loading: busy}).Disabled(empty)
		})
	})
}

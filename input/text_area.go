package input

import (
	"fmt"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// TextAreaOptions configure a TextArea.
type TextAreaOptions struct {
	Placeholder string
	// Label names the field for assistive technology.
	Label string
	// MinHeight is the least height in DIPs; zero fits three lines.
	MinHeight float32
	// MaxHeight caps the height in DIPs, then the text scrolls; zero grows freely.
	MaxHeight float32
	// MaxLength follows and shows a character count against it; nil or zero hides the count.
	MaxLength func() int
	// SubmitKey with SubmitMods submits; a zero key means Cmd+Enter.
	SubmitKey  ui.Key
	SubmitMods ui.Modifiers
	// ReadOnly follows and keeps the text selectable and copyable but not editable.
	ReadOnly func() bool
	// Error follows, marks the value invalid and shows the message below.
	Error func() string
	// Keys sees keys that type no text before the editor, for PromptComposer's menus.
	Keys func(ui.TextKey) bool
	// OnSubmit runs on the submit shortcut.
	OnSubmit func()
}

// TextArea is a multi-line field editing value; in is the text field inside root, for focus.
func TextArea(value *ui.Signal[string], opts TextAreaOptions) (root, in ui.Element) {
	if value == nil {
		panic("mujica: TextArea needs a value")
	}
	if opts.MinHeight < 0 || opts.MaxHeight < 0 || opts.MaxHeight > 0 && opts.MaxHeight < opts.MinHeight {
		panic("mujica: TextArea needs 0 <= MinHeight <= MaxHeight")
	}
	key, mods := opts.SubmitKey, opts.SubmitMods
	if key == 0 {
		key, mods = ui.KeyEnter, ui.Cmd
	}
	limit := ui.NewMemo(func() int {
		n := optional(opts.MaxLength)()
		if n < 0 {
			panic("mujica: TextArea MaxLength is negative")
		}
		return n
	})
	size := ui.NewMemo(func() int { return utf8.RuneCountInString(value.Get()) })
	problem, tooLong := optional(opts.Error), core.Msg("text_area.over")
	look := textInputLook{area: true, readOnly: opts.ReadOnly, footed: func() bool { return limit.Get() > 0 },
		footer: func() { textAreaCount(size.Get, limit.Get) },
		err: func() string {
			if text := problem(); text != "" || limit.Get() == 0 || size.Get() <= limit.Get() {
				return text
			}
			return fmt.Sprintf(tooLong, size.Get()-limit.Get())
		}}
	return textInputFrame(look, func(root, _ ui.Element) ui.Element {
		d := core.Density()
		ed := ui.TextAreaBase(value).Placeholder(opts.Placeholder).ReadOnly(optional(opts.ReadOnly)).OnChange(func() { root.SetChanged() })
		ed.Label(opts.Label).Style(textInputRoom(0), s.Padding(d.Unit()*2, d.Unit()*3))
		if opts.MinHeight > 0 {
			ed.Style(s.MinHeight(opts.MinHeight))
		}
		if opts.MaxHeight > 0 {
			ed.Style(s.MaxHeight(opts.MaxHeight))
		}
		ed.OnTextKey(func(ev ui.TextKey) bool {
			if opts.Keys != nil && opts.Keys(ev) {
				return true
			}
			if ev.Key != key || ev.Mods != mods {
				return false
			}
			if opts.OnSubmit != nil {
				opts.OnSubmit()
			}
			return true
		})
		return ed.Element
	})
}

// textAreaCount shows the character count n against limit.
func textAreaCount(n, limit func() int) {
	k, spoken := core.Tokens(), core.Msg("text_area.count")
	ui.Text(func() string { return fmt.Sprintf("%d / %d", n(), limit()) }).
		Label(func() string { return fmt.Sprintf(spoken, n(), limit()) }).
		Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.FontFeatures("tnum"), s.NoShrink(true), s.TextColor(k.TextMuted),
			s.When(func() bool { return n() > limit() }, s.TextColor(k.Danger)))
}

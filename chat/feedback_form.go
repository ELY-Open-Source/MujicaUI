package chat

import (
	"log/slog"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// FeedbackRating is the thumb given; zero is FeedbackUp.
type FeedbackRating int

const (
	FeedbackUp FeedbackRating = iota
	FeedbackDown
)

// FeedbackValue is the chosen reasons and a comment.
type FeedbackValue struct {
	Reasons []string
	Comment string
}

// FeedbackFormOptions configure a FeedbackForm.
type FeedbackFormOptions struct {
	// Rating follows; nil is FeedbackUp.
	Rating func() FeedbackRating
	// Reasons replaces the built-in reasons for the rating.
	Reasons []string
	// Submitting follows the caller sending; it blocks the form.
	Submitting func() bool
	OnCancel   func()
}

var feedbackReasons = [2][]string{
	{"feedback_form.up.accurate", "feedback_form.up.helpful", "feedback_form.up.clear"},
	{"feedback_form.down.wrong", "feedback_form.down.unhelpful", "feedback_form.down.unsafe", "feedback_form.down.style"},
}

// FeedbackForm asks for reasons and a comment after a rating; onSubmit sends them.
func FeedbackForm(value *ui.Signal[FeedbackValue], onSubmit func(), opts FeedbackFormOptions) ui.Element {
	if value == nil {
		panic("mujica: FeedbackForm needs a value")
	}
	if onSubmit == nil {
		panic("mujica: FeedbackForm requires non-nil onSubmit")
	}
	rating := func() FeedbackRating {
		if opts.Rating == nil {
			return FeedbackUp
		}
		r := opts.Rating()
		if r != FeedbackUp && r != FeedbackDown {
			panic("mujica: FeedbackForm Rating out of range")
		}
		return r
	}
	busy := func() bool { return opts.Submitting != nil && opts.Submitting() }
	reasons := ui.NewMemoFunc(func() []string {
		if opts.Reasons != nil {
			core.Unique(opts.Reasons, func(r string) string { return r }, "mujica: FeedbackForm")
			return opts.Reasons
		}
		var out []string
		for _, key := range feedbackReasons[rating()] {
			out = append(out, core.Msg(key))
		}
		return out
	}, slices.Equal[[]string])
	title := func() string {
		return core.Msg([2]string{"feedback_form.up.title", "feedback_form.down.title"}[rating()])
	}
	k := core.Tokens()
	d := core.Density()
	col := ui.Column().Style(s.Gap(d.Unit()*3), s.Padding(d.Unit()*4), s.Background(k.Surface), s.BorderWidth(theme.BorderWidth),
		s.BorderColor(k.Border), s.Radius(theme.CardRadius)).Role(ui.RoleGroup).Label(title).Busy(busy)
	cancel := func() {
		if ui.Untrack(busy) {
			return
		}
		slog.Debug("mujica: feedback_form cancel")
		if opts.OnCancel != nil {
			opts.OnCancel()
		}
	}
	col.OnKey(func(e ui.KeyEvent) bool {
		if e.Mods != 0 || e.Key != ui.KeyEscape {
			return false
		}
		cancel()
		return true
	})
	return col.Children(func() {
		ui.Row().Style(s.Gap(d.Unit()*2), s.Align(s.Center)).Children(func() {
			ui.Text(title).Style(s.Font(theme.SerifFont), s.FontSize(core.FontSize(theme.H3Size)), s.TextColor(k.Text))
		})
		ui.Row().Style(s.Wrap(true), s.Gap(d.Unit()*2)).FocusGroup(ui.Horizontal).Children(func() {
			ui.For(reasons, func(r string) string { return r }, func(r string) { feedbackReason(col, value, r, busy) })
		})
		feedbackComment(col, value, busy)
		ui.Row().Style(s.Gap(d.Unit()*2), s.Justify(s.End)).Children(func() {
			input.Button(core.Msg("feedback_form.cancel"), cancel, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Ghost }})
			input.Button(core.Msg("feedback_form.submit"), func() {
				v := value.Peek()
				slog.Debug("mujica: feedback_form submit", "rating", ui.Untrack(rating), "reasons", len(v.Reasons))
				onSubmit()
			}, input.ButtonOptions{Icon: func() *ui.SVG { return icons.Must("check") }, Loading: busy})
		})
	})
}

// feedbackReason is one reason's toggle, which follows and edits value.
func feedbackReason(root ui.Element, value *ui.Signal[FeedbackValue], r string, busy func() bool) {
	chosen := func() bool { return slices.Contains(value.Get().Reasons, r) }
	on := ui.NewSignal(ui.Untrack(chosen))
	ui.Watch(chosen, func(v, _ bool) { on.Set(v) })
	t := input.Toggle(on, r, input.ToggleOptions{})
	t.OnChange(func() {
		v := value.Peek()
		if ui.Untrack(busy) {
			on.Set(slices.Contains(v.Reasons, r))
			return
		}
		if on.Peek() {
			v.Reasons = append(slices.Clone(v.Reasons), r)
		} else {
			v.Reasons = slices.DeleteFunc(slices.Clone(v.Reasons), func(x string) bool { return x == r })
		}
		value.Set(v)
		root.SetChanged()
	})
}

// feedbackComment is the comment field, which follows and edits value.
func feedbackComment(root ui.Element, value *ui.Signal[FeedbackValue], busy func() bool) {
	comment := ui.NewSignal(value.Peek().Comment)
	ui.Watch(func() string { return value.Get().Comment }, func(v, _ string) { comment.Set(v) })
	area, _ := input.TextArea(comment, input.TextAreaOptions{Placeholder: core.Msg("feedback_form.comment"),
		Label: core.Msg("feedback_form.comment"), MinHeight: 72, ReadOnly: busy})
	area.OnChange(func() {
		v := value.Peek()
		v.Comment = comment.Peek()
		value.Set(v)
		root.SetChanged()
	})
}

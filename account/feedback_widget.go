package account

import (
	"fmt"
	"log/slog"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/navigation"
)

// FeedbackKind is what the feedback is about.
type FeedbackKind int

const (
	FeedbackBug FeedbackKind = iota
	FeedbackIdea
	FeedbackPraise
	FeedbackOther
)

// Feedback is what a FeedbackWidget sends.
type Feedback struct {
	Kind FeedbackKind
	Text string
}

// FeedbackWidgetState holds the draft and its form state.
type FeedbackWidgetState struct {
	Draft struct {
		Kind ui.Signal[FeedbackKind]
		Text ui.Signal[string]
	}
	Form input.FormState
}

// EndSubmit clears successful drafts and preserves failed ones.
func (st *FeedbackWidgetState) EndSubmit(err string) {
	st.Form.EndSubmit(err)
	if err == "" {
		st.Draft.Text.Set("")
	}
}

// FeedbackWidgetOptions configure a FeedbackWidget.
type FeedbackWidgetOptions struct {
	// Attachments builds the caller-provided screenshot or file slot.
	Attachments func()
	// MinLength is the fewest characters accepted; zero means 10.
	MinLength int
}

// FeedbackWidget validates feedback and submits it once; finish with EndSubmit.
func FeedbackWidget(st *FeedbackWidgetState, onSubmit func(f Feedback), opts FeedbackWidgetOptions) ui.Element {
	if st == nil {
		panic(fmt.Sprintf("mujica: %s requires non-nil %s", "FeedbackWidget", "state"))
	}
	if onSubmit == nil {
		panic(fmt.Sprintf("mujica: %s requires non-nil %s", "FeedbackWidget", "onSubmit"))
	}
	if opts.MinLength < 0 {
		panic("mujica: FeedbackWidget MinLength cannot be negative")
	}
	kind := ui.NewMemo(func() FeedbackKind {
		f := st.Draft.Kind.Get()
		if f < FeedbackBug || f > FeedbackOther || opts.MinLength > 2000 {
			panic("mujica: FeedbackWidget invalid kind or length")
		}
		return f
	})
	minLen := opts.MinLength
	if minLen == 0 {
		minLen = 10
	}
	c, d := ui.Current(), core.Density()
	root := ui.Column().Style(s.Gap(d.Unit()*4), s.Width(420), s.Align(s.Stretch))
	off := core.Disabled(root)
	chosen := ui.NewSignal(strconv.Itoa(int(ui.Untrack(kind.Get))))
	ui.Watch(kind.Get, func(f, _ FeedbackKind) { chosen.Set(strconv.Itoa(int(f))) })
	var segments []navigation.Segment
	for f := FeedbackBug; f <= FeedbackOther; f++ {
		segments = append(segments, navigation.Segment{ID: strconv.Itoa(int(f)), Label: core.Msg(fmt.Sprintf("feedback_widget.kind%d", f))})
	}
	short, message := core.Msg("feedback_widget.short"), core.Msg("feedback_widget.message")
	send, clearLabel := core.Msg("feedback_widget.send"), core.Msg("feedback_widget.clear")
	return root.Children(func() {
		control := navigation.SegmentedControl(chosen, segments, navigation.SegmentedControlOptions{Equal: true, Label: core.Msg("feedback_widget.kind")})
		control.OnChange(func() {
			if st.Form.Submitting() {
				chosen.Set(strconv.Itoa(int(st.Draft.Kind.Peek())))
				return
			}
			f, err := strconv.Atoi(chosen.Peek())
			if err != nil {
				panic(err)
			}
			st.Draft.Kind.Set(FeedbackKind(f))
			root.SetChanged()
		})
		input.Form(&st.Form, func() {
			sent := Feedback{Kind: st.Draft.Kind.Peek(), Text: st.Draft.Text.Peek()}
			// Whether the widget is off is known once it is laid out.
			c.Post(func() {
				// A submit asked for by code while the widget is off is dropped.
				if off() {
					st.Form.EndSubmit("")
					return
				}
				slog.Debug("mujica: feedback_widget submitted", "kind", sent.Kind)
				onSubmit(sent)
			})
		}, input.FormOptions{SubmitLabel: func() string { return send }, ResetLabel: clearLabel, OnReset: func() { root.SetChanged() }}, func(f *input.FormScope) {
			input.FormItem(f, "text", &st.Draft.Text, input.FormItemOptions[string]{Label: message, Required: true, Initial: st.Draft.Text.Peek(),
				Validate: func(v string) string {
					if n := len([]rune(strings.TrimSpace(v))); n < minLen {
						return fmt.Sprintf(short, minLen)
					}
					return ""
				}}, func() ui.Element {
				_, in := input.TextArea(&st.Draft.Text, input.TextAreaOptions{MinHeight: 96, MaxLength: func() int { return 2000 }, ReadOnly: st.Form.Submitting})
				in.OnChange(func() { root.SetChanged() })
				return in
			})
			if opts.Attachments != nil {
				ui.Column().Style(s.Gap(d.Unit())).Disabled(st.Form.Submitting).Children(opts.Attachments)
			}
		})
	})
}

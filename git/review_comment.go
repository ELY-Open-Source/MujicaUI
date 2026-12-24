package git

import (
	"fmt"
	"log/slog"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/display"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ReviewMessage is one comment of a review thread.
type ReviewMessage struct {
	Author string
	When   time.Time
	Body   string
}

// ReviewThread is a line-level review discussion.
type ReviewThread struct {
	File     string
	Line     int
	Resolved bool
	Messages []ReviewMessage
}

// ReviewCommentOptions configure a ReviewComment.
type ReviewCommentOptions struct {
	// TimeFormat lays out message times; empty means "2006-01-02 15:04".
	TimeFormat string
	// OnReply runs with the reply sent.
	OnReply func(text string)
	// OnResolve and OnReopen run on their buttons.
	OnResolve, OnReopen func()
}

// ReviewComment shows a line's review thread; draft is the reply.
func ReviewComment(thread func() ReviewThread, draft *ui.Signal[string], opts ReviewCommentOptions) ui.Element {
	if thread == nil {
		panic("mujica: ReviewComment requires non-nil thread")
	}
	if draft == nil {
		panic("mujica: ReviewComment requires non-nil draft")
	}
	get := func() ReviewThread {
		t := thread()
		if t.File == "" || t.Line <= 0 || len(t.Messages) == 0 {
			panic("mujica: ReviewThread needs a File, a positive Line and a message")
		}
		return t
	}
	ui.Untrack(get)
	k := core.Tokens()
	u := core.Density().Unit()
	small := core.FontSize(theme.CaptionSize)
	layout := gitTimeLayout(opts.TimeFormat)
	card := ui.Column().Style(s.Align(s.Stretch), s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border),
		s.Radius(theme.CardRadius), s.Overflow(s.Clip))
	resolved := func() bool { return get().Resolved }
	act := func(event string, fn func()) {
		t := get()
		slog.Debug("mujica: review comment "+event, "file", t.File, "line", t.Line)
		if fn != nil {
			fn()
		}
	}
	send := func() {
		text := strings.TrimSpace(draft.Peek())
		if text == "" {
			return
		}
		draft.Set("")
		card.SetChanged()
		act("reply", func() {
			if opts.OnReply != nil {
				opts.OnReply(text)
			}
		})
	}
	secondary := func() input.ButtonVariant { return input.Secondary }
	svg := func(name string) func() *ui.SVG { return func() *ui.SVG { return icons.Must(name) } }
	return card.Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(u*2), s.Padding(u*2, u*3), s.Background(k.Background), s.FontSize(small)).Children(func() {
			ui.Icon(icons.Must("message-square")).Style(s.Size(14, 14), s.TextColor(k.TextMuted))
			ui.Text(func() string { t := get(); return fmt.Sprintf("%s:%d", t.File, t.Line) }).
				Style(s.Font(theme.MonoFont), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
			ui.Show(resolved, func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(u), s.TextColor(k.Success)).Children(func() {
					ui.Icon(icons.Must("circle-check")).Style(s.Size(14, 14))
					ui.Text(core.Msg("review_comment.resolved")).Style(s.FontWeight(600))
				})
			})
		})
		ui.Dynamic(func() {
			for i, m := range get().Messages {
				ui.Column().Style(s.Gap(u), s.Padding(u*3, u*4)).Children(func() {
					if i > 0 {
						ui.Box().Style(s.Height(1), s.Background(k.Border), s.Margin(0, 0, u*2, 0)).Role(ui.RoleNone)
					}
					ui.Row().Style(s.Align(s.Center), s.Gap(u*2)).Children(func() {
						display.Avatar(m.Author, display.AvatarOptions{Size: 20})
						ui.Text(m.Author).Style(s.FontWeight(600), s.SingleLine(true))
						ui.Text(m.When.Format(layout)).Style(s.FontSize(small), s.TextColor(k.TextMuted), s.FontFeatures("tnum"))
					})
					ui.Text(m.Body)
				})
			}
		})
		ui.Box().Style(s.Height(1), s.Background(k.Border)).Role(ui.RoleNone)
		ui.Column().Style(s.Gap(u*2), s.Padding(u*3), s.Align(s.Stretch)).Children(func() {
			ui.Show(resolved, func() {
				ui.Row().Style(s.Justify(s.End)).Children(func() {
					input.Button(core.Msg("review_comment.reopen"), func() { act("reopen", opts.OnReopen) },
						input.ButtonOptions{Variant: secondary, Icon: svg("rotate-ccw")})
				})
			}, func() {
				field, _ := input.TextArea(draft, input.TextAreaOptions{Placeholder: core.Msg("review_comment.placeholder"),
					Label: core.Msg("review_comment.field"), MinHeight: 56, MaxHeight: 160, OnSubmit: send})
				field.OnChange(func() { card.SetChanged() })
				ui.Row().Style(s.Gap(u*2), s.Justify(s.End)).Children(func() {
					input.Button(core.Msg("review_comment.resolve"), func() { act("resolve", opts.OnResolve) },
						input.ButtonOptions{Variant: secondary, Icon: svg("check")})
					input.Button(core.Msg("review_comment.reply"), send, input.ButtonOptions{Icon: svg("reply")}).
						Disabled(func() bool { return strings.TrimSpace(draft.Get()) == "" })
				})
			})
		})
	})
}

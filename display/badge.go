package display

import (
	"fmt"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// BadgeTone is a badge's emphasis. The zero value is BadgeAccent.
type BadgeTone int

const (
	BadgeAccent BadgeTone = iota
	BadgeNeutral
	BadgeSuccess
	BadgeWarning
	BadgeDanger
	BadgeInfo
)

// BadgePosition places a badge; zero is inline.
type BadgePosition int

const (
	BadgeInline BadgePosition = iota
	BadgeTopRight
	BadgeTopLeft
	BadgeBottomRight
	BadgeBottomLeft
)

// BadgeOptions configure a Badge. All but Text and Count is read once.
type BadgeOptions struct {
	// Text follows and shows as is; when nil or empty, Count shows instead.
	Text func() string
	// Count follows and must not be negative; zero without Text hides the badge.
	Count func() int
	// Max caps the shown count as "Max+"; zero means 99.
	Max      int
	Tone     BadgeTone
	Position BadgePosition
	// Label says what is counted; read before the full value.
	Label string
}

// badgeValue is what a badge shows and what it reads.
type badgeValue struct{ shown, full string }

// Badge shows text or a count, inline or cornered.
func Badge(opts BadgeOptions, content func()) ui.Element {
	if opts.Max < 0 {
		panic("mujica: Badge Count and Max must not be negative")
	}
	if (opts.Position == BadgeInline) != (content == nil) {
		panic("mujica: Badge needs content exactly when Position is not BadgeInline")
	}
	text, count := optional(opts.Text), optional(opts.Count)
	value := ui.NewMemo(func() badgeValue { return badgeText(text(), count(), opts.Max) })
	if opts.Position == BadgeInline {
		return badgePill(opts, value)
	}
	at := badgeAnchor(opts.Position)
	return ui.Box().Style(s.NoShrink(true), s.AlignSelf(s.Start), s.Align(s.Start)).Children(func() {
		content()
		badgePill(opts, value).Style(s.Attach(at, s.AnchorCenter))
	})
}

func badgeText(text string, count, limit int) badgeValue {
	if count < 0 {
		panic("mujica: Badge Count and Max must not be negative")
	}
	if text != "" {
		return badgeValue{text, text}
	}
	if count == 0 {
		return badgeValue{}
	}
	if limit == 0 {
		limit = 99
	}
	full := strconv.Itoa(count)
	if count > limit {
		return badgeValue{strconv.Itoa(limit) + "+", full}
	}
	return badgeValue{full, full}
}

// badgeEmpty takes no room but keeps its place, as a gap, in a row.
var badgeEmpty = s.Of(s.Size(0, 0), s.MinWidth(0), s.MinHeight(0), s.Padding(0), s.BorderWidth(0), s.Invisible(true))

func badgePill(opts BadgeOptions, value *ui.Memo[badgeValue]) ui.Element {
	bg, fg, border := badgeColors(core.Tokens(), opts.Tone)
	side := core.FontSize(18)
	p := ui.Row().Style(s.Justify(s.Center), s.MinWidth(side), s.MinHeight(side), s.Padding(0, 5), s.Radius(theme.CardRadius),
		s.Background(bg), s.NoShrink(true))
	if border.IsSet() {
		p.Style(s.BorderWidth(theme.BorderWidth), s.BorderColor(border))
	}
	p.Style(s.When(func() bool { return value.Get().shown == "" }, badgeEmpty))
	p.Role(ui.RoleStatus).Label(func() string {
		if opts.Label != "" {
			return opts.Label + " " + value.Get().full
		}
		return value.Get().full
	})
	return p.Children(func() {
		ui.Text(func() string { return value.Get().shown }).Style(s.FontSize(core.FontSize(theme.CaptionSize-1)), s.FontWeight(600),
			s.TextColor(fg), s.FontFeatures("tnum"), s.SingleLine(true))
	})
}

func badgeColors(k theme.Tokens, t BadgeTone) (bg, fg, border s.Color) {
	switch t {
	case BadgeAccent:
		return k.Accent, k.OnAccent, s.Color{}
	case BadgeNeutral:
		return k.SurfaceHover, k.Text, k.Border
	case BadgeSuccess:
		return k.Surface, k.Success, k.Success
	case BadgeWarning:
		return k.Surface, k.Warning, k.Warning
	case BadgeDanger:
		return k.DangerFill, k.OnDanger, s.Color{}
	case BadgeInfo:
		return k.Surface, k.Info, k.Info
	}
	panic(fmt.Sprintf("mujica: unknown BadgeTone %d", t))
}

func badgeAnchor(p BadgePosition) s.Anchor {
	switch p {
	case BadgeTopRight:
		return s.AnchorTopRight
	case BadgeTopLeft:
		return s.AnchorTopLeft
	case BadgeBottomRight:
		return s.AnchorBottomRight
	case BadgeBottomLeft:
		return s.AnchorBottomLeft
	}
	panic(fmt.Sprintf("mujica: unknown BadgePosition %d", p))
}

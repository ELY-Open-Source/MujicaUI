package display

import (
	"unicode"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// AvatarOptions configure an Avatar.
type AvatarOptions struct {
	// Image follows; nil, itself or its result, falls back to initials, icon.
	Image func() *ui.Bitmap
	// Size is the diameter in DIPs; zero means 32. It is read once.
	Size float32
}

type avatarLook int

const (
	avatarIcon avatarLook = iota
	avatarLetters
	avatarPicture
)

// Avatar shows a person as picture, initials or icon.
func Avatar[N ui.StringValue](name N, opts AvatarOptions) ui.Element {
	if core.IsNil(name) {
		panic("mujica: Avatar requires non-nil name")
	}
	size := opts.Size
	if size < 0 {
		panic("mujica: Avatar Size must not be negative")
	}
	if size == 0 {
		size = 32
	}
	k, unnamed, read, picture := core.Tokens(), core.Msg("avatar.unnamed"), core.Str(name), optional(opts.Image)
	initials := ui.NewMemo(func() string { return avatarInitials(read()) })
	look := ui.NewMemo(func() avatarLook {
		switch {
		case picture() != nil:
			return avatarPicture
		case initials.Get() != "":
			return avatarLetters
		}
		return avatarIcon
	})
	is := func(l avatarLook) func() bool { return func() bool { return look.Get() == l } }
	edge := s.Of(s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border))
	return ui.Box().Style(s.Size(size), s.Radius(size/2), s.Overflow(s.Clip), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
		s.When(is(avatarLetters), s.Background(k.Selection), edge), s.When(is(avatarIcon), s.Background(k.SurfaceHover), edge)).
		Role(ui.RoleImage).Label(func() string {
		if text := read(); text != "" {
			return text
		}
		return unnamed
	}).Children(func() {
		ui.DynamicOn(look.Get, func(l avatarLook) {
			switch l {
			case avatarPicture:
				ui.Image(func() ui.ImageSource { return picture() }).Fit(ui.Cover).Style(s.Size(size))
			case avatarLetters:
				ui.Text(initials).Style(s.Font(theme.SerifFont), s.FontWeight(600), s.TextColor(k.AccentText), s.SingleLine(true),
					s.FontSize(func() float32 { return size * avatarInitialsScale(initials.Get()) }))
			case avatarIcon:
				Icon("user", IconOptions{Size: size * 0.5, Tone: IconMuted})
			}
		})
	})
}

// avatarInitials returns first letters of first and last words.
func avatarInitials(name string) string {
	var first, last rune
	inWord := false
	for _, r := range name {
		letter := unicode.IsLetter(r) || unicode.IsDigit(r)
		if letter && !inWord {
			if first == 0 {
				first = unicode.ToUpper(r)
			} else {
				last = unicode.ToUpper(r)
			}
		}
		inWord = letter
	}
	switch {
	case first == 0:
		return ""
	case last == 0:
		return string(first)
	}
	return string([]rune{first, last})
}

// avatarInitialsScale fits two letters inside the circle.
func avatarInitialsScale(initials string) float32 {
	if len([]rune(initials)) > 1 {
		return 0.34
	}
	return 0.42
}

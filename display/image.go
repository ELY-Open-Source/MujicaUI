package display

import (
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ImageOptions configure an Image. Sizes, Crop and Alt are read once.
type ImageOptions struct {
	// Width, Height in DIPs; zero uses src size or 160×120.
	Width, Height float32
	// Crop covers and crops the box; false fits inside.
	Crop bool
	// Alt describes the picture for assistive technology.
	Alt string
	// Loading follows the caller's load in progress.
	Loading func() bool
	// Err follows the caller's load failure and shows it with a retry button.
	Err func() error
	// OnRetry runs as the user presses the retry button.
	OnRetry func()
}

// imageBlank sizes the box of a nil src: 160×120.
var imageBlank = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="160" height="120"/>`))

// imageErrorTextWidth is the room the error text needs.
const imageErrorTextWidth = 120

type imageState int

const (
	imageLoaded imageState = iota
	imageEmpty
	imageLoading
	imageFailed
)

// Image shows a bitmap or SVG; nil shows a placeholder.
func Image[V ui.ImageValue](src V, opts ImageOptions) ui.Element {
	if opts.Width < 0 || opts.Height < 0 {
		panic("mujica: Image Width and Height must not be negative")
	}
	read, loading, failure := imageSource(src), optional(opts.Loading), optional(opts.Err)
	state := ui.NewMemo(func() imageState {
		switch {
		case failure() != nil:
			return imageFailed
		case loading():
			return imageLoading
		case read() == nil:
			return imageEmpty
		}
		return imageLoaded
	})
	shown := func() ui.ImageSource {
		if v := read(); v != nil {
			return v
		}
		return imageBlank
	}
	box := ui.Row().Style(s.Align(s.Stretch), s.MinWidth(0), s.MaxWidth(s.Percent(100)))
	return box.Children(func() {
		// The picture is laid out, hidden, in every state, so that all have one box.
		pic := ui.Image(shown)
		if opts.Crop {
			pic.Fit(ui.Cover)
		}
		if opts.Alt != "" {
			pic.Label(opts.Alt)
		}
		// Its own width is the box's first size; from there it takes the box's.
		pic.Style(s.Radius(theme.ControlRadius), s.Invisible(func() bool { return state.Get() != imageLoaded }),
			s.Height(s.Auto), s.MinWidth(0), s.Grow(1))
		if opts.Width > 0 {
			box.Style(s.Width(opts.Width), s.MaxWidth(s.Auto), s.NoShrink(true))
		}
		if opts.Height > 0 {
			box.Style(s.Height(opts.Height))
		} else {
			box.Style(s.AspectRatio(func() float32 { return imageRatio(shown()) }))
		}
		ui.DynamicOn(state.Get, func(st imageState) {
			if st != imageLoaded {
				imageLayers(box.Size(), st, opts)
			}
		})
	})
}

// imageRatio is width by height; zero for a source without a size.
func imageRatio(src ui.ImageSource) float32 {
	var w, h float32
	switch v := src.(type) {
	case *ui.Bitmap:
		iw, ih := v.Size()
		w, h = float32(iw), float32(ih)
	case *ui.SVG:
		w, h = v.Size()
	}
	if h == 0 {
		return 0
	}
	return w / h
}

// imageSource reads src; a nil picture, itself or as a result, is a nil source.
func imageSource[V ui.ImageValue](src V) func() ui.ImageSource {
	var read func() ui.ImageSource
	switch x := any(src).(type) {
	case ui.ImageSource:
		read = func() ui.ImageSource { return x }
	case func() ui.ImageSource:
		read = x
	case interface{ Get() ui.ImageSource }:
		if !core.IsNil(x) {
			read = x.Get
		}
	}
	if read == nil {
		panic("mujica: Image requires non-nil src")
	}
	return func() ui.ImageSource {
		if v := read(); !core.IsNil(v) {
			return v
		}
		return nil
	}
}

var imageOver = s.Of(s.Position(s.Absolute), s.Insets(0), s.Align(s.Center), s.Justify(s.Center))

// imageLayers builds the state layers over the hidden picture.
func imageLayers(room ui.Reader[ui.Size], st imageState, opts ImageOptions) {
	u := core.Density().Unit()
	// The clipped backdrop; Retry sits above it, unclipped.
	back := ui.Box().Style(imageOver, s.Overflow(s.Clip), s.Radius(theme.ControlRadius), s.Background(s.Palette.SurfaceHover),
		s.BorderWidth(theme.BorderWidth), s.BorderColor(core.Tokens().Border))
	switch st {
	case imageFailed:
		text := core.Msg("image.error")
		problem := func() string {
			if err := opts.Err(); err != nil {
				return err.Error()
			}
			return ""
		}
		ui.Row().Style(imageOver, s.Gap(u*2)).Role(ui.RoleGroup).Label(text).Description(opts.Alt).Error(problem).Children(func() {
			imageRetry(problem, func() {
				slog.Debug("mujica: image retry", "alt", opts.Alt)
				if opts.OnRetry != nil {
					opts.OnRetry()
				}
			})
			ui.Show(func() bool {
				r := room.Get()
				return r.Width >= theme.MinHitSize+u*4+imageErrorTextWidth && r.Height >= theme.MinHitSize
			}, func() {
				ui.Text(text).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(s.Palette.Danger), s.SingleLine(true))
			})
		})
	case imageLoading:
		text := core.Msg("image.loading")
		back.Role(ui.RoleImage).Label(text).Description(opts.Alt).Children(func() {
			ui.DynamicOn(func() float32 { return max(8, min(20, room.Get().Height-4)) }, func(size float32) {
				core.Spinner(core.SpinnerOptions{Size: size, Label: func() string { return text }})
			})
		})
	case imageEmpty:
		back.Role(ui.RoleImage).Label(core.Msg("image.placeholder")).Description(opts.Alt).Children(func() {
			Icon("image", IconOptions{Size: 24, Tone: IconMuted})
		})
	}
}

var imageRetryLook = s.Of(
	s.Size(s.Length(theme.MinHitSize), s.Length(theme.MinHitSize)), s.NoShrink(true), s.Radius(theme.ControlRadius),
	s.Background(s.Palette.Surface),
	s.BorderWidth(theme.BorderWidth), s.BorderColor(s.Palette.Border), s.TextColor(s.Palette.Danger),
	s.Hover(s.Background(s.Palette.SurfaceHover)), s.Pressed(s.Background(s.Palette.Selection)))

// imageRetry is the 28 DIP icon-only retry button.
func imageRetry(problem func() string, onClick func()) {
	ui.ButtonBase().Style(imageRetryLook, core.ColorFade).Label(core.Msg("image.retry")).Tooltip(problem).OnClick(onClick).
		Children(func() { Icon("refresh-cw", IconOptions{Size: 16}) })
}

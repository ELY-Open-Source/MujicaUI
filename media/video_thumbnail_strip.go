package media

import (
	"fmt"
	"log/slog"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// StripFrame is one thumbnail of a VideoThumbnailStrip.
type StripFrame struct {
	// ID identifies the frame; unique.
	ID string
	// Image is a bitmap or SVG; nil leaves it empty.
	Image ui.ImageSource
	At    time.Duration
}

// VideoThumbnailStripOptions configure a VideoThumbnailStrip.
type VideoThumbnailStripOptions struct {
	// FrameWidth is each cell's width; zero means 96.
	FrameWidth float32
}

const stripGap = 4

// VideoThumbnailStrip shows the frames fitting around current.
func VideoThumbnailStrip[V ui.ListValue[StripFrame]](current *ui.Signal[int], frames V, opts VideoThumbnailStripOptions) ui.Element {
	const outside = "mujica: VideoThumbnailStrip current out of range"
	if opts.FrameWidth < 0 {
		panic("mujica: VideoThumbnailStrip FrameWidth must not be negative")
	}
	need(current, "mujica: VideoThumbnailStrip requires non-nil value signal")
	need(frames, outside)
	read := core.List[StripFrame](frames)
	id := func(f StripFrame) string { return f.ID }
	all := checked(read, func(list []StripFrame) { core.Unique(list, id, "mujica: VideoThumbnailStrip") })
	at := ui.NewMemo(func() int {
		i, n := current.Get(), len(all.Get())
		if i < 0 || i >= n {
			panic(outside)
		}
		return i
	})
	ui.Untrack(at.Get)
	fw := opts.FrameWidth
	if fw == 0 {
		fw = 96
	}
	fh := fw * 9 / 16
	k := core.Tokens()
	row := ui.Row()
	row.Style(s.Gap(core.Density().Unit()), s.Align(s.Center))
	jump := func(i int) {
		i = max(0, min(len(all.Peek())-1, i))
		if i != current.Peek() {
			current.Set(i)
			slog.Debug("mujica: video_strip jump", "index", i)
			row.SetChanged()
		}
	}
	last := func() bool { return at.Get() == len(all.Get())-1 }
	position := core.Msg("video_thumbnail_strip.position")
	return row.Children(func() {
		core.IconAction(icons.Must("chevron-left"), core.Msg("video_thumbnail_strip.previous"), func() { jump(current.Peek() - 1) }).
			Disabled(func() bool { return at.Get() == 0 })
		view := ui.Row().Focusable().Role(ui.RoleGroup).Label(core.Msg("video_thumbnail_strip.label")).Description(func() string {
			i := at.Get()
			return fmt.Sprintf(position, i+1, len(all.Get()), core.MediaClock(all.Get()[i].At))
		})
		view.Style(s.Grow(1), s.MinWidth(fw), s.Height(fh+4), s.Gap(stripGap), s.Overflow(s.Clip))
		view.Style(s.Radius(theme.ControlRadius))
		view.OnKey(func(ev ui.KeyEvent) bool {
			if ev.Mods != 0 {
				return false
			}
			i, ok := chartCursor(ev.Key, current.Peek(), len(all.Peek()))
			if ok {
				jump(i)
			}
			return ok
		})
		core.IconAction(icons.Must("chevron-right"), core.Msg("video_thumbnail_strip.next"), func() { jump(current.Peek() + 1) }).
			Disabled(last)
		// Only frames that fit are built, around current.
		width, start := view.Size(), 0
		shown := ui.NewMemoFunc(func() []StripFrame {
			list, i := all.Get(), at.Get()
			n := max(1, int((width.Get().Width+stripGap)/(fw+stripGap)))
			start = max(0, min(start, i, len(list)-n))
			if i >= start+n {
				start = i - n + 1
			}
			return list[start:min(len(list), start+n)]
		}, nil)
		view.Children(func() {
			ui.For(shown, id, func(f StripFrame) {
				index := func() int { return slices.IndexFunc(all.Get(), func(o StripFrame) bool { return o.ID == f.ID }) }
				frame := func() StripFrame {
					if i := index(); i >= 0 {
						return all.Get()[i]
					}
					return f
				}
				stripCell(k, frame, func() bool { return index() == at.Get() }, func() { jump(index()) }, fw, fh)
			})
		})
	})
}

// stripCell draws one frame; a click runs pick.
func stripCell(k theme.Tokens, f func() StripFrame, on func() bool, pick func(), fw, fh float32) {
	cell := ui.Box().OnClick(pick)
	cell.Style(s.Size(s.Length(fw), s.Length(fh)), s.NoShrink(true), s.Radius(theme.ControlRadius), s.Overflow(s.Clip), s.Background(VideoBlack),
		s.Cursor(s.CursorPointer), s.AlignSelf(s.Center), s.Dynamic(func() s.Attr {
			if on() {
				return s.Of(s.BorderWidth(2), s.BorderColor(k.AccentText))
			}
			return s.Of(s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border))
		}))
	cell.Children(func() {
		ui.Show(func() bool { return f().Image != nil }, func() {
			ui.Image(func() ui.ImageSource { return f().Image }).Fit(ui.Cover).Style(s.Size(s.Length(fw), s.Length(fh)))
		})
		ui.Text(func() string { return core.MediaClock(f().At) }).Style(s.Position(s.Absolute), s.Left(4), s.Bottom(3),
			s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(s.Hex("#F2EBDD")), s.Background(s.RGBA(0, 0, 0, 0.6)), s.FontFeatures("tnum"))
		ui.Show(on, func() {
			ui.Box().Style(s.Position(s.Absolute), s.Top(3), s.Right(3), s.Size(10, 10)).Draw(func(p *ui.Painter, r ui.Rect) {
				p.FillPath(internal.Diamond(r.X+5, r.Y+5, 10), k.AccentText)
			})
		})
	})
}

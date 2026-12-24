package chat

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/display"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// GridImage is one picture of an ImageGrid; the caller loads it.
type GridImage struct {
	// ID identifies the picture; required, unique.
	ID     string
	Source ui.ImageSource
	Alt    string
	// Loading and Err show the caller's load in progress or failure.
	Loading bool
	Err     error
}

// ImageGridOptions configure an ImageGrid.
type ImageGridOptions struct {
	// OnRetry runs as the user retries the failed picture with this ID.
	OnRetry func(id string)
}

func (im GridImage) loaded() bool { return im.Source != nil && !im.Loading && im.Err == nil }

// ImageGrid lays out 1 to 9 pictures; a click on a loaded one opens the ImageViewer.
func ImageGrid[V ui.ListValue[GridImage]](images V, opts ImageGridOptions) ui.Element {
	if core.IsNil(images) {
		panic("mujica: ImageGrid requires non-nil images")
	}
	read := core.List[GridImage](images)
	key := func(im GridImage) string { return im.ID }
	all := ui.NewMemoFunc(func() []GridImage {
		list := read()
		if len(list) < 1 || len(list) > 9 {
			panic("mujica: ImageGrid shows 1 to 9 images")
		}
		core.Unique(list, key, "mujica: ImageGrid")
		return list
	}, func(_, _ []GridImage) bool { return false })
	viewable := ui.NewMemoFunc(func() []data.ViewerImage {
		var out []data.ViewerImage
		for _, im := range all.Get() {
			if im.loaded() {
				out = append(out, data.ViewerImage{ID: im.ID, Source: im.Source, Alt: im.Alt})
			}
		}
		return out
	}, func(_, _ []data.ViewerImage) bool { return false })
	count := func() int { return len(all.Get()) }
	k := core.Tokens()
	u := core.Density().Unit()
	open, index := ui.NewSignal(false), ui.NewSignal(0)
	columns := func() s.TrackList {
		switch count() {
		case 1:
			return s.Repeat(1, s.FitContent())
		case 2, 4:
			return s.Repeat(2, s.FitContent())
		}
		return s.Repeat(3, s.FitContent())
	}
	root := ui.Box().Style(s.Columns(columns), s.Gap(u), s.AlignSelf(s.Start))
	off := core.Disabled(root)
	return root.Children(func() {
		ui.For(all, key, func(first GridImage) {
			id := first.ID
			now := func() GridImage {
				for _, im := range all.Get() {
					if im.ID == id {
						return im
					}
				}
				return first
			}
			side := func() float32 {
				if count() == 1 {
					return 280
				}
				return 120
			}
			// Only a loaded picture is a button; a failed one keeps its retry.
			ui.DynamicOn(func() bool { return now().loaded() }, func(loaded bool) {
				var b ui.Element
				if loaded {
					b = ui.ButtonBase().Label(func() string { return now().Alt })
					b.OnClick(func() {
						for i, v := range viewable.Peek() {
							if v.ID == id {
								index.Set(i)
								open.Set(true)
							}
						}
						slog.Debug("mujica: image_grid open", "id", id)
					})
				} else {
					b = ui.Box()
				}
				b.Style(s.Width(side), s.Height(side), s.Radius(theme.ControlRadius), s.Overflow(s.Clip), s.BorderColor(k.Border)).Children(func() {
					ui.DynamicOn(func() string { return fmt.Sprint(count() == 1, now().Alt) }, func(string) {
						w, alt := float32(120), ui.Untrack(func() string { return now().Alt })
						if ui.Untrack(count) == 1 {
							w = 280
						}
						display.Image(func() ui.ImageSource { return now().Source }, display.ImageOptions{Width: w, Height: w, Crop: true, Alt: alt,
							Loading: func() bool { return now().Loading }, Err: func() error { return now().Err },
							OnRetry: func() {
								slog.Debug("mujica: image_grid retry", "id", id)
								if opts.OnRetry != nil {
									opts.OnRetry(id)
								}
							}})
					})
				})
			})
		})
		ui.Watch(func() bool { return off() || len(viewable.Get()) == 0 }, func(shut, _ bool) {
			if shut {
				open.Set(false)
			}
		})
		ui.Watch(func() int { return len(viewable.Get()) }, func(n, _ int) {
			if n > 0 && index.Peek() >= n {
				index.Set(n - 1)
			}
		})
		data.ImageViewer(open, index, viewable, data.ImageViewerOptions{})
	})
}

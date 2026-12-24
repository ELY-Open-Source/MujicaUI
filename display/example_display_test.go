package display_test

import (
	"errors"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/display"
)

func ExampleText() {
	view := func() {
		core.Use(nil, func() {
			name, saveErr := ui.NewSignal("Coronation.md"), ui.NewSignal("")
			ui.Column().Children(func() {
				display.Text("Order ID: 4821-AX", display.TextOptions{Selectable: true})
				display.Text("A long note that stops after two lines.", display.TextOptions{MaxLines: 2})
				display.EditableText(name, display.EditableTextOptions{Error: saveErr.Get}).OnChange(func() {
					saveErr.Set("") // save name here; set saveErr on failure
				})
			})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleHeading() {
	view := func() {
		core.Use(nil, func() {
			subtitle := func() string { return "Winter ceremonies" }
			ui.Column().Children(func() {
				display.Heading("The Grand Hall", display.HeadingOptions{Subtitle: subtitle, Divider: true})
				display.Heading("Guest Ledger", display.HeadingOptions{Level: 2})
			})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleIcon() {
	view := func() {
		core.Use(nil, func() {
			ui.Row().Style(s.Gap(8)).Children(func() {
				display.Icon("star", display.IconOptions{})
				display.Icon("circle-check", display.IconOptions{Size: 20, Tone: display.IconSuccess, Label: "Done"})
			})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleImage() {
	var photo *ui.Bitmap // decode once with ui.DecodeBitmap, outside the view
	view := func() {
		core.Use(nil, func() {
			loading, loadErr := ui.NewSignal(false), ui.NewSignal(errors.New("timeout"))
			display.Image(photo, display.ImageOptions{
				Width: 160, Height: 120, Crop: true, Alt: "Hall of mirrors",
				Loading: loading.Get, Err: loadErr.Get,
				OnRetry: func() {
					loading.Set(true) // start loading again here
					loadErr.Set(nil)
				},
			})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleAvatar() {
	view := func() {
		core.Use(nil, func() {
			ui.Row().Style(s.Gap(8)).Children(func() {
				display.Avatar("Sakiko Togawa", display.AvatarOptions{Size: 40})
				display.Avatar("", display.AvatarOptions{})
			})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleAvatarGroup() {
	people := []display.AvatarItem{
		{ID: "sakiko", Name: "Sakiko Togawa"}, {ID: "uika", Name: "Uika Misumi"}, {ID: "mutsumi", Name: "Mutsumi Wakaba"},
		{ID: "umiri", Name: "Umiri Yahata"}, {ID: "nyamu", Name: "Nyamu Yutenji"},
	}
	view := func() {
		core.Use(nil, func() {
			display.AvatarGroup(people, display.AvatarGroupOptions{Max: 3})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleBadge() {
	view := func() {
		core.Use(nil, func() {
			unread, text := ui.NewSignal(120), func() string { return "New" }
			ui.Column().Children(func() {
				display.Badge(display.BadgeOptions{Text: text, Tone: display.BadgeNeutral}, nil)
				display.Badge(display.BadgeOptions{Count: unread.Get, Label: "Unread", Position: display.BadgeTopRight}, func() {
					display.Avatar("Sakiko Togawa", display.AvatarOptions{})
				})
			})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleTag() {
	view := func() {
		core.Use(nil, func() {
			tags := ui.NewSignalFunc([]string{"Baroque", "Gothic"}, slices.Equal)
			ui.Row().Style(s.Gap(8)).Children(func() {
				ui.For(tags, func(tag string) string { return tag }, func(tag string) {
					display.Tag(tag, display.TagOptions{Icon: "star", OnClick: func() {}, OnClose: func() {
						tags.Set(slices.DeleteFunc(slices.Clone(tags.Peek()), func(t string) bool { return t == tag }))
					}})
				})
			})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleLink() {
	view := func() {
		core.Use(nil, func() {
			details, charter := ui.NewSignal(false), func() string { return "https://example.com/charter" }
			ui.Column().Children(func() {
				display.Link("Read the charter", display.LinkOptions{URL: charter})
				display.Link("Show details", display.LinkOptions{OnClick: func() { details.Set(!details.Peek()) }})
			})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleKbd() {
	view := func() {
		core.Use(nil, func() {
			ui.Row().Style(s.Gap(6)).Children(func() {
				display.Text("Command palette", display.TextOptions{})
				display.Kbd([]string{"Mod", "Shift", "P"})
			})
		})
	}
	ui.Render(view, 400, 300, 1)
}

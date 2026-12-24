package main

import (
	"errors"
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/display"
)

var displayPicture = func() *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="240" height="160" viewBox="0 0 240 160">
<rect width="240" height="160" fill="#2B2126"/><rect x="20" y="20" width="200" height="120" fill="none" stroke="#BDA172" stroke-width="2"/>
<path d="M120 40 L150 80 L120 120 L90 80 Z" fill="#7D2034"/><circle cx="120" cy="80" r="8" fill="#F2EBDD"/></svg>`))
}()

func imageDemo(log func(string)) {
	crop, loading := ui.NewSignal(true), ui.NewSignal(false)
	fail, empty := ui.NewSignal(false), ui.NewSignal(false)
	failure := errors.New("connection reset")
	display.Heading("Image", display.HeadingOptions{Subtitle: displayText("位图与 SVG；包含或裁切；占位、加载、错误；替代说明"), Divider: true})
	displaySection("Parameters", func() {
		displayControls(func() {
			ui.Checkbox(crop, "Crop").OnChange(displayLog(log, "crop", crop))
			ui.Checkbox(empty, "No source").OnChange(displayLog(log, "empty", empty))
			ui.Checkbox(loading, "Loading").OnChange(displayLog(log, "loading", loading))
			ui.Checkbox(fail, "Error").OnChange(displayLog(log, "fail", fail))
		})
	})
	displaySection("Preview", func() {
		src := func() ui.ImageSource {
			if empty.Get() {
				return nil
			}
			return displayPicture
		}
		err := func() error {
			if fail.Get() {
				return failure
			}
			return nil
		}
		ui.DynamicOn(crop.Get, func(cut bool) {
			display.Image(src, display.ImageOptions{Width: 200, Height: 200, Crop: cut, Alt: "Gothic emblem", Loading: loading.Get, Err: err,
				OnRetry: func() {
					fail.Set(false)
					log("retry")
				}})
		})
	})
	displaySection("States", func() {
		ui.Row().Style(s.Gap(12), s.Wrap(true)).Children(func() {
			none := func() ui.ImageSource { return nil }
			display.Image(displayPicture, display.ImageOptions{Width: 120, Height: 120})
			display.Image(displayPicture, display.ImageOptions{Width: 120, Height: 120, Crop: true})
			display.Image(none, display.ImageOptions{Width: 120, Height: 120})
			display.Image(none, display.ImageOptions{Width: 120, Height: 120, Loading: func() bool { return true }})
			missing := errors.New("404")
			display.Image(none, display.ImageOptions{Width: 160, Height: 140, Err: func() error { return missing },
				OnRetry: func() { log("retry (static example)") }})
		})
	})
}

var displayBitmap = func() *ui.Bitmap {
	return ui.NewBitmap(ui.Render(func() {
		core.Use(func() core.Settings { return core.Settings{Mode: core.Dark} }, func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Hex("#7D2034")))
		})
	}, 64, 64, 1))
}()

func avatarDemo(log func(string)) {
	name, size, img := ui.NewSignal("Sakiko Togawa"), ui.NewSignal(48.0), ui.NewSignal(false)
	display.Heading("Avatar", display.HeadingOptions{Subtitle: displayText("图片、姓名首字母与默认图标回退"), Divider: true})
	displaySection("Parameters", func() {
		displayControls(func() {
			ui.TextInput(name).OnChange(func() { log("name " + name.Peek()) }).Style(s.Width(200))
			ui.Text(func() string { return fmt.Sprintf("Size %d", int(size.Get())) })
			ui.StepSlider(size, 24, 80, 4).Style(s.Width(160)).OnChange(displayLog(log, "size", size))
			ui.Checkbox(img, "Image").OnChange(displayLog(log, "img", img))
		})
	})
	displaySection("Preview", func() {
		bitmap := func() *ui.Bitmap {
			if img.Get() {
				return displayBitmap
			}
			return nil
		}
		ui.DynamicOn(size.Get, func(d float64) {
			display.Avatar(name, display.AvatarOptions{Size: float32(d), Image: bitmap})
		})
	})
	displaySection("Fallbacks", func() {
		ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
			display.Avatar("Photo", display.AvatarOptions{Image: func() *ui.Bitmap { return displayBitmap }, Size: 40})
			display.Avatar("Uika Misumi", display.AvatarOptions{Size: 40})
			display.Avatar("若叶睦", display.AvatarOptions{Size: 40})
			display.Avatar("", display.AvatarOptions{Size: 40})
		})
	})
}

//go:build mujica_old

package media_test

import (
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/media"
)

func ExampleImageCropper() {
	crop := media.ImageCrop{} // empty: starts fitted to the image
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if media.ImageCropper(c, examplePhoto, &crop, media.ImageCropperOptions{Aspect: 1}).Changed() {
			_ = crop.Rect // in pixels of the photo turned by crop.Rotation
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleImageAnnotator() {
	photo := ui.NewBitmap(examplePhoto)
	var notes []media.Annotation
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if media.ImageAnnotator(c, photo, &notes, media.ImageAnnotatorOptions{}).Changed() {
			data, _ := media.ExportAnnotations(notes)
			_ = data // save the JSON
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleLightbox() {
	images := []data.ViewerImage{{Source: ui.NewBitmap(examplePhoto), Alt: "The grand hall"}}
	open, index := false, 0
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if input.Button(c, "View photos", input.ButtonOptions{}).Clicked() {
			open = true
		}
		media.Lightbox(c, &open, &index, images)
	}
	ui.Render(view, 400, 300, 1)
}

func ExamplePlaylist() {
	items := []media.PlaylistItem{{ID: "a", Title: "Overture"}, {ID: "b", Title: "Masquerade"}}
	current := "a"
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if r := media.Playlist(c, &items, media.PlaylistOptions{Current: current}); r.Played != "" {
			current = r.Played
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleSubtitleEditor() {
	cues := []media.SubtitleCue{{Start: 0, End: 2 * time.Second, Text: "The curtain rises."}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		media.SubtitleEditor(c, &cues, media.SubtitleEditorOptions{})
		if len(media.CheckSubtitles(cues)) > 0 {
			_ = cues // block saving until the issues are fixed
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleMicLevelMeter() {
	level := float32(0.4) // the input's peak, 0 to 1 of full scale
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		media.MicLevelMeter(c, level, media.MicLevelMeterOptions{})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleDeviceSelector() {
	devices := media.MediaDevices{
		Microphones: []media.MediaDevice{{ID: "mic-1", Name: "Built-in Microphone"}},
		Speakers:    []media.MediaDevice{{ID: "out-1", Name: "Headphones"}},
	}
	sel := media.DeviceSelection{Microphone: "mic-1"}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		media.DeviceSelector(c, &sel, devices, media.DeviceSelectorOptions{})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleImageCompare() {
	before, after := ui.NewBitmap(examplePhoto), ui.NewBitmap(examplePhoto)
	split := 0.5
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		media.ImageCompare(c, before, after, &split, media.ImageCompareOptions{})
	}
	ui.Render(view, 400, 300, 1)
}

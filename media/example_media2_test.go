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
	crop := ui.NewSignal(media.ImageCrop{}) // empty: starts fitted to the image
	view := func() {
		media.ImageCropper(examplePhoto, crop, media.ImageCropperOptions{Aspect: 1}).OnChange(func() {
			_ = crop.Peek().Rect // in pixels of the photo turned by the crop's Rotation
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleImageAnnotator() {
	photo := ui.NewBitmap(examplePhoto)
	notes := ui.NewSignalFunc([]media.Annotation{}, nil)
	view := func() {
		media.ImageAnnotator(photo, notes, media.ImageAnnotatorOptions{}).OnChange(func() {
			data, _ := media.ExportAnnotations(notes.Peek())
			_ = data // save the JSON
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleLightbox() {
	images := []data.ViewerImage{{ID: "hall", Source: ui.NewBitmap(examplePhoto), Alt: "The grand hall"}}
	open, index := ui.NewSignal(false), ui.NewSignal(0)
	view := func() {
		input.Button("View photos", func() { open.Set(true) }, input.ButtonOptions{})
		media.Lightbox(open, index, images, media.LightboxOptions{})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExamplePlaylist() {
	items := ui.NewSignalFunc([]media.PlaylistItem{{ID: "a", Title: "Overture"}, {ID: "b", Title: "Masquerade"}}, nil)
	current := ui.NewSignal("a")
	view := func() {
		media.Playlist(items, media.PlaylistOptions{Current: current.Get, OnPlay: current.Set})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleSubtitleEditor() {
	cues := ui.NewSignalFunc([]media.SubtitleCue{{ID: "1", Start: 0, End: 2 * time.Second, Text: "The curtain rises."}}, nil)
	view := func() {
		media.SubtitleEditor(cues, media.SubtitleEditorOptions{}).OnChange(func() {
			if len(media.CheckSubtitles(cues.Peek())) > 0 {
				_ = cues // block saving until the issues are fixed
			}
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleMicLevelMeter() {
	level := ui.NewSignal(0.4) // the input's peak, 0 to 1 of full scale
	view := func() {
		media.MicLevelMeter(level, media.MicLevelMeterOptions{})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleDeviceSelector() {
	devices := media.MediaDevices{
		Microphones: []media.MediaDevice{{ID: "mic-1", Name: "Built-in Microphone"}},
		Speakers:    []media.MediaDevice{{ID: "out-1", Name: "Headphones"}},
	}
	sel := ui.NewSignal(media.DeviceSelection{Microphone: "mic-1"})
	view := func() {
		media.DeviceSelector(sel, func() media.MediaDevices { return devices })
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleImageCompare() {
	before, after := ui.NewBitmap(examplePhoto), ui.NewBitmap(examplePhoto)
	split := ui.NewSignal(0.5)
	view := func() {
		media.ImageCompare(before, after, split, media.ImageCompareOptions{})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

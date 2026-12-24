package main

import (
	"errors"
	"fmt"
	"image"
	"slices"
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/media"
	"github.com/ELY-Open-Source/MujicaUI/navigation"
)

func imageCropperDemo(log func(string)) {
	crop := ui.NewSignal(media.ImageCrop{})
	aspect, disabled := ui.NewSignal("0"), ui.NewSignal(false)
	aspects := []float64{0, 1, 16.0 / 9, 4.0 / 3}
	ratio := func(id string) float64 {
		i := slices.Index([]string{"0", "1", "2", "3"}, id)
		return aspects[i]
	}
	mediaSection("Parameters", func() {
		mediaRow(func() {
			navigation.SegmentedControl(aspect, []navigation.Segment{{ID: "0", Label: "Free"}, {ID: "1", Label: "1:1"}, {ID: "2", Label: "16:9"}, {ID: "3", Label: "4:3"}},
				navigation.SegmentedControlOptions{Label: "Aspect"}).OnChange(func() {
				v := crop.Peek()
				v.Rect = image.Rectangle{} // refit to the new ratio
				crop.Set(v)
				log(fmt.Sprintf("aspect = %v", ratio(aspect.Peek())))
			})
			mediaCheck(log, disabled, "Disabled")
		})
	})
	mediaSection("Live", func() {
		ui.DynamicOn(aspect.Get, func(id string) {
			media.ImageCropper(mediaPhotos[0], crop, media.ImageCropperOptions{Aspect: ratio(id)}).Disabled(disabled).OnChange(func() {
				log(fmt.Sprintf("crop %v rotated %d°", crop.Peek().Rect, crop.Peek().Rotation))
			})
		})
	})
}

func imageAnnotatorDemo(log func(string)) {
	notes := ui.NewSignalFunc([]media.Annotation{{Kind: media.AnnotateRect, From: image.Pt(150, 60), To: image.Pt(330, 230)}}, nil)
	disabled := ui.NewSignal(false)
	mediaSection("Parameters", func() {
		mediaRow(func() {
			mediaCheck(log, disabled, "Disabled")
			input.Button("Export JSON", func() {
				data, err := media.ExportAnnotations(notes.Peek())
				if err != nil {
					log("export failed: " + err.Error())
				} else {
					ui.Current().WriteClipboard(string(data))
					log(fmt.Sprintf("exported %d bytes to the clipboard", len(data)))
				}
			}, input.ButtonOptions{Variant: feedbackSecondary})
		})
	})
	mediaSection("Live", func() {
		media.ImageAnnotator(mediaBitmaps[1], notes, media.ImageAnnotatorOptions{}).Disabled(disabled).OnChange(func() {
			log(fmt.Sprintf("annotations: %d", len(notes.Peek())))
		})
	})
}

func imageThumbnailDemo(log func(string)) {
	selected := ui.NewSignal(0)
	loading, failed, disabled := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	mediaSection("Parameters", func() {
		ui.Row().Style(s.Gap(16)).Children(func() {
			mediaCheck(log, loading, "Loading")
			mediaCheck(log, failed, "Failed")
			mediaCheck(log, disabled, "Disabled")
		})
	})
	unread := errors.New("the file could not be read")
	mediaSection("Live", func() {
		ui.Row().Style(s.Gap(12), s.Wrap(true)).Children(func() {
			for i, b := range mediaBitmaps {
				media.ImageThumbnail(b, media.ImageThumbnailOptions{Alt: fmt.Sprintf("Scene %d", i+1), Aspect: 4.0 / 3, Width: 120,
					Selected: func() bool { return selected.Get() == i },
					Loading:  func() bool { return loading.Get() && i == 1 },
					Err: func() error {
						if failed.Get() && i == 2 {
							return unread
						}
						return nil
					},
					OnClick: func() {
						selected.Set(i)
						log(fmt.Sprintf("selected scene %d", i+1))
					},
				}).Disabled(disabled)
			}
		})
	})
}

func lightboxDemo(log func(string)) {
	open, index := ui.NewSignal(false), ui.NewSignal(0)
	images := []data.ViewerImage{
		{ID: "hall", Source: mediaBitmaps[0], Alt: "The grand hall at dusk"},
		{ID: "gallery", Source: mediaBitmaps[1], Alt: "The ivory gallery"},
		{ID: "chapel", Source: mediaBitmaps[2], Alt: "The blue chapel"},
	}
	mediaSection("Live", func() {
		ui.Row().Style(s.Gap(12)).Children(func() {
			for i, im := range images {
				media.ImageThumbnail(im.Source, media.ImageThumbnailOptions{Alt: im.Alt, Aspect: 4.0 / 3, OnClick: func() {
					index.Set(i)
					open.Set(true)
					log(fmt.Sprintf("open at %d", i+1))
				}})
			}
		})
		media.Lightbox(open, index, images, media.LightboxOptions{
			OnChange: func(i int) { log(fmt.Sprintf("image %d", i+1)) },
			OnClose:  func() { log("closed") },
		})
	})
}

func videoStripDemo(log func(string)) {
	current, disabled := ui.NewSignal(0), ui.NewSignal(false)
	frames := make([]media.StripFrame, 240)
	for i := range frames {
		frames[i] = media.StripFrame{ID: strconv.Itoa(i), Image: mediaBitmaps[i%3], At: time.Duration(i) * 5 * time.Second}
	}
	mediaSection("Parameters", func() { mediaCheck(log, disabled, "Disabled") })
	mediaSection("Live", func() {
		media.VideoThumbnailStrip(current, frames, media.VideoThumbnailStripOptions{}).Disabled(disabled).OnChange(func() {
			log("jump to " + mediaClockLabel(frames[current.Peek()].At))
		})
	})
}

func compareDemo(log func(string)) {
	split, disabled := ui.NewSignal(0.5), ui.NewSignal(false)
	mediaSection("Parameters", func() { mediaCheck(log, disabled, "Disabled") })
	mediaSection("Live", func() {
		ui.Column().Style(s.MaxWidth(560)).Children(func() {
			media.ImageCompare(mediaBitmaps[0], mediaBitmaps[1], split, media.ImageCompareOptions{}).Disabled(disabled).OnChange(func() {
				log(fmt.Sprintf("split %.0f%%", split.Peek()*100))
			})
		})
	})
}

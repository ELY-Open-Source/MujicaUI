package media_test

import (
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/media"
)

func ExampleImageThumbnail() {
	photo := ui.NewBitmap(examplePhoto)
	selected := ui.NewSignal(false)
	view := func() {
		media.ImageThumbnail(photo, media.ImageThumbnailOptions{Alt: "Grand hall", Aspect: 4.0 / 3, Selected: selected.Get,
			OnClick: func() { selected.Set(!selected.Peek()) }})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleVideoPlayer() {
	st := ui.NewSignalFunc(media.VideoState{Duration: 4 * time.Minute, Rate: 1}, nil)
	set := func(change func(*media.VideoState)) { v := st.Peek(); change(&v); st.Set(v) }
	view := func() {
		media.VideoPlayer(st.Get, media.VideoPlayerOptions{
			OnPlay:  func() { set(func(v *media.VideoState) { v.Playing = true }) },  // start your decoder
			OnPause: func() { set(func(v *media.VideoState) { v.Playing = false }) }, // pause it
			OnSeek:  func(d time.Duration) { set(func(v *media.VideoState) { v.Position = d }) },
			OnRate:  func(r float64) { set(func(v *media.VideoState) { v.Rate = r }) },
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleVideoScrubber() {
	pos := ui.NewSignal(30 * time.Second)
	view := func() {
		media.VideoScrubber(pos, media.VideoScrubberOptions{
			Duration: func() time.Duration { return 2 * time.Minute },
			Buffered: func() []media.MediaRange { return []media.MediaRange{{Start: 0, End: time.Minute}} },
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleVideoThumbnailStrip() {
	frames := []media.StripFrame{{ID: "a", At: 0}, {ID: "b", At: 10 * time.Second}, {ID: "c", At: 20 * time.Second}}
	current := ui.NewSignal(0)
	view := func() {
		media.VideoThumbnailStrip(current, frames, media.VideoThumbnailStripOptions{}).OnChange(func() {
			_ = frames[current.Peek()].At // seek the player there
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleAudioPlayer() {
	st := ui.NewSignal(media.AudioState{Title: "Overture", Duration: 3 * time.Minute})
	set := func(change func(*media.AudioState)) { v := st.Peek(); change(&v); st.Set(v) }
	view := func() {
		media.AudioPlayer(st.Get, media.AudioPlayerOptions{
			OnPlay:  func() { set(func(v *media.AudioState) { v.Playing = true }) },
			OnPause: func() { set(func(v *media.AudioState) { v.Playing = false }) },
			OnSeek:  func(d time.Duration) { set(func(v *media.AudioState) { v.Position = d }) },
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleAudioWaveform() {
	samples := make([]float32, 48000) // from your decoder, -1 to 1
	pos, sel := ui.NewSignal(time.Duration(0)), ui.NewSignal(media.MediaRange{})
	view := func() {
		media.AudioWaveform(samples, media.AudioWaveformOptions{
			Duration: func() time.Duration { return time.Second }, Position: pos.Get, Selection: sel,
			OnSeek: pos.Set,
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleAudioSpectrum() {
	bands := ui.NewSignalFunc([]float32{0.2, 0.6, 0.9, 0.4, 0.1}, nil) // set by your analyser
	view := func() {
		media.AudioSpectrum(bands, media.AudioSpectrumOptions{})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleVolumeControl() {
	volume, muted := ui.NewSignal(0.8), ui.NewSignal(false)
	view := func() {
		media.VolumeControl(volume, muted)
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExamplePlaybackSpeedControl() {
	rate := ui.NewSignal(1.0)
	view := func() {
		media.PlaybackSpeedControl(rate, media.PlaybackSpeedControlOptions{})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleMediaControls() {
	st := ui.NewSignal(media.MediaControlsState{})
	set := func(change func(*media.MediaControlsState)) { v := st.Peek(); change(&v); st.Set(v) }
	view := func() {
		media.MediaControls(st.Get, media.MediaControlsOptions{
			OnPrevious: func() {}, OnNext: func() {},
			OnPlay:    func() { set(func(v *media.MediaControlsState) { v.Playing = true }) },
			OnPause:   func() { set(func(v *media.MediaControlsState) { v.Playing = false }) },
			OnLoop:    func(m media.LoopMode) { set(func(v *media.MediaControlsState) { v.Loop = m }) },
			OnShuffle: func(on bool) { set(func(v *media.MediaControlsState) { v.Shuffle = on }) },
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleScreenRecorderControls() {
	st := ui.NewSignal(media.RecorderState{})
	status := func(s media.RecorderStatus) { v := st.Peek(); v.Status = s; st.Set(v) }
	view := func() {
		media.ScreenRecorderControls(st.Get, media.ScreenRecorderControlsOptions{
			OnStart:  func() { status(media.RecorderRecording) },
			OnPause:  func() { status(media.RecorderPaused) },
			OnResume: func() { status(media.RecorderRecording) },
			OnStop:   func() { st.Set(media.RecorderState{}) },
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleCameraPreview() {
	frame := ui.NewSignal(media.CameraFrame{Image: examplePhoto, Seq: 1}) // a new Seq for each captured frame
	mirror := ui.NewSignal(true)
	view := func() {
		media.CameraPreview(frame.Get, mirror, media.CameraPreviewOptions{})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

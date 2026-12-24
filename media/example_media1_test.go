//go:build mujica_old

package media_test

import (
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/media"
)

func ExampleImageThumbnail() {
	photo := ui.NewBitmap(examplePhoto)
	selected := false
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if media.ImageThumbnail(c, photo, media.ImageThumbnailOptions{Alt: "Grand hall", Aspect: 4.0 / 3, Selected: selected}).Changed() {
			selected = !selected
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleVideoPlayer() {
	st := media.VideoState{Duration: 4 * time.Minute, Rate: 1}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		media.VideoPlayer(c, st, media.VideoPlayerOptions{
			OnPlay:  func() { st.Playing = true },  // start your decoder
			OnPause: func() { st.Playing = false }, // pause it
			OnSeek:  func(d time.Duration) { st.Position = d },
			OnRate:  func(r float64) { st.Rate = r },
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleVideoScrubber() {
	pos := 30 * time.Second
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		media.VideoScrubber(c, &pos, media.VideoScrubberOptions{
			Duration: 2 * time.Minute,
			Buffered: []media.MediaRange{{Start: 0, End: time.Minute}},
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleVideoThumbnailStrip() {
	frames := []media.StripFrame{{At: 0}, {At: 10 * time.Second}, {At: 20 * time.Second}}
	current := 0
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if media.VideoThumbnailStrip(c, &current, frames, media.VideoThumbnailStripOptions{}).Changed() {
			_ = frames[current].At // seek the player there
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleAudioPlayer() {
	st := media.AudioState{Title: "Overture", Duration: 3 * time.Minute}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		media.AudioPlayer(c, st, media.AudioPlayerOptions{
			OnPlay:  func() { st.Playing = true },
			OnPause: func() { st.Playing = false },
			OnSeek:  func(d time.Duration) { st.Position = d },
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleAudioWaveform() {
	samples := make([]float32, 48000) // from your decoder, -1 to 1
	pos, sel := time.Duration(0), media.MediaRange{}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		media.AudioWaveform(c, samples, media.AudioWaveformOptions{
			Duration: time.Second, Position: pos, Selection: &sel,
			OnSeek: func(d time.Duration) { pos = d },
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleAudioSpectrum() {
	bands := []float32{0.2, 0.6, 0.9, 0.4, 0.1} // set by your analyser, then c.Invalidate()
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		media.AudioSpectrum(c, bands, media.AudioSpectrumOptions{})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleVolumeControl() {
	volume, muted := 0.8, false
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		media.VolumeControl(c, &volume, &muted, media.VolumeControlOptions{})
	}
	ui.Render(view, 400, 300, 1)
}

func ExamplePlaybackSpeedControl() {
	rate := 1.0
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		media.PlaybackSpeedControl(c, &rate, media.PlaybackSpeedControlOptions{})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleMediaControls() {
	st := media.MediaControlsState{}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		media.MediaControls(c, st, media.MediaControlsOptions{
			OnPrevious: func() {}, OnNext: func() {},
			OnPlay: func() { st.Playing = true }, OnPause: func() { st.Playing = false },
			OnLoop: func(m media.LoopMode) { st.Loop = m }, OnShuffle: func(on bool) { st.Shuffle = on },
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleScreenRecorderControls() {
	st := media.RecorderState{}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		media.ScreenRecorderControls(c, st, media.ScreenRecorderControlsOptions{
			OnStart:  func() { st.Status = media.RecorderRecording },
			OnPause:  func() { st.Status = media.RecorderPaused },
			OnResume: func() { st.Status = media.RecorderRecording },
			OnStop:   func() { st = media.RecorderState{} },
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleCameraPreview() {
	frame := media.CameraFrame{Image: examplePhoto, Seq: 1} // a new Seq for each captured frame
	mirror := true
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		media.CameraPreview(c, frame, &mirror, media.CameraPreviewOptions{})
	}
	ui.Render(view, 400, 300, 1)
}

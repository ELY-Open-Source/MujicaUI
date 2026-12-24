package main

import (
	"fmt"
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/media"
	"github.com/ELY-Open-Source/MujicaUI/navigation"
)

// mediaClockState simulates the caller's playback: position advances while playing.
type mediaClockState struct {
	pos     *ui.Signal[time.Duration]
	playing *ui.Signal[bool]
	rate    *ui.Signal[float64]
	dur     time.Duration
	loop    *ui.FrameLoop
}

// newMediaClock makes a paused clock; its frames are asked only while playing.
func newMediaClock(dur time.Duration) *mediaClockState {
	m := &mediaClockState{pos: ui.NewSignal(time.Duration(0)), playing: ui.NewSignal(false), rate: ui.NewSignal(1.0), dur: dur}
	m.loop = ui.OnFrame(func(f ui.Frame) bool {
		if !m.playing.Peek() {
			return false
		}
		pos := m.pos.Peek() + time.Duration(float64(f.Delta)*m.rate.Peek())
		if pos >= m.dur {
			m.pos.Set(m.dur)
			m.playing.Set(false)
			return false
		}
		m.pos.Set(pos)
		return true
	})
	return m
}

func (m *mediaClockState) play() {
	m.playing.Set(true)
	m.loop.Start()
}

func videoPlayerDemo(log func(string)) {
	clock := newMediaClock(3 * time.Minute)
	subs, full, pip := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(false)
	noFrame, disabled := ui.NewSignal(false), ui.NewSignal(false)
	mediaSection("Parameters", func() {
		ui.Row().Style(s.Gap(16)).Children(func() {
			mediaCheck(log, noFrame, "No frame")
			mediaCheck(log, disabled, "Disabled")
		})
	})
	cues := []string{"The curtain rises.", "Welcome to the masquerade.", "Ave Mujica."}
	state := func() media.VideoState {
		pos := clock.pos.Get()
		var frame ui.ImageSource = mediaBitmaps[int(pos/(20*time.Second))%3]
		if noFrame.Get() {
			frame = nil
		}
		return media.VideoState{Frame: frame, Position: pos, Duration: clock.dur, Playing: clock.playing.Get(),
			Rate: clock.rate.Get(), Buffered: []media.MediaRange{{Start: 0, End: pos + 40*time.Second}},
			Subtitle: cues[int(pos/(10*time.Second))%3], SubtitlesOn: subs.Get(), Fullscreen: full.Get(), PiP: pip.Get()}
	}
	mediaSection("Live", func() {
		ui.Column().Style(s.MaxWidth(640)).Children(func() {
			media.VideoPlayer(state, media.VideoPlayerOptions{
				OnPlay:       func() { clock.play(); log("play") },
				OnPause:      func() { clock.playing.Set(false); log("pause") },
				OnSeek:       func(d time.Duration) { clock.pos.Set(d); log("seek " + mediaClockLabel(d)) },
				OnRate:       func(r float64) { clock.rate.Set(r); log(fmt.Sprintf("rate %v×", r)) },
				OnSubtitles:  func(on bool) { subs.Set(on); log(fmt.Sprintf("subtitles %v", on)) },
				OnFullscreen: func(on bool) { full.Set(on); log(fmt.Sprintf("full screen requested %v", on)) },
				OnPiP:        func(on bool) { pip.Set(on); log(fmt.Sprintf("picture in picture requested %v", on)) },
			}).Disabled(disabled)
		})
	})
}

func videoScrubberDemo(log func(string)) {
	pos := ui.NewSignal(40 * time.Second)
	preview, disabled := ui.NewSignal(true), ui.NewSignal(false)
	mediaSection("Parameters", func() {
		ui.Row().Style(s.Gap(16)).Children(func() {
			mediaCheck(log, preview, "Preview slot")
			mediaCheck(log, disabled, "Disabled")
		})
	})
	mediaSection("Live", func() {
		ui.Column().Style(s.MaxWidth(560), s.Padding(110, 0, 0, 0)).Children(func() {
			ui.DynamicOn(preview.Get, func(with bool) {
				opts := media.VideoScrubberOptions{Duration: func() time.Duration { return 3 * time.Minute },
					Buffered: func() []media.MediaRange {
						return []media.MediaRange{{Start: 0, End: 90 * time.Second}, {Start: 120 * time.Second, End: 140 * time.Second}}
					}}
				if with {
					opts.Preview = func(at time.Duration) {
						ui.Image(mediaBitmaps[int(at/(time.Minute))%3]).Fit(ui.Cover).Style(s.Size(s.Fill, s.Fill))
					}
				}
				media.VideoScrubber(pos, opts).Disabled(disabled).OnChange(func() { log("seek " + mediaClockLabel(pos.Peek())) })
			})
		})
	})
}

func audioPlayerDemo(log func(string)) {
	clock := newMediaClock(4*time.Minute + 5*time.Second)
	disabled := ui.NewSignal(false)
	state := func() media.AudioState {
		return media.AudioState{Title: "Ave Mujica — Overture", Position: clock.pos.Get(), Duration: clock.dur, Playing: clock.playing.Get()}
	}
	mediaSection("Parameters", func() { mediaCheck(log, disabled, "Disabled") })
	mediaSection("Live", func() {
		ui.Column().Style(s.MaxWidth(560)).Children(func() {
			media.AudioPlayer(state, media.AudioPlayerOptions{
				OnPlay:  func() { clock.play(); log("play") },
				OnPause: func() { clock.playing.Set(false); log("pause") },
				OnSeek:  func(d time.Duration) { clock.pos.Set(d); log("seek " + mediaClockLabel(d)) },
			}).Disabled(disabled)
		})
	})
}

// mediaSamples is a synthetic voice-like recording, made once.
var mediaSamples = func() []float32 {
	s := make([]float32, 120000)
	for i := range s {
		env := 0.25 + 0.7*math.Abs(math.Sin(float64(i)/9000))*math.Abs(math.Sin(float64(i)/2100))
		s[i] = float32(env * math.Sin(float64(i)/7))
	}
	return s
}()

func audioWaveformDemo(log func(string)) {
	pos := ui.NewSignal(20 * time.Second)
	sel := ui.NewSignal(media.MediaRange{})
	status, selecting := ui.NewSignal("0"), ui.NewSignal(true)
	mediaSection("Parameters", func() {
		mediaRow(func() {
			navigation.SegmentedControl(status, []navigation.Segment{{ID: "0", Label: "Ready"}, {ID: "1", Label: "Loading"}, {ID: "2", Label: "Failed"}, {ID: "3", Label: "Empty"}},
				navigation.SegmentedControlOptions{Label: "Status"}).OnChange(func() { log("status " + status.Peek()) })
			mediaCheck(log, selecting, "Selectable")
		})
	})
	samples := func() []float32 {
		if status.Get() == "0" {
			return mediaSamples
		}
		return nil
	}
	mediaSection("Live", func() {
		ui.DynamicOn(selecting.Get, func(selectable bool) {
			opts := media.AudioWaveformOptions{Duration: func() time.Duration { return time.Minute }, Position: pos.Get,
				OnSeek: func(d time.Duration) { pos.Set(d); log("seek " + mediaClockLabel(d)) },
				Status: func() data.DataStatus {
					switch status.Get() {
					case "1":
						return data.DataLoading
					case "2":
						return data.DataFailed
					}
					return data.DataReady
				},
				Error: func() string { return "The recording could not be decoded." }}
			if selectable {
				opts.Selection = sel
			}
			media.AudioWaveform(samples, opts).OnChange(func() {
				log(fmt.Sprintf("selection %s – %s", mediaClockLabel(sel.Peek().Start), mediaClockLabel(sel.Peek().End)))
			})
		})
	})
}

func audioSpectrumDemo(log func(string)) {
	live := ui.NewSignal(true)
	mediaSection("Parameters", func() { mediaCheck(log, live, "Live input") })
	freqs := []string{"32 Hz", "63 Hz", "125 Hz", "250 Hz", "500 Hz", "1 kHz", "2 kHz", "4 kHz", "8 kHz", "16 kHz"}
	at := func(now time.Time) []float32 {
		bands := make([]float32, len(freqs))
		t := float64(now.UnixMilli()) / 1000
		for i := range bands {
			bands[i] = float32(0.2 + 0.6*math.Abs(math.Sin(float64(i)*0.9+t*(1+float64(i)*0.2))))
		}
		return bands
	}
	bands := ui.NewSignalFunc(at(ui.Current().Now()), nil)
	// The demo is its own analyser; the component only draws.
	loop := ui.OnFrame(func(f ui.Frame) bool {
		if !live.Peek() {
			return false
		}
		bands.Set(at(f.Now))
		return true
	})
	ui.Watch(live.Get, func(on, _ bool) {
		if on {
			loop.Start()
		}
	})
	mediaSection("Live", func() {
		media.AudioSpectrum(bands, media.AudioSpectrumOptions{BandLabel: func(i int) string { return freqs[i] }})
	})
}

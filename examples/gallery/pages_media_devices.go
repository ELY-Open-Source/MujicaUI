package main

import (
	"fmt"
	"math"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/media"
)

func volumeDemo(log func(string)) {
	volume, muted, disabled := ui.NewSignal(0.7), ui.NewSignal(false), ui.NewSignal(false)
	mediaSection("Parameters", func() { mediaCheck(log, disabled, "Disabled") })
	mediaSection("Live", func() {
		media.VolumeControl(volume, muted).Disabled(disabled).OnChange(func() {
			log(fmt.Sprintf("volume %.0f%%, muted %v", volume.Peek()*100, muted.Peek()))
		})
	})
}

func speedDemo(log func(string)) {
	rate, disabled := ui.NewSignal(1.0), ui.NewSignal(false)
	mediaSection("Parameters", func() { mediaCheck(log, disabled, "Disabled") })
	mediaSection("Live", func() {
		media.PlaybackSpeedControl(rate, media.PlaybackSpeedControlOptions{}).Disabled(disabled).OnChange(func() {
			log(fmt.Sprintf("rate %v×", rate.Peek()))
		})
	})
}

func mediaControlsDemo(log func(string)) {
	st := ui.NewSignal(media.MediaControlsState{})
	set := func(change func(*media.MediaControlsState)) { v := st.Peek(); change(&v); st.Set(v) }
	track, disabled := ui.NewSignal(0), ui.NewSignal(false)
	tracks := []string{"Ave Mujica", "Imprisoned XII", "KiLLKiSS", "Symbol I: △"}
	state := func() media.MediaControlsState {
		v := st.Get()
		v.NoPrevious, v.NoNext = track.Get() == 0, track.Get() == len(tracks)-1
		return v
	}
	mediaSection("Parameters", func() { mediaCheck(log, disabled, "Disabled") })
	mediaSection("Live", func() {
		ui.Text(func() string {
			return fmt.Sprintf("Now: %s (%d of %d)", tracks[track.Get()], track.Get()+1, len(tracks))
		})
		media.MediaControls(state, media.MediaControlsOptions{
			OnPrevious: func() { track.Set(track.Peek() - 1); log("previous") },
			OnNext:     func() { track.Set(track.Peek() + 1); log("next") },
			OnPlay:     func() { set(func(v *media.MediaControlsState) { v.Playing = true }); log("play") },
			OnPause:    func() { set(func(v *media.MediaControlsState) { v.Playing = false }); log("pause") },
			OnLoop: func(m media.LoopMode) {
				set(func(v *media.MediaControlsState) { v.Loop = m })
				log(fmt.Sprintf("loop mode %d", m))
			},
			OnShuffle: func(on bool) {
				set(func(v *media.MediaControlsState) { v.Shuffle = on })
				log(fmt.Sprintf("shuffle %v", on))
			},
		}).Disabled(disabled)
	})
}

func playlistDemo(log func(string)) {
	titles := []string{"Ave Mujica", "Imprisoned XII", "KiLLKiSS", "Symbol I: △", "Choir 'S' Choir", "Georgette Me, Georgette You"}
	first := make([]media.PlaylistItem, len(titles))
	for i, t := range titles {
		first[i] = media.PlaylistItem{ID: fmt.Sprint("t", i), Title: t, Subtitle: fmt.Sprintf("Act %d", i+1), Duration: time.Duration(200+i*17) * time.Second}
	}
	items := ui.NewSignalFunc(first, nil)
	current, disabled := ui.NewSignal("t1"), ui.NewSignal(false)
	added := len(first)
	mediaSection("Parameters", func() {
		mediaRow(func() {
			mediaCheck(log, disabled, "Disabled")
			input.Button("Add track", func() {
				id := fmt.Sprint("t", added)
				added++
				items.Set(append(slices.Clone(items.Peek()), media.PlaylistItem{ID: id, Title: "Encore " + id, Duration: 3 * time.Minute}))
				log("added " + id)
			}, input.ButtonOptions{Variant: feedbackSecondary})
		})
	})
	mediaSection("Live", func() {
		ui.Column().Style(s.MaxWidth(520)).Children(func() {
			media.Playlist(items, media.PlaylistOptions{Current: current.Get,
				OnPlay:   func(id string) { current.Set(id); log("play " + id) },
				OnRemove: func(id string) { log("removed " + id) },
				OnMove:   func() { log("reordered") },
			}).Disabled(disabled)
		})
	})
}

func subtitleDemo(log func(string)) {
	cues := ui.NewSignalFunc([]media.SubtitleCue{
		{ID: "1", Start: 0, End: 2500 * time.Millisecond, Text: "The curtain rises."},
		{ID: "2", Start: 2 * time.Second, End: 5 * time.Second, Text: "Welcome to the masquerade."},
		{ID: "3", Start: 6 * time.Second, End: 9 * time.Second, Text: "Ave Mujica."},
	}, nil)
	disabled := ui.NewSignal(false)
	mediaSection("Parameters", func() { mediaCheck(log, disabled, "Disabled") })
	mediaSection("Live", func() {
		ui.Column().Style(s.MaxWidth(720)).Children(func() {
			media.SubtitleEditor(cues, media.SubtitleEditorOptions{Height: 260}).Disabled(disabled).OnChange(func() {
				log(fmt.Sprintf("%d cues, %d issues", len(cues.Peek()), len(media.CheckSubtitles(cues.Peek()))))
			})
		})
	})
}

func recorderDemo(log func(string)) {
	st := ui.NewSignal(media.RecorderState{})
	disabled := ui.NewSignal(false)
	c := ui.Current()
	var since time.Time
	var accumulated time.Duration
	stop := func() {}
	ui.OnCleanup(func() { stop() })
	elapsed := func() time.Duration {
		if st.Peek().Status != media.RecorderRecording {
			return st.Peek().Elapsed
		}
		return accumulated + c.Now().Sub(since)
	}
	var tick func()
	tick = func() {
		e := elapsed()
		st.Set(media.RecorderState{Status: media.RecorderRecording, Elapsed: e})
		// The clock changes each second; ask for that frame only.
		stop = c.After(time.Second-e%time.Second, tick)
	}
	mediaSection("Parameters", func() { mediaCheck(log, disabled, "Disabled") })
	mediaSection("Live", func() {
		media.ScreenRecorderControls(st.Get, media.ScreenRecorderControlsOptions{
			OnStart: func() {
				stop()
				since, accumulated = c.Now(), 0
				st.Set(media.RecorderState{Status: media.RecorderRecording})
				tick()
				log("start")
			},
			OnPause: func() {
				accumulated = elapsed()
				stop()
				st.Set(media.RecorderState{Status: media.RecorderPaused, Elapsed: accumulated})
				log("pause")
			},
			OnResume: func() {
				since = c.Now()
				st.Set(media.RecorderState{Status: media.RecorderRecording, Elapsed: accumulated})
				tick()
				log("resume")
			},
			OnStop: func() {
				log("stop at " + mediaClockLabel(elapsed()))
				stop()
				st.Set(media.RecorderState{})
			},
		}).Disabled(disabled)
	})
}

func cameraDemo(log func(string)) {
	mirror, signal, disabled := ui.NewSignal(true), ui.NewSignal(true), ui.NewSignal(false)
	frame := func() media.CameraFrame {
		if signal.Get() {
			return media.CameraFrame{Image: mediaPhotos[2], Seq: 1}
		}
		return media.CameraFrame{}
	}
	mediaSection("Parameters", func() {
		ui.Row().Style(s.Gap(16)).Children(func() {
			mediaCheck(log, signal, "Signal")
			mediaCheck(log, disabled, "Disabled")
		})
	})
	mediaSection("Live", func() {
		ui.Column().Style(s.MaxWidth(480)).Children(func() {
			media.CameraPreview(frame, mirror, media.CameraPreviewOptions{}).Disabled(disabled).OnChange(func() {
				log(fmt.Sprintf("mirror %v", mirror.Peek()))
			})
		})
	})
}

func micDemo(log func(string)) {
	live := ui.NewSignal(true)
	mediaSection("Parameters", func() { mediaCheck(log, live, "Live input") })
	at := func(now time.Time) float64 {
		t := float64(now.UnixMilli()) / 1000
		return math.Min(1, 0.15+0.8*math.Abs(math.Sin(t*1.3)*math.Sin(t*0.37)))
	}
	level := ui.NewSignal(at(ui.Current().Now()))
	loop := ui.OnFrame(func(f ui.Frame) bool {
		if !live.Peek() {
			return false
		}
		level.Set(at(f.Now))
		return true
	})
	ui.Watch(live.Get, func(on, _ bool) {
		if on {
			loop.Start()
			return
		}
		level.Set(0.3)
	})
	mediaSection("Live", func() {
		ui.Column().Style(s.MaxWidth(420)).Children(func() { media.MicLevelMeter(level, media.MicLevelMeterOptions{}) })
	})
}

func deviceDemo(log func(string)) {
	sel := ui.NewSignal(media.DeviceSelection{Microphone: "m1", Speaker: "s2"})
	noCamera, disabled := ui.NewSignal(false), ui.NewSignal(false)
	devices := func() media.MediaDevices {
		d := media.MediaDevices{
			Microphones: []media.MediaDevice{{ID: "m1", Name: "Built-in Microphone"}, {ID: "m2", Name: "Studio Condenser"}},
			Cameras:     []media.MediaDevice{{ID: "c1", Name: "FaceTime HD Camera"}},
			Speakers:    []media.MediaDevice{{ID: "s1", Name: "Built-in Speakers"}, {ID: "s2", Name: "Headphones"}},
		}
		if noCamera.Get() {
			d.Cameras = []media.MediaDevice{}
		}
		return d
	}
	mediaSection("Parameters", func() {
		ui.Row().Style(s.Gap(16)).Children(func() {
			input.Checkbox(noCamera, "No cameras", input.CheckboxOptions{}).OnChange(func() {
				log(fmt.Sprintf("No cameras = %v", noCamera.Peek()))
				v := sel.Peek()
				v.Camera = ""
				sel.Set(v)
			})
			mediaCheck(log, disabled, "Disabled")
		})
	})
	mediaSection("Live", func() {
		ui.Column().Style(s.MaxWidth(480)).Children(func() {
			media.DeviceSelector(sel, devices).Disabled(disabled).OnChange(func() {
				v := sel.Peek()
				log(fmt.Sprintf("microphone %q, camera %q, speaker %q", v.Microphone, v.Camera, v.Speaker))
			})
		})
	})
}

package media

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

type controlsCalls struct {
	prev, play, pause, next int
	loops                   []LoopMode
	shuffles                []bool
}

func (m *controlsCalls) opts() MediaControlsOptions {
	return MediaControlsOptions{OnPrevious: func() { m.prev++ }, OnPlay: func() { m.play++ }, OnPause: func() { m.pause++ },
		OnNext: func() { m.next++ }, OnLoop: func(l LoopMode) { m.loops = append(m.loops, l) },
		OnShuffle: func(on bool) { m.shuffles = append(m.shuffles, on) }}
}

func controlsTester(t *testing.T, st *ui.Signal[MediaControlsState], o MediaControlsOptions) *ui.Tester {
	return snaptest.Open(t, 400, 120, core.Settings{}, ui.TesterOptions{}, func() {
		ui.Column().Style(s.Padding(20), s.Align(s.Start)).Children(func() { MediaControls(st.Get, o) })
	})
}

func TestMediaControlsClicks(t *testing.T) {
	st := ui.NewSignal(MediaControlsState{Loop: LoopAll})
	var m controlsCalls
	tt := controlsTester(t, st, m.opts())
	for _, name := range []string{"Previous", "Play", "Next", "Repeat all", "Shuffle"} {
		if err := tt.Click(name); err != nil {
			t.Fatal(err)
		}
	}
	if m.prev != 1 || m.play != 1 || m.next != 1 || len(m.loops) != 1 || m.loops[0] != LoopOne || len(m.shuffles) != 1 || !m.shuffles[0] {
		t.Fatalf("calls %+v", m)
	}
}

func TestMediaControlsArrowsMoveFocus(t *testing.T) {
	st := ui.NewSignal(MediaControlsState{})
	var m controlsCalls
	tt := controlsTester(t, st, m.opts())
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Shuffle") {
		t.Fatal("Tab did not enter at Shuffle")
	}
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("Play") {
		t.Fatal("arrows did not reach Play")
	}
	tt.Key(0, ui.KeyEnter)
	if m.play != 1 {
		t.Fatalf("Enter: play %d", m.play)
	}
}

func TestMediaControlsEndsAndDisabled(t *testing.T) {
	st := ui.NewSignal(MediaControlsState{NoPrevious: true, NoNext: true})
	var m controlsCalls
	tt := controlsTester(t, st, m.opts())
	_ = tt.Click("Previous")
	_ = tt.Click("Next")
	idle := ui.NewSignal(MediaControlsState{})
	off := snaptest.Open(t, 400, 120, core.Settings{}, ui.TesterOptions{}, func() { MediaControls(idle.Get, m.opts()).Disabled(true) })
	_ = off.Click("Play")
	_ = off.Click("Shuffle")
	if m.prev != 0 || m.next != 0 || m.play != 0 || len(m.shuffles) != 0 {
		t.Fatalf("blocked buttons reported %+v", m)
	}
}

func TestMediaControlsBadOptions(t *testing.T) {
	mediaPanics(t, "no callbacks", func() {
		MediaControls(func() MediaControlsState { return MediaControlsState{} }, MediaControlsOptions{})
	})
	var m controlsCalls
	mediaPanics(t, "bad loop", func() { MediaControls(func() MediaControlsState { return MediaControlsState{Loop: 7} }, m.opts()) })
}

func TestMediaControlsSnapshot(t *testing.T) {
	var m controlsCalls
	busy := ui.NewSignal(MediaControlsState{Playing: true, Loop: LoopOne, Shuffle: true})
	first := ui.NewSignal(MediaControlsState{NoPrevious: true})
	snapshot(t, "media_controls", 300, 120, func() {
		ui.Column().Style(s.Padding(20), s.Gap(12), s.Align(s.Start)).Children(func() {
			MediaControls(busy.Get, m.opts())
			MediaControls(first.Get, m.opts())
		})
	})
}

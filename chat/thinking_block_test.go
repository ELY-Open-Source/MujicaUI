package chat

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestThinkingBlockFoldsAndTimes(t *testing.T) {
	opened, thinking := ui.NewSignal(false), ui.NewSignal(false)
	started := ui.NewSignal(time.Time{})
	tt := open(t, 400, 200, func() {
		ThinkingBlock(opened, ThinkingBlockOptions{Thinking: thinking.Get, Started: started.Get, Elapsed: func() time.Duration { return 12 * time.Second }}, func() {
			ui.Text("Weigh the guest list")
		})
	})
	started.Set(tt.Now().Add(-5 * time.Second))
	thinking.Set(true)
	tt.Frame()
	if !tt.HasText("Thinking… 5 s") || tt.HasText("Weigh the guest list") {
		t.Fatalf("collapsed thinking: %q", tt.Texts())
	}
	_ = tt.Click("Thinking… 5 s")
	if !opened.Peek() || !tt.HasText("Weigh the guest list") {
		t.Fatal("click did not open the reasoning")
	}
	thinking.Set(false)
	tt.Frame()
	if !tt.HasText("Thought for 12 s") {
		t.Fatalf("finished header %q", tt.Texts())
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	if opened.Peek() {
		t.Fatal("Space did not fold it")
	}
}

func TestThinkingBlockDefaultOpen(t *testing.T) {
	tt := open(t, 400, 200, func() {
		ThinkingBlock(ui.NewSignal(true), ThinkingBlockOptions{Elapsed: func() time.Duration { return time.Second }}, func() { ui.Text("Notes") })
	})
	if !tt.HasText("Notes") {
		t.Fatal("default open block hides its content")
	}
}

func TestThinkingBlockNeedsStart(t *testing.T) {
	mustPanic(t, "mujica: ThinkingBlock needs Started while Thinking", func() {
		render(func() {
			ThinkingBlock(ui.NewSignal(false), ThinkingBlockOptions{Thinking: func() bool { return true }}, func() {})
		})
	})
}

func TestThinkingBlockSnapshot(t *testing.T) {
	opened := ui.NewSignal(true)
	snapshot(t, "thinking_block", 420, 150, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			ThinkingBlock(opened, ThinkingBlockOptions{Elapsed: func() time.Duration { return 14 * time.Second }}, func() {
				ui.Text("The guest list has forty names; the hall seats thirty-six. Four must dine in the antechamber.")
			})
		})
	})
}

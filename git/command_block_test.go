package git

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/agent"
)

func commandBlockSample() agent.CommandRun {
	return agent.CommandRun{Command: "go test ./...", Output: "\x1b[32mok\x1b[0m  mujicaui  3.2s", ExitCode: 0, Duration: 3200 * time.Millisecond}
}

func TestCommandBlockToggleAndCopy(t *testing.T) {
	open, toggles := ui.NewSignal(false), 0
	var copied []string
	tt := show(t, 600, 300, func() {
		CommandBlock(commandBlockSample, open, CommandBlockOptions{OnCopy: func(w string) { copied = append(copied, w) }}).
			OnChange(func() { toggles++ })
	})
	if tt.HasText("mujicaui  3.2s") {
		t.Fatal("closed block shows output")
	}
	if !tt.HasText("exit 0") || !tt.HasText("3.2 s") {
		t.Fatalf("status: %q", tt.Texts())
	}
	if err := tt.Click("$ go test ./..."); err != nil {
		t.Fatal(err)
	}
	if !open.Peek() || toggles != 1 || !tt.HasText("ok  mujicaui  3.2s") {
		t.Fatalf("open %v toggles %d texts %q", open.Peek(), toggles, tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	if open.Peek() || toggles != 2 {
		t.Fatalf("Enter on the focused header: open %v toggles %d", open.Peek(), toggles)
	}
	_ = tt.Click("Copy command")
	if tt.Clipboard() != "go test ./..." {
		t.Fatalf("clipboard %q", tt.Clipboard())
	}
	_ = tt.Click("Copy output")
	if tt.Clipboard() != "ok  mujicaui  3.2s" || len(copied) != 2 || copied[1] != "output" {
		t.Fatalf("output copy %q %q", tt.Clipboard(), copied)
	}
}

func TestCommandBlockFailureRunningDisabled(t *testing.T) {
	open := ui.NewSignal(true)
	run := agent.CommandRun{Command: "make", Output: "boom", ExitCode: 2, Duration: 90 * time.Second}
	disabled := ui.NewSignal(false)
	live := ui.NewSignal(run)
	tt := show(t, 600, 300, func() {
		ui.Column().Children(func() {
			CommandBlock(live.Get, open, CommandBlockOptions{Prompt: "❯"}).Disabled(disabled.Get)
		})
	})
	if !tt.HasText("exit 2") || !tt.HasText("1m 30s") {
		t.Fatalf("failure: %q", tt.Texts())
	}
	run.Running = true
	live.Set(run)
	tt.Frame()
	if !tt.HasText("Running") || tt.HasText("exit 2") {
		t.Fatalf("running: %q", tt.Texts())
	}
	disabled.Set(true)
	tt.Frame()
	_ = tt.Click("❯ make")
	_ = tt.Click("Copy command")
	if !open.Peek() || tt.Clipboard() != "" {
		t.Fatalf("disabled block acted: open %v clipboard %q", open.Peek(), tt.Clipboard())
	}
}

func TestCommandBlockInvalid(t *testing.T) {
	for _, run := range []agent.CommandRun{{}, {Command: "x", Duration: -1}} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%+v did not panic", run)
				}
			}()
			render(func() {
				CommandBlock(func() agent.CommandRun { return run }, ui.NewSignal(false), CommandBlockOptions{})
			})
		}()
	}
}

func TestCommandBlockSnapshot(t *testing.T) {
	snapshot(t, "command_block", 620, 300, func() {
		ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
			CommandBlock(func() agent.CommandRun {
				return agent.CommandRun{Command: "go test -run Git ./...", Output: "\x1b[32mok\x1b[0m  \tmujicaui\t3.214s\n\x1b[33mwarn\x1b[0m slow test: TestCommitGraphVirtualized", Duration: 3214 * time.Millisecond}
			}, ui.NewSignal(true), CommandBlockOptions{})
			CommandBlock(func() agent.CommandRun {
				return agent.CommandRun{Command: "git push origin main", ExitCode: 1, Duration: 640 * time.Millisecond, Output: "rejected"}
			}, ui.NewSignal(false), CommandBlockOptions{})
		})
	})
}

package devtools

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/code"
)

func logStreamLines(n int) []code.LogLine {
	out := make([]code.LogLine, n)
	for i := range out {
		out[i] = code.LogLine{ID: fmt.Sprint(i), Level: code.LogLevel(i % 4), Text: fmt.Sprintf("\x1b[1mline\x1b[0m %d", i)}
	}
	return out
}

type logSignal = ui.Signal[[]code.LogLine]

func logLines(lines []code.LogLine) *logSignal { return ui.NewSignalFunc(lines, nil) }

func logState(v LogStreamState) *ui.Signal[LogStreamState] { return ui.NewSignal(v) }

func logStreamTester(t *testing.T, lines *logSignal, state *ui.Signal[LogStreamState], off bool, changes *int) *ui.Tester {
	return devtoolsTester(t, func() {
		LogStream(lines, state, LogStreamOptions{}).OnChange(func() { *changes++ }).Disabled(off)
	}, 700, 400)
}

func TestLogStreamFollowPauseResume(t *testing.T) {
	lines := logLines(logStreamLines(10))
	st := logState(LogStreamState{})
	n := 0
	tt := logStreamTester(t, lines, st, false, &n)
	if !tt.HasText("line 9") || tt.HasText("\x1b[1mline") {
		t.Fatalf("texts %q", tt.Texts())
	}
	_ = tt.Click("Pause")
	lines.Set(logStreamLines(13))
	tt.Frame()
	if !st.Peek().Paused || tt.HasText("line 12") || !tt.HasText("3 new lines") {
		t.Fatalf("paused: %q", tt.Texts())
	}
	_ = tt.Click("Resume")
	if st.Peek().Paused || !tt.HasText("line 12") || n != 2 {
		t.Fatalf("resume: %q changes %d", tt.Texts(), n)
	}
}

func TestLogStreamLevelFilter(t *testing.T) {
	st := logState(LogStreamState{})
	n := 0
	tt := logStreamTester(t, logLines(logStreamLines(8)), st, false, &n)
	_ = tt.Click("WARN")
	if st.Peek().MinLevel != code.LogWarn || tt.HasText("line 5") || !tt.HasText("line 6") || !tt.HasText("line 7") {
		t.Fatalf("filter: %v %q", st.Peek().MinLevel, tt.Texts())
	}
	tt.Key(0, ui.KeyRight)
	if st.Peek().MinLevel != code.LogError || tt.HasText("line 6") {
		t.Fatalf("keyboard filter: %v", st.Peek().MinLevel)
	}
}

func TestLogStreamDisabledEmptyMany(t *testing.T) {
	st := logState(LogStreamState{})
	n := 0
	tt := logStreamTester(t, logLines(logStreamLines(4)), st, true, &n)
	_ = tt.Click("Pause")
	_ = tt.Click("WARN")
	if n != 0 || st.Peek().Paused || st.Peek().MinLevel != code.LogDebug {
		t.Fatalf("disabled changed: %+v", st.Peek())
	}
	tt = logStreamTester(t, logLines(nil), logState(LogStreamState{}), false, &n)
	if !tt.HasText("No log lines") {
		t.Fatal("empty text missing")
	}
	many := logStreamLines(100000)
	tt = logStreamTester(t, logLines(many), logState(LogStreamState{}), false, &n)
	if got := len(tt.Texts()); got > 300 || !tt.HasText("line 99999") {
		t.Fatalf("%d texts; last line shown %v", got, tt.HasText("line 99999"))
	}
}

func TestLogStreamSnapshot(t *testing.T) {
	lines := []code.LogLine{
		{ID: "1", Level: code.LogInfo, Text: "server listening on :8080"},
		{ID: "2", Level: code.LogDebug, Text: "cache warm: 312 keys"},
		{ID: "3", Level: code.LogWarn, Text: "slow query \x1b[33m412 ms\x1b[0m on guests"},
		{ID: "4", Level: code.LogError, Text: "\x1b[31mpayment provider unreachable\x1b[0m"},
		{ID: "5", Level: code.LogInfo, Text: "retry 1 of 3 succeeded"},
	}
	snapshot(t, "log_stream", 640, 260, func() {
		st := logState(LogStreamState{})
		ui.Column().Style(s.Padding(16)).Children(func() { LogStream(lines, st, LogStreamOptions{Height: 220}) })
	})
}

func TestLogStreamAncestorDisabledAndEmptyFilter(t *testing.T) {
	lines := []code.LogLine{{ID: "r", Level: code.LogInfo, Text: "ready"}}
	st := logState(LogStreamState{})
	disabled := ui.NewSignal(false)
	tt := devtoolsTester(t, func() {
		ui.Column().Disabled(disabled.Get).Children(func() { LogStream(lines, st, LogStreamOptions{}) })
	}, 700, 400)
	_ = tt.Click("WARN")
	if !tt.HasText("No log lines") || st.Peek().MinLevel != code.LogWarn {
		t.Fatal("empty level filter")
	}
	disabled.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyRight)
	_ = tt.Click("Pause")
	if st.Peek().MinLevel != code.LogWarn || st.Peek().Paused {
		t.Fatal("disabled stream changed")
	}
}

func TestLogStreamReplacedLevels(t *testing.T) {
	lines := logLines([]code.LogLine{{ID: "r", Level: code.LogInfo, Text: "ready"}})
	changes := 0
	tt := logStreamTester(t, lines, logState(LogStreamState{MinLevel: code.LogWarn}), false, &changes)
	lines.Set([]code.LogLine{{ID: "f", Level: code.LogError, Text: "failed"}})
	tt.Frame()
	if !tt.HasText("failed") || tt.HasText("No log lines") {
		t.Fatal("replaced log levels retained old filter")
	}
}

func TestLogStreamInitiallyPausedKeepsCurrentLines(t *testing.T) {
	lines := logLines(logStreamLines(4))
	changes := 0
	tt := logStreamTester(t, lines, logState(LogStreamState{Paused: true}), false, &changes)
	if !tt.HasText("line 3") {
		t.Fatal("initial pause hid existing lines")
	}
	lines.Set(append(logStreamLines(4), code.LogLine{ID: "l", Level: code.LogInfo, Text: "later"}))
	tt.Frame()
	if tt.HasText("later") || !tt.HasText("1 new lines") {
		t.Fatal("initial pause did not freeze lines")
	}
}

func TestLogStreamFollowsState(t *testing.T) {
	state := logState(LogStreamState{})
	changes := 0
	tt := logStreamTester(t, logLines(logStreamLines(8)), state, false, &changes)
	state.Set(LogStreamState{MinLevel: code.LogWarn})
	tt.Frame()
	if tt.HasText("line 5") || !tt.HasText("line 6") || changes != 0 {
		t.Fatalf("set: changes %d %q", changes, tt.Texts())
	}
}

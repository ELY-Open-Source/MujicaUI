package code

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func logViewerLines(n int) []LogLine {
	at := time.Date(2026, 10, 5, 9, 0, 0, 0, time.UTC)
	lines := make([]LogLine, n)
	for i := range lines {
		lines[i] = LogLine{ID: fmt.Sprint(i), Time: at.Add(time.Duration(i) * time.Millisecond), Level: LogLevel(i % 4), Text: fmt.Sprintf("event %d", i)}
	}
	return lines
}

type logProbe struct {
	lines         *ui.Signal[[]LogLine]
	hidden        *ui.Signal[[4]bool]
	query         *ui.Signal[string]
	follow        *ui.Signal[bool]
	disabled      bool
	changed, seen int
}

func logViewerTester(t *testing.T, lines []LogLine, disabled bool) (*ui.Tester, *logProbe) {
	t.Helper()
	p := &logProbe{lines: ui.NewSignalFunc(lines, nil), hidden: ui.NewSignal([4]bool{}), query: ui.NewSignal(""), follow: ui.NewSignal(true), disabled: disabled}
	tt := open(t, 760, 420, func() {
		LogViewer(p.lines, p.hidden, p.query, p.follow).OnChange(func() { p.changed++ }).Disabled(p.disabled).Style(s.Height(400))
	})
	return tt, p
}

func (p *logProbe) add(l LogLine) { p.lines.Set(append(slices.Clone(p.lines.Peek()), l)) }

func logViewerRows(tt *ui.Tester) int {
	n := 0
	for _, s := range tt.Texts() {
		if strings.HasPrefix(s, "event ") {
			n++
		}
	}
	return n
}

func TestLogViewerHundredThousandLines(t *testing.T) {
	tt, p := logViewerTester(t, logViewerLines(100_000), false)
	if !tt.HasText("event 99999") {
		t.Fatal("follow did not start at the tail")
	}
	if n := logViewerRows(tt); n == 0 || n > 40 {
		t.Fatalf("built %d rows of 100000", n)
	}
	// Hiding a level refilters every line once.
	if err := tt.Click("ERROR"); err != nil {
		t.Fatal(err)
	}
	if !p.hidden.Peek()[LogError] || p.changed != 1 || tt.HasText("event 99999") || !tt.HasText("event 99998") || !tt.HasText("event 99996") {
		t.Fatalf("hidden %v changed %d after hiding ERROR", p.hidden.Peek(), p.changed)
	}
	if n := logViewerRows(tt); n > 40 {
		t.Fatalf("built %d rows after filtering", n)
	}
}

func TestLogViewerFollowsAppends(t *testing.T) {
	tt, p := logViewerTester(t, logViewerLines(50), false)
	p.add(LogLine{ID: "fresh", Level: LogInfo, Text: "event fresh"})
	tt.Frame()
	if !tt.HasText("event fresh") {
		t.Fatalf("appended line not followed: %q", tt.Texts())
	}
	if err := tt.Click("Follow"); err != nil {
		t.Fatal(err)
	}
	if p.follow.Peek() {
		t.Fatal("Follow toggle did not turn off")
	}
	tt.Scroll(ui.Point{X: 300, Y: 200}, 0, -2000)
	p.add(LogLine{ID: "later", Level: LogInfo, Text: "event later"})
	tt.Frame()
	if tt.HasText("event later") {
		t.Fatal("paused viewer jumped to the new line")
	}
}

func TestLogViewerFiltersFromOutside(t *testing.T) {
	tt, p := logViewerTester(t, logViewerLines(8), false)
	p.hidden.Set([4]bool{LogError: true})
	tt.Frame()
	if tt.HasText("event 7") || !tt.HasText("event 6") || p.changed != 0 {
		t.Fatalf("changed %d texts %q", p.changed, tt.Texts())
	}
}

func TestLogViewerHighlight(t *testing.T) {
	tt, p := logViewerTester(t, []LogLine{{ID: "w", Level: LogWarn, Text: "disk nearly full"}}, false)
	p.query.Set("FULL")
	tt.Frame()
	if !tt.HasText("disk nearly full") || !tt.HasText("WARN ") {
		t.Fatalf("texts %q", tt.Texts())
	}
	var spans []ui.Span
	open(t, 10, 10, func() { spans = CodeMatchSpans("disk nearly full", "FULL") })
	if len(spans) != 2 || spans[1].Text != "full" {
		t.Fatalf("highlight spans %+v", spans)
	}
}

func TestLogViewerDisabledAndEmpty(t *testing.T) {
	tt, p := logViewerTester(t, logViewerLines(8), true)
	_ = tt.Click("ERROR")
	if p.hidden.Peek()[LogError] {
		t.Fatal("disabled viewer changed its filter")
	}
	tt, _ = logViewerTester(t, nil, false)
	if !tt.HasText("No log lines") {
		t.Fatalf("texts %q", tt.Texts())
	}
}

func TestLogViewerSnapshot(t *testing.T) {
	snapshot(t, "log_viewer", 640, 230, func() {
		at := time.Date(2026, 10, 5, 9, 0, 0, 0, time.UTC)
		lines := []LogLine{
			{"1", at, LogDebug, "loading ledger index"},
			{"2", at.Add(12 * time.Millisecond), LogInfo, "court opened by the chancellor"},
			{"3", at.Add(40 * time.Millisecond), LogWarn, "seal of decree 41 is faded"},
			{"4", at.Add(91 * time.Millisecond), LogError, "seal of decree 42 missing"},
		}
		ui.Column().Style(s.Padding(12)).Children(func() {
			LogViewer(lines, ui.NewSignal([4]bool{}), ui.NewSignal("seal"), ui.NewSignal(true)).Style(s.Height(206))
		})
	})
}

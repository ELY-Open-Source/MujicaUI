package git

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func blameSample() []BlameLine {
	a := BlameLine{Hash: gitTestHash(1), Author: "Sakiko", When: gitTestTime, Summary: "Add the graph"}
	b := BlameLine{Hash: gitTestHash(2), Author: "Uika", When: gitTestTime, Summary: "Comment the lanes"}
	lines := []string{"package mujica", "", "/* lanes", "   per row */", "func lanes() int {", "\treturn 2", "}"}
	out := make([]BlameLine, len(lines))
	for i, s := range lines {
		ln := a
		if i >= 2 && i <= 3 {
			ln = b
		}
		ln.Text = s
		out[i] = ln
	}
	return out
}

func TestBlameViewGroupsCommits(t *testing.T) {
	tt := show(t, 700, 340, func() {
		BlameView(blameSample(), BlameViewOptions{Language: "go"}).Style(s.Height(300))
	})
	count := 0
	for _, txt := range tt.Texts() {
		if txt == "Sakiko" || txt == "Uika" {
			count++
		}
	}
	// Three runs: lines 1-2, 3-4 and 5-7.
	if count != 3 {
		t.Fatalf("author shown %d times, want 3: %q", count, tt.Texts())
	}
	if _, ok := tt.Find(fmt.Sprintf("Line 4, Uika, %s", gitShortHash(gitTestHash(2)))); !ok {
		t.Fatal("line 4 gutter not named")
	}
	if blocks := blameViewBlocks(blameSample(), "go"); !blocks[3] || blocks[4] {
		t.Fatalf("block comment state %v", blocks)
	}
}

func TestBlameViewHoverDetails(t *testing.T) {
	tt := show(t, 700, 340, func() {
		BlameView(blameSample(), BlameViewOptions{}).Style(s.Height(300))
	})
	r, _ := tt.Find("Uika")
	tt.MoveTo(ui.Point{X: r.X + 2, Y: r.Y + 2})
	tt.Advance(650 * time.Millisecond)
	tt.MoveTo(ui.Point{X: r.X + 3, Y: r.Y + 2})
	tt.Frame()
	if tt.HasText(gitTestHash(2) + "\nUika · 2026-10-05\nComment the lanes") {
		return
	}
	t.Fatalf("no hover details: %q", tt.Texts())
}

func TestBlameViewVirtualized(t *testing.T) {
	lines := make([]BlameLine, 100000)
	for i := range lines {
		lines[i] = BlameLine{Hash: gitTestHash(i / 3), Author: "Sakiko", When: gitTestTime, Text: fmt.Sprintf("line %d", i)}
	}
	indexed := countLogs(t, "mujica: blame view index")
	tt := show(t, 700, 440, func() {
		BlameView(lines, BlameViewOptions{}).Style(s.Height(400))
	})
	if n := len(tt.Texts()); n > 400 {
		t.Fatalf("%d texts for 100,000 lines", n)
	}
	tt.Frame()
	if *indexed != 1 {
		t.Fatal("highlight state recomputed without a data change")
	}
}

func TestBlameViewSnapshot(t *testing.T) {
	lines := blameSample()
	snapshot(t, "blame_view", 640, 300, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			BlameView(lines, BlameViewOptions{Language: "go"}).Style(s.Height(260))
		})
	})
}

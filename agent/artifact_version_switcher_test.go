package agent

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var artifactVersionsSample = []ArtifactVersion{
	{Label: "v1", Note: "First draft"},
	{Label: "v2", Note: "Added the quartet"},
	{Label: "v3", Note: "Moved the wine table"},
}

type versionEvent struct{ Changed, Compare bool }

func versionTester(cur *ui.Signal[int], got *[]versionEvent, disabled bool) *ui.Tester {
	return ui.NewTester(view(func() {
		opts := ArtifactVersionSwitcherOptions{OnCompare: func() { *got = append(*got, versionEvent{Compare: true}) }}
		ArtifactVersionSwitcher(cur, artifactVersionsSample, opts).Disabled(disabled).
			OnChange(func() { *got = append(*got, versionEvent{Changed: true}) })
	}), 600, 120)
}

func TestArtifactVersionSwitcherStepsAndCompare(t *testing.T) {
	sig := ui.NewSignal(2)
	cur := sig.Peek
	var got []versionEvent
	tt := versionTester(sig, &got, false)
	if !tt.HasText("3 of 3") || !tt.HasText("Moved the wine table") || !tt.HasText("Compare with v2") {
		t.Fatalf("texts %q", tt.Texts())
	}
	_ = tt.Click("Compare with v2")
	if len(got) != 1 || !got[0].Compare || cur() != 2 {
		t.Fatalf("compare: %+v", got)
	}
	_ = tt.Click("Older version")
	_ = tt.Click("Older version")
	if cur() != 0 || tt.HasText("Compare with v1") || !tt.HasText("First draft") {
		t.Fatalf("older: cur %d texts %q", cur(), tt.Texts())
	}
	_ = tt.Click("Older version") // disabled at the first version
	if cur() != 0 || len(got) != 3 {
		t.Fatalf("past the first: cur %d events %d", cur(), len(got))
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if cur() != 1 {
		t.Fatalf("Right: cur %d", cur())
	}
	sig.Set(2)
	tt.Frame()
	if !tt.HasText("3 of 3") {
		t.Fatalf("outside set: %q", tt.Texts())
	}
}

func TestArtifactVersionSwitcherDisabledAndRange(t *testing.T) {
	sig := ui.NewSignal(1)
	cur := sig.Peek
	var got []versionEvent
	tt := versionTester(sig, &got, true)
	_ = tt.Click("Older version")
	_ = tt.Click("Compare with v1")
	if cur() != 1 || len(got) != 0 {
		t.Fatalf("disabled moved: cur %d %+v", cur(), got)
	}
	defer func() {
		if recover() == nil {
			t.Fatal("out-of-range current did not panic")
		}
	}()
	versionTester(ui.NewSignal(5), &got, false)
}

func TestArtifactVersionSwitcherSnapshot(t *testing.T) {
	snapshot(t, "artifact_version_switcher", 560, 90, func() {
		cur := ui.NewSignal(1)
		ui.Column().Style(s.Padding(16)).Children(func() {
			ArtifactVersionSwitcher(cur, artifactVersionsSample, ArtifactVersionSwitcherOptions{})
		})
	})
}

func TestArtifactVersionSwitcherKeepsFocusAtEnds(t *testing.T) {
	const older, newer = "Older version", "Newer version"
	var got []versionEvent
	sig := ui.NewSignal(1)
	tt := versionTester(sig, &got, false)
	tt.Key(0, ui.KeyTab)
	tt.KeyPress(0, ui.KeyEnter)
	tt.KeyRepeat(0, ui.KeyEnter)
	tt.KeyRelease(0, ui.KeyEnter)
	if sig.Peek() != 0 || len(got) != 1 || !tt.Focused(older) {
		t.Fatalf("at the first: cur %d events %d", sig.Peek(), len(got))
	}
	if info, ok := tt.AccessNamed(older); !ok || !info.Disabled {
		t.Fatalf("%s does not read as off: %+v", older, info)
	}
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight)
	if sig.Peek() != 2 {
		t.Fatalf("reverse arrow: cur %d", sig.Peek())
	}
	tt.Key(0, ui.KeyTab)
	if tt.Focused(older) || tt.Focused(newer) {
		t.Fatal("the button that is off took the Tab")
	}
}

func TestArtifactVersionSwitcherCompareGoneKeepsArrows(t *testing.T) {
	var got []versionEvent
	sig := ui.NewSignal(1)
	tt := versionTester(sig, &got, false)
	if err := tt.Focus("Compare with v1"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyRight)
	if sig.Peek() != 1 {
		t.Fatalf("Compare gone: cur %d", sig.Peek())
	}
}

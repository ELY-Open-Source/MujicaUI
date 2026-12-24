package chat

import (
	"testing"

	"github.com/ELY-Open-Source/MujicaUI/agent"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestArtifactCardOpens(t *testing.T) {
	opens, changes := 0, 0
	tt := chatTester(480, 160, func() {
		ArtifactCard(func() { opens++ }, ArtifactCardOptions{Kind: agent.ArtifactDocument, Title: "Decree", Detail: func() string { return "2 pages" }}).
			OnChange(func() { changes++ })
	})
	if !tt.HasText("Document · 2 pages") {
		t.Fatalf("texts %q", tt.Texts())
	}
	_ = tt.Click("Decree")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if opens != 2 || changes != 0 {
		t.Fatalf("opens %d changes %d", opens, changes)
	}
}

func TestArtifactCardStreamingDisabledAndChecks(t *testing.T) {
	opens := 0
	tt := chatTester(480, 160, func() {
		ArtifactCard(func() { opens++ }, ArtifactCardOptions{Kind: agent.ArtifactWeb, Title: "Menu", Streaming: func() bool { return true }}).
			Disabled(func() bool { return true })
	})
	_ = tt.Click("Menu")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if opens != 0 || !tt.HasText("Web page") {
		t.Fatalf("opens %d texts %q", opens, tt.Texts())
	}
	for _, opts := range []ArtifactCardOptions{{}, {Title: "x", Kind: 7}} {
		mustPanic(t, "mujica: ArtifactCard", func() { render(func() { ArtifactCard(func() {}, opts) }) })
	}
	mustPanic(t, `mujica: ArtifactCard "x" requires non-nil onOpen`, func() { render(func() { ArtifactCard(nil, ArtifactCardOptions{Title: "x"}) }) })
}

func TestArtifactCardSnapshot(t *testing.T) {
	snapshot(t, "artifact_card", 460, 210, func() {
		ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
			ArtifactCard(func() {}, ArtifactCardOptions{Kind: agent.ArtifactCode, Title: "seating.go", Detail: func() string { return "Go · 120 lines" }})
			ArtifactCard(func() {}, ArtifactCardOptions{Kind: agent.ArtifactDocument, Title: "Royal decree", Streaming: func() bool { return true }})
			ArtifactCard(func() {}, ArtifactCardOptions{Kind: agent.ArtifactWeb, Title: "Ball invitation"}).Disabled(func() bool { return true })
		})
	})
}

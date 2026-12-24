package project

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

func TestIssueIdBadgeCopy(t *testing.T) {
	n, disabled := 0, ui.NewSignal(false)
	tt := ui.NewTester(func() {
		core.Use(func() core.Settings { return core.Settings{} }, func() {
			ui.Column().Children(func() {
				IssueIdBadge("ENG-123", IssueIdBadgeOptions{Copyable: true, OnCopy: func() { n++ }}).Disabled(disabled.Get)
				IssueIdBadge("OPS-7", IssueIdBadgeOptions{})
			})
		})
	}, 300, 120)
	_ = tt.Click("Copy ENG-123")
	if tt.Clipboard() != "ENG-123" || n != 1 || !tt.HasText("Copied") {
		t.Fatalf("copy %q %d %v", tt.Clipboard(), n, tt.Texts())
	}
	if a := tt.Announcements(); len(a) != 1 || a[0] != "ENG-123 copied" {
		t.Fatalf("announce %q", a)
	}
	tt.SetClipboard("")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if tt.Clipboard() != "ENG-123" || n != 2 {
		t.Fatal("Enter should copy")
	}
	if !tt.HasText("OPS-7") || tt.HasText("Copy OPS-7") {
		t.Fatal("plain badge should not be a button")
	}
	disabled.Set(true)
	tt.SetClipboard("")
	tt.Frame()
	_ = tt.Click("Copy ENG-123")
	if tt.Clipboard() != "" || n != 2 {
		t.Fatal("disabled badge copied")
	}
}

func TestIssueIdBadgeCopiedFades(t *testing.T) {
	tt := ui.NewTester(func() {
		core.Use(func() core.Settings { return core.Settings{} }, func() {
			IssueIdBadge("ENG-1", IssueIdBadgeOptions{Copyable: true})
		})
	}, 300, 120)
	_ = tt.Click("Copy ENG-1")
	if !tt.HasText("Copied") {
		t.Fatal("no Copied note")
	}
	tt.Advance(issueCopiedFor + 50*time.Millisecond)
	if tt.HasText("Copied") {
		t.Fatal("Copied should go away")
	}
}

func TestIssueIdBadgeInvalid(t *testing.T) {
	for _, id := range []string{"eng-1", "ENG-0", "ENG123", ""} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%q: expected panic", id)
				}
			}()
			ui.NewTester(func() { core.Use(nil, func() { IssueIdBadge(id, IssueIdBadgeOptions{}) }) }, 10, 10)
		}()
	}
}

func TestIssueIdBadgeSnapshot(t *testing.T) {
	snapshot(t, "issue_id_badge", 300, 60, func() {
		ui.Row().Style(s.Padding(16), s.Gap(12), s.Align(s.Center)).Children(func() {
			IssueIdBadge("ENG-123", IssueIdBadgeOptions{Copyable: true})
			IssueIdBadge("OPS-7", IssueIdBadgeOptions{})
		})
	})
}

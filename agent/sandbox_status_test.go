package agent

import (
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func sandboxSample(expires time.Time) SandboxInfo {
	return SandboxInfo{Name: "sandbox-7", State: SandboxRunning, Expires: expires, Resources: []SandboxResource{
		{Name: "CPU", Used: 1.5, Limit: 2, Unit: "cores"},
		{Name: "Memory", Used: 3.8, Limit: 4, Unit: "GB"},
	}}
}

func TestSandboxStatusResourcesAndCountdown(t *testing.T) {
	info := ui.NewSignalFunc(SandboxInfo{Name: "x"}, nil)
	tt := ui.NewTester(view(func() {
		SandboxStatus(info.Get, SandboxStatusOptions{Still: true})
	}), 480, 300)
	info.Set(sandboxSample(tt.Now().Add(90 * time.Second)))
	tt.Frame()
	tt.Frame()
	for _, s := range []string{"sandbox-7", "Running", "1.5 / 2 cores", "3.8 / 4 GB", "Near the limit"} {
		if !tt.HasText(s) {
			t.Fatalf("missing %q in %q", s, tt.Texts())
		}
	}
	left := ""
	for _, s := range tt.Texts() {
		if strings.HasSuffix(s, " left") {
			left = s
		}
	}
	if !strings.HasPrefix(left, "1 m ") {
		t.Fatalf("countdown %q", left)
	}
	info.Set(sandboxSample(tt.Now().Add(-time.Second)))
	tt.Frame()
	tt.Frame()
	if !tt.HasText("Time is up") {
		t.Fatalf("expired: %q", tt.Texts())
	}
	stopped := info.Peek()
	stopped.State = SandboxStopped
	info.Set(stopped)
	tt.Frame()
	if !tt.HasText("Stopped") || tt.HasText("Time is up") {
		t.Fatalf("stopped: %q", tt.Texts())
	}
}

func TestSandboxStatusRejectsBadResource(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("no panic")
		}
	}()
	ui.NewTester(view(func() {
		SandboxStatus(func() SandboxInfo {
			return SandboxInfo{Name: "x", Resources: []SandboxResource{{Name: "CPU", Used: 3, Limit: 2}}}
		}, SandboxStatusOptions{})
	}), 200, 200)
}

func TestSandboxStatusSnapshot(t *testing.T) {
	snapshot(t, "sandbox_status", 440, 230, func() {
		info := sandboxSample(time.Time{})
		info.Resources = append(info.Resources, SandboxResource{Name: "Disk", Used: 12, Limit: 40, Unit: "GB"})
		ui.Column().Style(s.Padding(16)).Children(func() { SandboxStatus(func() SandboxInfo { return info }, SandboxStatusOptions{Still: true}) })
	})
}

package devtools

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/data"
)

var resourceSample = []ResourceReading{
	{ID: "cpu", Name: "CPU", Used: 45, Total: 100},
	{ID: "mem", Name: "Memory", Used: 6.4, Total: 8, Unit: "GB"},
	{ID: "disk", Name: "Disk", Used: 470, Total: 500, Unit: "GB"},
}

func TestResourceGaugeThresholdsAndKeyboard(t *testing.T) {
	tt := showClean(t, 700, 300, func() {
		ResourceGauge(resourceSample, ResourceGaugeOptions{})
	})
	if !tt.HasText("6.4 / 8 GB") || !tt.HasText("470 / 500 GB") {
		t.Fatalf("texts %q", tt.Texts())
	}
	tt.Key(0, ui.KeyTab) // CPU dial
	tt.Key(0, ui.KeyRight)
	if !tt.HasText("45 % · Normal") {
		t.Fatalf("CPU readout: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if !tt.HasText("80 % · High") {
		t.Fatalf("memory readout: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if !tt.HasText("94 % · Critical") {
		t.Fatalf("disk readout: %q", tt.Texts())
	}
}

func TestResourceGaugeRejectsBadReading(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("no panic")
		}
	}()
	showClean(t, 200, 200, func() {
		ResourceGauge([]ResourceReading{{Name: "CPU", Used: 5, Total: 4}}, ResourceGaugeOptions{})
	})
}

func TestResourceGaugeSnapshot(t *testing.T) {
	snapshot(t, "resource_gauge", 680, 250, func() {
		ui.Column().Style(s.Padding(16)).Children(func() { ResourceGauge(resourceSample, ResourceGaugeOptions{}) })
	})
}

func TestResourceGaugeRejectsInfiniteTotal(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("infinite capacity accepted")
		}
	}()
	showClean(t, 400, 300, func() {
		ResourceGauge([]ResourceReading{{Name: "CPU", Total: math.Inf(1)}}, ResourceGaugeOptions{})
	})
}

func TestResourceGaugeFollowsReadings(t *testing.T) {
	readings := ui.NewSignalFunc(resourceSample, nil)
	tt := showClean(t, 700, 300, func() { ResourceGauge(readings, ResourceGaugeOptions{}) })
	readings.Set([]ResourceReading{{ID: "mem", Name: "Memory", Used: 7, Total: 8, Unit: "GB"}})
	tt.Frame()
	if !tt.HasText("7 / 8 GB") || tt.HasText("470 / 500 GB") {
		t.Fatalf("texts %q", tt.Texts())
	}
}

func TestResourceGaugeEmptyState(t *testing.T) {
	tt := showClean(t, 600, 300, func() { ResourceGauge([]ResourceReading(nil), ResourceGaugeOptions{}) })
	if !tt.HasText("No resources") {
		t.Fatal("empty resource state")
	}
}

func TestResourceGaugeLoadingErrorAndDisabledRetry(t *testing.T) {
	status, disabled := ui.NewSignal(data.DataLoading), ui.NewSignal(false)
	retries := 0
	tt := showClean(t, 400, 300, func() {
		ui.Column().Disabled(disabled).Children(func() {
			ResourceGauge(resourceSample[:1], ResourceGaugeOptions{Status: status.Get, Error: func() string { return "offline" }, OnRetry: func() { retries++ }})
		})
	})
	if !tt.HasText("Loading") {
		t.Fatal("loading resource")
	}
	status.Set(data.DataFailed)
	tt.Frame()
	_ = tt.Click("Retry")
	if retries != 1 || !tt.HasText("offline") {
		t.Fatal("error retry")
	}
	disabled.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if retries != 1 {
		t.Fatal("disabled resource retry")
	}
}

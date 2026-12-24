package devtools

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

var servicesSample = []ServiceItem{
	{ID: "api", Name: "API", Health: ServiceOperational},
	{ID: "search", Name: "Search", Health: ServiceDegraded, Note: "Indexing is slow"},
	{ID: "pay", Name: "Payments", Health: ServiceOutage, Note: "Provider unreachable"},
}

func TestServiceStatusSummaryAndRows(t *testing.T) {
	services := ui.NewSignalFunc(servicesSample, nil)
	tt := showClean(t, 520, 400, func() {
		ServiceStatus(services, ServiceStatusOptions{})
	})
	for _, s := range []string{"Some services down", "1 up · 1 degraded · 1 down", "Degraded", "Outage", "Provider unreachable"} {
		if !tt.HasText(s) {
			t.Fatalf("missing %q in %q", s, tt.Texts())
		}
	}
	services.Set(servicesSample[:1])
	tt.Frame()
	if !tt.HasText("All systems operational") {
		t.Fatalf("all ok: %q", tt.Texts())
	}
	services.Set(nil)
	tt.Frame()
	if !tt.HasText("No services") {
		t.Fatal("empty")
	}
}

func TestServiceStatusManyVirtualized(t *testing.T) {
	many := make([]ServiceItem, 100000)
	for i := range many {
		many[i] = ServiceItem{ID: fmt.Sprint(i), Name: fmt.Sprint("svc ", i)}
	}
	tt := showClean(t, 520, 400, func() {
		ServiceStatus(many, ServiceStatusOptions{})
	})
	if n := len(tt.Texts()); n > 300 {
		t.Fatalf("%d texts", n)
	}
}

func TestServiceStatusSnapshot(t *testing.T) {
	snapshot(t, "service_status", 520, 280, func() {
		ui.Column().Style(s.Padding(16)).Children(func() { ServiceStatus(servicesSample, ServiceStatusOptions{}) })
	})
}

func TestServiceStatusRejectsUnknownHealth(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("unknown service health accepted")
		}
	}()
	showClean(t, 400, 300, func() {
		ServiceStatus([]ServiceItem{{Name: "API", Health: 99}}, ServiceStatusOptions{})
	})
}

func TestServiceStatusFollowsItemAndRejectsTwins(t *testing.T) {
	services := ui.NewSignalFunc([]ServiceItem{{ID: "api", Name: "API"}}, nil)
	tt := showClean(t, 520, 400, func() { ServiceStatus(services, ServiceStatusOptions{}) })
	services.Set([]ServiceItem{{ID: "api", Name: "API", Health: ServiceOutage}})
	tt.Frame()
	if !tt.HasText("Outage") || tt.HasText("Operational") {
		t.Fatalf("same ID, new health: %q", tt.Texts())
	}
	defer func() {
		if recover() == nil {
			t.Fatal("twin IDs accepted")
		}
	}()
	showClean(t, 520, 400, func() {
		ServiceStatus([]ServiceItem{{ID: "a", Name: "A"}, {ID: "a", Name: "B"}}, ServiceStatusOptions{})
	})
}

// showClean opens view with the zero settings; what MyGo reports of it fails t.
func showClean(t *testing.T, w, h float32, view func()) *ui.Tester {
	t.Helper()
	return snaptest.Open(t, w, h, core.Settings{}, ui.TesterOptions{}, view)
}

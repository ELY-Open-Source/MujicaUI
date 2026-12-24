package datetime_test

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/datetime"
)

func ExampleAgendaView() {
	loc := time.Local
	events := ui.NewSignalFunc(exampleEvents(loc), nil)
	from := core.Date{Year: 2026, Month: time.October, Day: 12}
	view := func() {
		datetime.AgendaView(events, datetime.AgendaViewOptions{Location: loc,
			From:   func() core.Date { return from },
			Days:   func() int { return 14 },
			OnOpen: func(id string) { fmt.Println("open", id) }})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

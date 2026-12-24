package datetime_test

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/datetime"
)

func ExampleAvailabilityPicker() {
	days := []core.Date{{Year: 2026, Month: time.October, Day: 12}, {Year: 2026, Month: time.October, Day: 13}}
	mine := ui.NewSignalFunc([][]bool{make([]bool, 18), make([]bool, 18)}, nil)
	view := func() {
		datetime.AvailabilityPicker(mine, datetime.AvailabilityPickerOptions{Days: days}).OnChange(func() { fmt.Println("availability changed") })
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

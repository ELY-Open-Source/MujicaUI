package feedback

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// Status is a system or item state. The zero value is StatusSuccess.
type Status int

const (
	StatusSuccess Status = iota
	StatusWarning
	StatusError
	StatusOffline
	StatusBusy
)

func (s Status) String() string {
	switch s {
	case StatusSuccess:
		return "success"
	case StatusWarning:
		return "warning"
	case StatusError:
		return "error"
	case StatusOffline:
		return "offline"
	case StatusBusy:
		return "busy"
	}
	panic(fmt.Sprintf("mujica: unknown Status %d", int(s)))
}

// StatusIndicatorOptions configure a StatusIndicator.
type StatusIndicatorOptions struct {
	// Label follows and replaces the status's built-in word, as "Database online".
	Label func() string
}

// StatusIndicator shows a status by its own shape and a word, never by color alone.
func StatusIndicator(status func() Status, opts StatusIndicatorOptions) ui.Element {
	if status == nil {
		panic("mujica: StatusIndicator requires non-nil status")
	}
	now := ui.NewMemo(status)
	words := map[Status]string{}
	for st := StatusSuccess; st <= StatusBusy; st++ {
		words[st] = core.Msg("status_indicator." + st.String())
	}
	given := option(opts.Label)
	label := func() string {
		st := now.Get()
		_ = st.String() // panics on an unknown Status
		if l := given(); l != "" {
			return l
		}
		return words[st]
	}
	k := core.Tokens()
	u := core.Density().Unit()
	row := ui.Row().Style(s.Align(s.Center), s.Gap(u*1.5)).Role(ui.RoleStatus).Label(label)
	return row.Children(func() {
		ui.DynamicOn(now.Get, func(st Status) {
			var tone s.Color
			var icon *ui.SVG
			switch st {
			case StatusSuccess:
				tone, icon = k.Success, icons.Must("circle-check")
			case StatusWarning:
				tone, icon = k.Warning, icons.Must("triangle-alert")
			case StatusError:
				tone, icon = k.Danger, icons.Must("circle-x")
			case StatusOffline:
				tone, icon = k.TextMuted, icons.Must("wifi-off")
			case StatusBusy:
				core.Spinner(core.SpinnerOptions{Size: 16, Color: k.Info, Label: label})
				return
			}
			ui.Icon(icon).Style(s.Size(16, 16), s.TextColor(tone))
		})
		ui.Text(label).Style(s.TextColor(k.Text), s.FontSize(core.FontSize(theme.BodySize)), s.SingleLine(true))
	})
}

package data

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

// DataStatus is the load state of a data view's rows.
type DataStatus int

const (
	DataReady DataStatus = iota
	// DataLoading is the first load, before any row came.
	DataLoading
	// DataLoadingMore appends rows below those shown.
	DataLoadingMore
	// DataFailed shows the error with a retry action.
	DataFailed
	// DataUnloaded marks a tree item whose children were not asked for yet.
	DataUnloaded
)

// DataPlaceholder fills an empty view with its status, all followed; onRetry, which may be nil, runs on a retry.
func DataPlaceholder(status func() DataStatus, errText, empty func() string, emptyDefault string, onRetry func()) ui.Element {
	k, u := core.Tokens(), core.Density().Unit()
	status, empty = followed(status), followed(empty)
	return ui.Column().Style(s.Grow(1), s.MinHeight(u*30), s.Align(s.Center), s.Justify(s.Center), s.Gap(u*3), s.Padding(u*6)).Children(func() {
		ui.DynamicOn(status, func(st DataStatus) {
			switch st {
			case DataLoading, DataLoadingMore, DataUnloaded:
				core.Spinner(core.SpinnerOptions{Label: always(core.Msg("list.loading")), ShowLabel: true})
			case DataFailed:
				dataErrorLine(errText, 20)
				dataRetry(input.Secondary, onRetry)
			default:
				ui.Icon(icons.Must("inbox")).Style(iconSize(24), s.TextColor(k.TextMuted))
				ui.Text(func() string {
					if text := empty(); text != "" {
						return text
					}
					return emptyDefault
				}).Style(s.TextColor(k.TextMuted))
			}
		})
	})
}

// dataFooter shows appending and failed loads below rows.
func dataFooter(status func() DataStatus, errText func() string, onRetry func()) {
	u := core.Density().Unit()
	ui.DynamicOn(followed(status), func(st DataStatus) {
		switch st {
		case DataLoadingMore:
			ui.Row().Style(s.Padding(u*2, u*3), s.NoShrink(true)).Children(func() {
				core.Spinner(core.SpinnerOptions{Label: always(core.Msg("list.loadingMore")), ShowLabel: true})
			})
		case DataFailed:
			ui.Row().Style(s.Padding(u*2, u*3), s.Gap(u*3), s.NoShrink(true)).Children(func() {
				dataErrorLine(errText, 16).Style(s.Grow(1))
				dataRetry(input.Ghost, onRetry)
			})
		}
	})
}

func dataErrorLine(errText func() string, size float32) ui.Element {
	text := followed(errText)
	return ui.Row().Style(s.Gap(core.Density().Unit()*2), s.TextColor(core.Tokens().Danger)).Children(func() {
		ui.Icon(icons.Must("circle-alert")).Style(iconSize(size))
		ui.Text(func() string { return DataError(text()) }).Role(ui.RoleStatus)
	})
}

func dataRetry(variant input.ButtonVariant, onRetry func()) {
	input.Button(core.Msg("list.retry"), func() {
		if onRetry != nil {
			onRetry()
		}
	}, input.ButtonOptions{Variant: always(variant), Icon: always(icons.Must("refresh-cw"))})
}

// DataError returns the error text, or the built-in one when empty.
func DataError(text string) string {
	if text == "" {
		return core.Msg("list.failed")
	}
	return text
}

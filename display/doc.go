// Package display holds MujicaUI text, headings, icons, images, avatars and other read-only display.
package display

import (
	"reflect"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

// needsLabel panics with text on a nil or a fixed empty label.
func needsLabel[L ui.StringValue](label L, text string) {
	v := reflect.ValueOf(label)
	if core.IsNil(label) || v.Kind() == reflect.String && v.Len() == 0 {
		panic(text)
	}
}

// optional reads an option that follows; nil is the zero.
func optional[T any](read func() T) func() T {
	if read != nil {
		return read
	}
	return func() (zero T) { return zero }
}

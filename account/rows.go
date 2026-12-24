package account

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// accountRows shows items in a column, past eight in a virtual list; reveal scrolls that list.
func accountRows[T comparable, K comparable](items func() []T, key func(T) K, row func(T)) (root ui.Element, reveal func(i int)) {
	var list *ui.ListElement[T, K]
	root = ui.Column().Style(s.MinHeight(0), s.Shrink(1), s.Align(s.Stretch))
	root.Children(func() {
		ui.Show(func() bool { return len(items()) > 8 }, func() {
			list = ui.List(items, key, func(it T, _ ui.ListRow) { row(it) })
			list.Style(s.Height(320), s.MinHeight(0), s.Shrink(1))
		}, func() { ui.For(items, key, row) })
	})
	return root, func(i int) {
		if list != nil && len(items()) > 8 {
			list.Reveal(i, 0, 40)
		}
	}
}

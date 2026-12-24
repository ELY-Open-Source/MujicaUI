// Package reports reads what MyGo reports of a tested view.
package reports

import (
	"errors"
	"fmt"

	"github.com/egoist/mygo/ui"
)

// Of joins the entries of MyGo's four reports on tt.
func Of(tt *ui.Tester) error {
	var errs []error
	for _, r := range []struct {
		name string
		at   []string
	}{
		{"Untracked", tt.Untracked()}, {"OwnedWrites", tt.OwnedWrites()},
		{"StaticEffects", tt.StaticEffects()}, {"StoreWrites", tt.StoreWrites()},
	} {
		for _, at := range r.at {
			errs = append(errs, fmt.Errorf("%s: %s", r.name, at))
		}
	}
	return errors.Join(errs...)
}

package files

import (
	"log/slog"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

// Permission defines access to a shared item.
type Permission int

const (
	PermissionView Permission = iota
	PermissionComment
	PermissionEdit
)

// PermissionSelectOptions configure a PermissionSelect.
type PermissionSelectOptions struct {
	// Label names the select, as the person it is for.
	Label string
}

// permissionName is a permission's built-in name.
func permissionName(p Permission) string {
	if p < PermissionView || p > PermissionEdit {
		panic("mujica: Permission out of range")
	}
	return core.Msg([...]string{"permission_select.view", "permission_select.comment", "permission_select.edit"}[p])
}

// PermissionSelect chooses can view, can comment or can edit.
func PermissionSelect(value *ui.Signal[Permission], opts PermissionSelectOptions) ui.Element {
	if value == nil {
		panic("mujica: PermissionSelect needs a value")
	}
	ui.Effect(func() { permissionName(value.Get()) })
	options := make([]input.SelectOption[Permission], 3)
	for p := PermissionView; p <= PermissionEdit; p++ {
		options[p] = input.SelectOption[Permission]{Value: p, Label: permissionName(p)}
	}
	label := opts.Label
	if label == "" {
		label = core.Msg("permission_select.label")
	}
	root := input.Select(value, options, input.SelectOptions{Label: label})
	return root.OnChange(func() { slog.Debug("mujica: permission_select change", "permission", value.Peek()) })
}

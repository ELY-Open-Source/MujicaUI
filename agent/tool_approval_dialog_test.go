package agent

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/input"
)

type approvalApp struct {
	open            *ui.Signal[bool]
	allowed, denied int
}

func (a *approvalApp) view() {
	input.Button("Run", func() { a.open.Set(true) }, input.ButtonOptions{})
	ToolApprovalDialog(a.open, ToolApprovalOptions{Tool: "delete_files", Args: `{"glob":"*.tmp"}`, Reason: "Clean the build folder.",
		OnAction: func(id string) {
			if id == ToolAllow {
				a.allowed++
			}
			if id == ToolDeny {
				a.denied++
			}
		}})
}

func newApprovalApp() (*approvalApp, *ui.Tester) {
	a := &approvalApp{open: ui.NewSignal(false)}
	tt := ui.NewTester(view(a.view), 600, 500)
	_ = tt.Click("Run")
	return a, tt
}

func TestToolApprovalDialogDenyFirst(t *testing.T) {
	a, tt := newApprovalApp()
	for _, s := range []string{"delete_files", "Clean the build folder.", `  "glob": "*.tmp"`} {
		if !tt.HasText(s) {
			t.Fatalf("missing %q in %q", s, tt.Texts())
		}
	}
	if !tt.Focused("Deny") {
		t.Fatal("Deny does not have the focus")
	}
	tt.Key(0, ui.KeyEnter)
	if a.denied != 1 || a.allowed != 0 || a.open.Peek() {
		t.Fatalf("Enter: denied %d allowed %d open %v", a.denied, a.allowed, a.open.Peek())
	}
	if !tt.Focused("Run") {
		t.Fatal("focus not restored")
	}
}

func TestToolApprovalDialogAllowByTabAndBackdrop(t *testing.T) {
	a, tt := newApprovalApp()
	tt.ClickAt(ui.Point{X: 5, Y: 495})
	if !a.open.Peek() || a.denied != 0 {
		t.Fatal("backdrop click acted")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Allow") {
		t.Fatal("Tab did not reach Allow")
	}
	tt.Key(0, ui.KeyEnter)
	if a.allowed != 1 || a.denied != 0 || a.open.Peek() {
		t.Fatalf("allowed %d denied %d", a.allowed, a.denied)
	}
}

func TestToolApprovalDialogEscapeDenies(t *testing.T) {
	a, tt := newApprovalApp()
	tt.Key(0, ui.KeyEscape)
	if a.denied != 1 || a.allowed != 0 || a.open.Peek() {
		t.Fatalf("Escape: denied %d allowed %d open %v", a.denied, a.allowed, a.open.Peek())
	}
}

func TestToolApprovalDialogNeedsTool(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("no panic")
		}
	}()
	open := ui.NewSignal(true)
	ui.NewTester(view(func() {
		ToolApprovalDialog(open, ToolApprovalOptions{})
	}), 200, 200)
}

func TestToolApprovalDialogSnapshot(t *testing.T) {
	snapshot(t, "tool_approval_dialog", 560, 380, func() {
		open := ui.NewSignal(true)
		ToolApprovalDialog(open, ToolApprovalOptions{Tool: "delete_files", Args: `{"glob":"build/*.tmp","dry_run":false}`,
			Reason: "The agent wants to clean temporary files from the build folder."})
	})
}

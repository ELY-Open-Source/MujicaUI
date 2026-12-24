package icons

import "testing"

func TestIconsParse(t *testing.T) {
	if len(Names()) < 60 {
		t.Fatalf("got %d icons", len(Names()))
	}
	if _, ok := Get("check"); !ok {
		t.Fatal("check missing")
	}
	if _, ok := Get("nope"); ok {
		t.Fatal("unknown name found")
	}
}

func TestMustNamesTheMissingIcon(t *testing.T) {
	if check, _ := Get("check"); Must("check") != check {
		t.Error("Must gives another icon than Get")
	}
	defer func() {
		if got, want := recover(), "icons: no icon nope"; got != want {
			t.Errorf("panic %v, want %q", got, want)
		}
	}()
	Must("nope")
}

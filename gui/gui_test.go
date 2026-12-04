package gui

import "testing"

func TestCorner(t *testing.T) {
	for value, want := range map[Corner]bool{
		"top-left": true, "top-center": true, "top-right": true,
		"left": false, "right": false, "center": false, "": false,
	} {
		if value.Valid() != want {
			t.Errorf("Corner(%q).Valid(): want %v", value, want)
		}
	}
}

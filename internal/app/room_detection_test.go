package app

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"void_cascador/gui"
)

func scopeLine(name string) string {
	return "1.123 Sys [Error]: /Lotus/Levels/Zariman/" + name + "/Scope wanted a OctahedralMap"
}

func TestWatchRestoresScopeLayout(t *testing.T) {
	path := filepath.Join(t.TempDir(), "EE.log")
	lines := []string{"1 " + cascade + "map.lp", scopeLine("IntParkB"), scopeLine("IntPark"), scopeLine("IntParkC"), "CompleteHighLevelGrapInit"}
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\r\n")+"\r\n"), 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	var views []gui.View
	tr := testTracker(t)
	tr.out = io.Discard
	tr.publish = func(v gui.View) { views = append(views, v); cancel() }
	watch(ctx, path, &tr)
	want := gui.Layout{{Name: "Park B", Count: 4}, {Name: "Park", Count: 4}, {Name: "Park C", Count: 4}}
	if len(views) != 1 || views[0].Cards != want {
		t.Fatalf("restored: %v", views)
	}
}

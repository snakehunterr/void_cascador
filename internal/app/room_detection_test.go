package app

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"void_cascador/gui"
	"void_cascador/internal/geometry"
)

func TestOnlyLayoutFilenameDeterminesRooms(t *testing.T) {
	var out bytes.Buffer
	var views []gui.View
	tr := testTracker(t)
	tr.out = &out
	tr.publish = func(v gui.View) { views = append(views, v) }
	tr.line("1 " + cascade + testMap)
	if len(views) != 1 || views[0].State != gui.RoomsShown {
		t.Fatalf("expected immediate layout: %v", views)
	}
	tr.line("1 " + cascade + testMap)
	tr.line("2 " + cascade + "invalid.lp")
	for _, name := range []string{"IntParkB", "IntPark", "IntParkC"} {
		tr.line("Sys [Error]: /Lotus/Levels/Zariman/" + name + "/Scope wanted a OctahedralMap")
	}
	tr.line("HighLevelGraph setup 402 implicit bridges for zone 2 in 1s")
	tr.line("HighLevelGraph setup 164 implicit bridges for zone 6 in 1s")
	tr.line("HighLevelGraph setup 142 implicit bridges for zone 8 in 1s")
	tr.line("[IntParkBBackdrop] as backdrop for /Layer255/Layer2/CsgZone1")
	tr.line("CompleteHighLevelGrapInit")
	if len(views) != 2 || views[1].State != gui.Dismissing || tr.start != "" || tr.cards != (gui.Layout{}) || !strings.Contains(out.String(), "Cannot decode") {
		t.Fatalf("invalid layout: %v, %s", views, out.String())
	}
	tr.line("3 " + cascade + hydroMap)
	if len(views) != 3 || views[2].State != gui.RoomsShown || views[2].Cards[0].Name != "Park B" {
		t.Fatalf("recovery: %v", views)
	}
}

func TestWatchRestoresLayoutFromFilename(t *testing.T) {
	path := filepath.Join(t.TempDir(), "EE.log")
	lines := []string{"1 " + cascade + testMap, "2 " + ended, "3 " + cascade + hydroMap, "4 " + cleanse + "1,2,3)"}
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
	want := gui.Layout{{Name: "Park B", Count: 4}, {Name: "Hydroponics", Count: 3}, {Name: "School", Count: 4}}
	if len(views) != 1 || views[0].State != gui.FirstExolizerCleansed || views[0].Cards != want {
		t.Fatalf("restored: %v", views)
	}
}

func TestMapOutlivesCards(t *testing.T) {
	for _, end := range []string{completed, ended, cascade + "invalid.lp", batch + "other.lp"} {
		tr := testTracker(t)
		tr.out = io.Discard
		tr.publish = func(gui.View) {}
		var maps [][]geometry.Room
		tr.showMap = func(m []geometry.Room) { maps = append(maps, m) }
		tr.line("1 " + cascade + hydroMap)
		tr.line("2 " + cleanse + "1,2,3)")
		tr.line("3 " + cleanse + "2,3,4)")
		if tr.visible || len(maps) != 1 || len(maps[0]) != 3 || maps[0][1].Name != "Hydroponics" {
			t.Fatal(maps)
		}
		tr.line("4 " + end)
		if len(maps) != 2 || maps[1] != nil {
			t.Fatalf("stale map after %s", end)
		}
	}
}

func TestRestoreMapAfterCleanses(t *testing.T) {
	path := filepath.Join(t.TempDir(), "EE.log")
	lines := []string{"1 " + cascade + testMap, "2 " + ended, "3 " + cascade + hydroMap, "4 " + cleanse + "1,2,3)", "5 " + cleanse + "2,3,4)"}
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	tr := testTracker(t)
	tr.out = io.Discard
	tr.publish = func(gui.View) { t.Fatal("cards should be hidden") }
	var maps [][]geometry.Room
	tr.showMap = func(m []geometry.Room) { maps = append(maps, m); cancel() }
	watch(ctx, path, &tr)
	if len(maps) != 1 || len(maps[0]) != 3 || maps[0][0].Name != "Park B" {
		t.Fatal(maps)
	}
}

func TestFirstRoundDismissesMapOnce(t *testing.T) {
	const trigger = "8241.206 Phys [Warning]:     TeleportToElevatorScriptTrigger"
	for _, tt := range []struct{ name, marker string }{
		{"host", "7763.776 Script [Info]: ZarimanSurvivalMission.lua: Gave reward tier 1 at 273.43133544921875"},
		{"client", "8241.202 Script [Info]: ZarimanSurvivalMission.lua: Gave reward tier 1 at 0"},
		{"portal only", trigger},
	} {
		t.Run(tt.name, func(t *testing.T) {
			tr := testTracker(t)
			tr.out = io.Discard
			var views []gui.View
			tr.publish = func(v gui.View) { views = append(views, v) }
			var maps [][]geometry.Room
			tr.showMap = func(m []geometry.Room) { maps = append(maps, m) }

			tr.line(tt.marker)
			tr.line("1 " + cascade + testMap)
			tr.line("2 " + cleanse + "1,2,3)")
			tr.line("3 " + cleanse + "2,3,4)")
			tr.line("4 Script [Info]: ZarimanSurvivalMission.lua: Session locked")
			tr.line("5 Script [Info]: SurvivalReward.lua: RewardUtilities: Gave reward tier 1 at 0")
			tr.line("6 Script [Info]: ZarimanSurvivalMission.lua: Gave reward tier 10 at 0")
			if len(maps) != 1 || len(maps[0]) != 3 {
				t.Fatalf("map before first round: %v", maps)
			}
			tr.line(tt.marker)
			if len(maps) != 2 || maps[1] != nil || tr.start == "" || len(views) != 3 {
				t.Fatalf("after first round: maps=%v views=%v start=%q", maps, views, tr.start)
			}
			tr.line(trigger)
			tr.line(tt.marker)
			tr.line("7 " + ended)
			tr.line("8 " + cascade + hydroMap)
			if len(maps) != 3 || len(maps[2]) != 3 || maps[2][0].Name != "Park B" {
				t.Fatalf("next mission: %v", maps)
			}
		})
	}
}

func TestWatchDoesNotRestoreMapAfterPortal(t *testing.T) {
	path := filepath.Join(t.TempDir(), "EE.log")
	lines := []string{
		"1 " + cascade + testMap,
		"2 " + cleanse + "1,2,3)",
		"3 Phys [Warning]:     TeleportToElevatorScriptTrigger",
	}
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\r\n")+"\r\n"), 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	tr := testTracker(t)
	tr.out = io.Discard
	tr.showMap = func([]geometry.Room) { t.Fatal("unexpected map update during restoration") }
	var views []gui.View
	tr.publish = func(v gui.View) { views = append(views, v); cancel() }
	watch(ctx, path, &tr)
	if len(views) != 1 || views[0].State != gui.FirstExolizerCleansed {
		t.Fatalf("restored cards: %v", views)
	}
}

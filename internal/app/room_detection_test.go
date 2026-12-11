package app

import (
	"context"
	"encoding/csv"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"void_cascador/gui"
)

func scopeLine(name string) string {
	return "1.123 Sys [Error]: /Lotus/Levels/Zariman/" + name + "/Scope wanted a OctahedralMap"
}

func TestVerifiedLayouts(t *testing.T) {
	rooms, err := catalog()
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Open("testdata/verified-layouts.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	reader.FieldsPerRecord = 10
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 13 {
		t.Fatalf("expected 13 runs, got %d", len(rows))
	}
	for _, row := range rows {
		t.Run(row[0], func(t *testing.T) {
			var views []gui.View
			tr := tracker{rooms: rooms, out: io.Discard, publish: func(v gui.View) { views = append(views, v) }}
			tr.line(row[0] + " " + cascade + "map.lp")
			var want gui.Layout
			for i, scope := range row[1:4] {
				tr.line(scopeLine(scope))
				tr.line(scopeLine("ConCornerShort01"))
				tr.line(scopeLine(scope))
				count, err := strconv.Atoi(row[7+i])
				if err != nil {
					t.Fatal(err)
				}
				want[i] = gui.Card{Name: row[4+i], Count: count}
			}
			if len(views) != 0 {
				t.Fatal("published before graph initialization")
			}
			tr.line(graphInit)
			if len(views) != 1 || views[0].Cards != want {
				t.Fatalf("got %v, want %v", views, want)
			}
		})
	}
}

func TestPartialAndExcessScopes(t *testing.T) {
	rooms, err := catalog()
	if err != nil {
		t.Fatal(err)
	}
	tr := tracker{rooms: rooms, out: io.Discard, publish: func(gui.View) {}}
	tr.line("1 " + cascade + "one.lp")
	tr.line(scopeLine("IntSchool"))
	tr.line(scopeLine("IntMelicaLab"))
	tr.line("Using: /Layer255/Layer2/CsgZone0 [DuviriBackdrop] as backdrop for /Layer255/Layer6/CsgZone1")
	tr.line("A valid backdrop ID was specified: VoidPortalBackdrop however no such backdrop zone was found! Backdrop for zone: /Layer255/Layer2/CsgZone6 has been cleared")
	tr.line("HighLevelGraph setup 78 implicit bridges for zone 8")
	tr.line(graphInitAlt)
	want := gui.Layout{{Name: "School", Count: 4}, {Name: "No data"}, {Name: "Melica Lab", Count: 3}}
	if tr.cards != want {
		t.Fatalf("partial: %v", tr.cards)
	}
	tr.line("2 " + cascade + "two.lp")
	for _, scope := range []string{"IntPark", "IntParkB", "IntParkC", "IntShuttleBay"} {
		tr.line(scopeLine(scope))
	}
	tr.line("Using: /Layer255/Layer8/CsgZone7 [IntShuttleBayBackdrop] as backdrop for /Layer255/Layer6/CsgZone2")
	tr.line("Using: /Layer255/Layer6/CsgZone0 [IntParkBackdrop] as backdrop for /Layer255/Layer8/CsgZone1")
	tr.line(graphInit)
	want = gui.Layout{{Name: "No data"}, {Name: "Shuttle Bay", Count: 5}, {Name: "No data"}}
	if tr.cards != want {
		t.Fatalf("excess: %v", tr.cards)
	}
}

func TestWatchRestoresScopeLayout(t *testing.T) {
	rooms, err := catalog()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "EE.log")
	lines := []string{"1 " + cascade + "map.lp", scopeLine("IntParkB"), scopeLine("IntPark"), scopeLine("IntParkC"), graphInit}
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\r\n")+"\r\n"), 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	var views []gui.View
	tr := tracker{rooms: rooms, out: io.Discard, publish: func(v gui.View) { views = append(views, v); cancel() }}
	watch(ctx, path, &tr)
	want := gui.Layout{{Name: "Park B", Count: 4}, {Name: "Park", Count: 4}, {Name: "Park C", Count: 4}}
	if len(views) != 1 || views[0].Cards != want {
		t.Fatalf("restored: %v", views)
	}
}

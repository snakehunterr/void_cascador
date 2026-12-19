package scope

import (
	"encoding/csv"
	"os"
	"strconv"
	"testing"
)

func scopeLine(name string) string {
	return "1.123 Sys [Error]: /Lotus/Levels/Zariman/" + name + "/Scope wanted a OctahedralMap"
}

func TestVerifiedLayouts(t *testing.T) {
	p, err := New()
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
			p.Reset()
			for _, name := range row[1:4] {
				for _, line := range []string{scopeLine(name), scopeLine("ConCornerShort01"), scopeLine(name)} {
					if p.Feed(line) {
						t.Fatal("ready before graph initialization")
					}
				}
			}
			if !p.Feed(graphInit) {
				t.Fatal("not ready")
			}
			for i := range zones {
				got, _ := p.RoomAt(i)
				if got.Scope != row[1+i] || got.Name != row[4+i] || strconv.Itoa(got.Count) != row[7+i] {
					t.Fatalf("room %d: %+v", i, got)
				}
			}
		})
	}
}

func TestPartialAndExcessScopes(t *testing.T) {
	p, err := New()
	if err != nil {
		t.Fatal(err)
	}

	p.Feed(scopeLine("IntSchool"))
	p.Feed(scopeLine("IntMelicaLab"))
	p.Feed("Using: /Layer255/Layer2/CsgZone0 [DuviriBackdrop] as backdrop for /Layer255/Layer6/CsgZone1")
	p.Feed("A valid backdrop ID was specified: VoidPortalBackdrop however no such backdrop zone was found! Backdrop for zone: /Layer255/Layer2/CsgZone6 has been cleared")
	p.Feed("HighLevelGraph setup 78 implicit bridges for zone 8")
	if !p.Feed(graphInitAlt) {
		t.Fatal("not ready")
	}
	checkRooms(t, p, [3]string{"School", "", "Melica Lab"})
	p.Reset()
	for _, scope := range []string{"IntPark", "IntParkB", "IntParkC", "IntShuttleBay"} {
		p.Feed(scopeLine(scope))
	}
	p.Feed("Using: /Layer255/Layer8/CsgZone7 [IntShuttleBayBackdrop] as backdrop for /Layer255/Layer6/CsgZone2")
	p.Feed("Using: /Layer255/Layer6/CsgZone0 [IntParkBackdrop] as backdrop for /Layer255/Layer8/CsgZone1")
	p.Feed(graphInit)
	checkRooms(t, p, [3]string{"", "Shuttle Bay", ""})
}

func checkRooms(t *testing.T, p *scope, want [3]string) {
	t.Helper()
	for i, name := range want {
		if r, _ := p.RoomAt(i); r.Name != name {
			t.Fatalf("room %d: got %q want %q", i, r.Name, name)
		}
	}
}

func TestBridgeLayout(t *testing.T) {
	p, err := New()
	if err != nil {
		t.Fatal(err)
	}
	for i, line := range []string{"HighLevelGraph setup 142 implicit bridges for zone 8", "HighLevelGraph setup 402 implicit bridges for zone 2", "HighLevelGraph setup 164 implicit bridges for zone 6"} {
		if p.Feed(line) != (i == 2) {
			t.Fatalf("unexpected readiness at %d", i)
		}
	}
	checkRooms(t, p, [3]string{"Shuttle Bay", "Amphitheatre", "Living Quarters"})
}

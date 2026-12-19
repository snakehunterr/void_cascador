package geometry

import (
	"encoding/json"
	"math"
	"testing"

	"void_cascador/data"
	"void_cascador/internal/parsers/base64"
)

func TestEveryEntrance(t *testing.T) {
	var catalog []base64.Room
	if err := json.Unmarshal(data.RoomsJSON, &catalog); err != nil {
		t.Fatal(err)
	}
	var count int
	for _, info := range catalog {
		for i, key := range info.Doors {
			count++
			r := Orient(base64.Location{Room: info, Entry: i})
			entry := r.Find(In)
			if entry.Normal != (Point{0, 1}) || entry.Y <= 0 {
				t.Fatalf("%s %s: entry %v", info.Name, key, entry)
			}
			seen := map[Point]bool{}
			for _, d := range r.Doors {
				if seen[d.Point] {
					t.Errorf("overlap in %s at %v", r.Name, d.Point)
				}
				seen[d.Point] = true
				a, b := math.Abs(d.X)-r.Width/2+r.Radius, math.Abs(d.Y)-r.Height/2+r.Radius
				if math.Abs(math.Hypot(max(0, a), max(0, b))-r.Radius) > 1e-6 {
					t.Errorf("%s %s: off boundary %v", r.Name, key, d)
				}
			}
			if info.Name == "Amphitheatre" {
				if r.Width != 2*r.Radius || r.Height != r.Width {
					t.Fatalf("Amphitheatre must be round: %v", r)
				}
				undo := map[string]int{"S": 0, "N": 2, "W": 1, "E": 3}[key]
				x := math.Sqrt(3) * r.Radius / 2
				positions := map[string]Point{
					"S": {0, r.Radius}, "N": {0, -r.Radius},
					"W": {-x, -r.Radius / 2}, "E": {x, -r.Radius / 2},
				}
				for j, label := range info.Doors {
					got, want := r.Doors[j].Point.rotate(undo), positions[label]
					if math.Hypot(got.X-want.X, got.Y-want.Y) > 1e-6 {
						t.Errorf("entry %s, door %s: got %v, want %v", key, label, got, want)
					}
				}
			}
			if info.Name == "Lunaro Court" || info.Name == "Cargo Bay" {
				turns := map[string]int{"D": 0, "D1": 0, "D2": 0, "A": 2, "C": 1}[key]
				positions := map[string]Point{
					"D": {-47.6, 45}, "D1": {-50, 45}, "D2": {32, 45},
					"A": {0, -45}, "C": {68, 0},
				}
				for j, label := range info.Doors {
					want := positions[label].rotate(turns)
					if got := r.Doors[j].Point; math.Hypot(got.X-want.X, got.Y-want.Y) > 1e-6 {
						t.Errorf("entry %s, door %s: got %v, want %v", key, label, got, want)
					}
				}
			}
			if info.Name == "School" {
				undo := map[string]int{"D": 0, "A": 2, "B": 1}[key]
				width := r.Width
				if key == "B" {
					width = r.Height
				}
				for j, label := range info.Doors {
					p := r.Doors[j].Point.rotate(undo)
					want := map[string]float64{"B": 0, "D": .90, "A": .575}[label]
					if math.Abs(p.X/width+.5-want) > 1e-6 {
						t.Errorf("entry %s, door %s: unexpected position %v", key, label, p)
					}
				}
			}
			if info.Name == "Living Quarters" {
				if (r.Height > r.Width) != (key == "D2") {
					t.Errorf("unexpected orientation at %s", key)
				}
				for j, f := range []string{"1F", "2F", "2F", "1F"} {
					if r.Doors[j].Floor != f {
						t.Errorf("door %d: expected %s", j, f)
					}
				}
				turns := map[string]int{"D2": 0, "C1": 1, "B1": 3, "B2": 3}[key]
				positions := map[string]Point{
					"B1": {-51, -43.2}, "C1": {51, -43.2},
					"B2": {-51, 19}, "D2": {35.7, 72},
				}
				for j, label := range info.Doors {
					want := positions[label].rotate(turns)
					got := r.Doors[j].Point
					if math.Hypot(got.X-want.X, got.Y-want.Y) > 1e-6 {
						t.Errorf("entry %s, door %s: got %v, want %v", key, label, got, want)
					}
				}
			}
		}
	}
	if count != 51 {
		t.Errorf("got %d entrances", count)
	}
}

func TestAmphitheatreNorthSpawn(t *testing.T) {
	p, err := base64.New()
	if err != nil {
		t.Fatal(err)
	}
	layout, err := p.Parse("LHBU0oBU6BEpokQiMGjowMxgAkIgBAAAAhAA.lp")
	if err != nil {
		t.Fatal(err)
	}
	first := layout[0]
	if first.Name != "Amphitheatre" || layout[1].Name != "Hydroponics" ||
		first.Entry != 2 || first.Next == nil || first.Next.Door != 1 ||
		first.DeadEnd == nil || first.DeadEnd.Door != 3 {
		t.Fatalf("unexpected route: %+v", first)
	}
	for i, want := range []string{"W", "E", "N", "S"} {
		if got := first.Doors[i]; got != want {
			t.Errorf("door %d: got %s, want %s", i, got, want)
		}
	}
	r := Orient(first)
	for role, want := range map[Role]Point{
		In:      {0, r.Radius},
		DeadEnd: {0, -r.Radius},
		Through: {-math.Sqrt(3) * r.Radius / 2, r.Radius / 2},
		Closed:  {math.Sqrt(3) * r.Radius / 2, r.Radius / 2},
	} {
		got := r.Find(role).Point
		if math.Hypot(got.X-want.X, got.Y-want.Y) > 1e-6 {
			t.Errorf("role %d: got %v, want %v", role, got, want)
		}
	}
}

func TestRouteFromSpawn(t *testing.T) {
	p, err := base64.New()
	if err != nil {
		t.Fatal(err)
	}
	l, err := p.Parse("LHQkEAgVfCE0PmQiBiyc0AWcTcCIBBAAAQBCAA.lp")
	if err != nil {
		t.Fatal(err)
	}
	m := Route(l)
	if m[0].Find(Through).Normal.X != -1 || m[0].Find(DeadEnd).Normal.X != 1 || m[0].Find(Closed).Normal.Y != -1 {
		t.Fatal(m[0])
	}
	if m[1].Find(In).Floor != "2F" || m[1].Find(Through).Floor != "1F" || m[1].Find(Through).Normal.Y != 1 {
		t.Fatal(m[1])
	}
	if m[2].Find(DeadEnd).Normal.X != -1 {
		t.Fatal(m[2])
	}
}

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
			if info.Name == "Living Quarters" {
				if (r.Height > r.Width) != (key == "D2") {
					t.Errorf("unexpected orientation at %s", key)
				}
				for j, f := range []string{"1F", "2F", "2F", "1F"} {
					if r.Doors[j].Floor != f {
						t.Errorf("door %d: expected %s", j, f)
					}
				}
				if key == "D2" && (r.Doors[0].X <= 0 || r.Doors[1].X >= 0 || r.Doors[3].X >= 0 || r.Doors[1].Y != 19 || r.Doors[3].Y != -19) {
					t.Errorf("moved doors: %v", r.Doors)
				}
			}
		}
	}
	if count != 51 {
		t.Errorf("got %d entrances", count)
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

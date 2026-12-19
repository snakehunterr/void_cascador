package routemap

import (
	"image/color"
	"os"
	"strings"
	"testing"

	"void_cascador/internal/geometry"
	"void_cascador/internal/parsers/base64"
)

func TestVerifiedMaps(t *testing.T) {
	p, err := base64.New()
	if err != nil {
		t.Fatal(err)
	}
	fixtures, err := os.ReadFile("../../internal/parsers/base64/testdata/layouts.tsv")
	if err != nil {
		t.Fatal(err)
	}
	for i, line := range strings.Split(strings.TrimSpace(string(fixtures)), "\n") {
		name, _, _ := strings.Cut(line, "\t")
		l, err := p.Parse(name)
		if err != nil {
			t.Fatal(err)
		}
		rooms := geometry.Route(l)
		scale := []float64{.8, 1, 1.25, 1.5, 2}[i%5]
		img := Render(rooms, scale)
		if img.RGBAAt(0, 0).A != 0 {
			t.Errorf("%s: clipped corner", name)
		}
		background := img.RGBAAt(int(24*scale), int(12*scale))
		if background.A != 229 {
			t.Errorf("%s: unexpected background alpha %d", name, background.A)
		}
		bottom := Height(rooms) - 55
		for j, r := range rooms {
			for _, d := range r.Doors {
				x, y := Width/2+d.X, bottom-r.Height/2+d.Y
				at := func(distance float64) color.RGBA {
					return img.RGBAAt(int((x+distance*d.Normal.X)*scale), int((y+distance*d.Normal.Y)*scale))
				}
				want := map[geometry.Role]color.NRGBA{geometry.In: green, geometry.Through: green, geometry.DeadEnd: yellow, geometry.Closed: red}[d.Role]
				if j == 0 && d.Role == geometry.In {
					want = white
				}
				if at(0) != color.RGBA(want) {
					t.Errorf("%s: %s %v expected %v got %v", name, r.Name, d, want, at(0))
				}
				if d.Role == geometry.Closed && at(8) != background {
					t.Errorf("%s: extra branch at closed door %v", name, d)
				}
			}
			bottom -= r.Height + gap
		}
	}
}

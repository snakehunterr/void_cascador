package gui

import (
	"math"
	"testing"
)

func TestOverlayRoundedRim(t *testing.T) {
	for _, scale := range []float64{1, 1.25, 1.5, 2} {
		w, h := int(math.Round(360*scale)), int(math.Round(124*scale))
		pixels := make([]uint32, w*h)
		rim := drawPanel(pixels, w, h, scale, false)
		if pixels[0] != 0 {
			t.Fatalf("scale %g: corner is opaque", scale)
		}
		var partial bool
		for _, p := range rim {
			alpha := pixels[p.index] >> 24
			if alpha > 0 && alpha < 214 {
				partial = true
			}
			if p.stroke > p.outer || p.outer > 1 {
				t.Fatalf("scale %g: invalid coverage", scale)
			}
		}
		if !partial {
			t.Fatalf("scale %g: missing antialiased edge", scale)
		}
		left, right := h/2*w, h/2*w+w-1
		base := pixels[left]
		yellow := bgra(255, 214, 56, 255)
		drawRim(pixels, rim, 3.6, false)
		if pixels[left] != base || pixels[right] != yellow {
			t.Fatalf("scale %g: incorrect sweep", scale)
		}
		drawRim(pixels, rim, 1.8, false)
		if pixels[right] != base || pixels[left] != yellow {
			t.Fatalf("scale %g: incorrect half-turn", scale)
		}
		drawRim(pixels, rim, 0, true)
		if pixels[right] != yellow || pixels[left] != yellow {
			t.Fatalf("scale %g: incorrect exit rim", scale)
		}
	}
}

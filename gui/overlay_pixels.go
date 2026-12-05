package gui

import "math"

type rimPixel struct {
	index         int
	x, y          float64
	outer, stroke float64
}

func roundedDistance(x, y, halfWidth, halfHeight, radius float64) float64 {
	dx := math.Abs(x) - (halfWidth - radius)
	dy := math.Abs(y) - (halfHeight - radius)
	return math.Hypot(max(0, dx), max(0, dy)) + min(max(dx, dy), 0) - radius
}

func coverage(v float64) float64 { return max(0, min(1, v)) }

func bgra(r, g, b, a float64) uint32 {
	return uint32(b+.5) | uint32(g+.5)<<8 | uint32(r+.5)<<16 | uint32(a+.5)<<24
}

func (p rimPixel) color(amount float64) uint32 {
	yellow := p.stroke * amount
	base := (p.outer - yellow) * .84
	return bgra(10*base+255*yellow, 10*base+214*yellow, 10*base+56*yellow, 255*(base+yellow))
}

func drawPanel(pixels []uint32, width, height int, scale float64, dismissing bool) []rimPixel {
	var rim []rimPixel
	for row := 0; row < height; row++ {
		for col := 0; col < width; col++ {
			x, y := (float64(col)+.5)/scale, (float64(row)+.5)/scale
			d := roundedDistance(x-180, y-62, 180, 62, 14)
			outer := coverage(.5 - d*scale)
			stroke := outer - coverage(.5-(d+3)*scale)
			p := rimPixel{row*width + col, x - 180, y - 62, outer, stroke}
			pixels[p.index] = p.color(0)
			if stroke > 0 {
				rim = append(rim, p)
			}
			center := 62 + 118*math.Round((x-62)/118)
			card := roundedDistance(x-center, y-62, 56, 56, 9)
			fill := coverage(.5 - card*scale)
			if fill == 0 {
				continue
			}
			edge := .28 * (fill - coverage(.5-(card+1)*scale))
			base := .84 * (1 - fill)
			accentR, accentG, accentB := 122., 240., 227.
			if dismissing {
				accentR, accentG, accentB = 255, 214, 56
			}
			pixels[p.index] = bgra(10*base+23*(fill-edge)+accentR*edge,
				10*base+41*(fill-edge)+accentG*edge, 10*base+48*(fill-edge)+accentB*edge, 255*(fill+base))
		}
	}
	return rim
}

func drawRim(pixels []uint32, rim []rimPixel, elapsed float64, dismissing bool) {
	sin, cos := math.Sincos(elapsed * 2 * math.Pi / 3.6)
	span := .16 * (math.Ceil(math.Hypot(360, 124)) + 2)
	for _, p := range rim {
		amount := 1.
		if !dismissing {
			amount = coverage(.5+(p.x*cos+p.y*sin)/span) * coverage(elapsed/.25)
		}
		pixels[p.index] = p.color(amount)
	}
}

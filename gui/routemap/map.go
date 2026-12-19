package routemap

import (
	"image"
	"image/color"
	"math"
	"strings"

	"void_cascador/internal/geometry"
)

const Width = 222
const gap = 68

var (
	green  = color.NRGBA{74, 250, 161, 255}
	yellow = color.NRGBA{255, 201, 65, 255}
	red    = color.NRGBA{255, 83, 98, 255}
	white  = color.NRGBA{241, 249, 255, 255}
	border = color.NRGBA{166, 212, 222, 255}
)

func Height(rooms []geometry.Room) float64 {
	h := float64((len(rooms)-1)*gap + 94)
	for _, r := range rooms {
		h += r.Height
	}
	return h
}

func Render(rooms []geometry.Room, scale float64) *image.RGBA {
	h := Height(rooms)
	img := image.NewRGBA(image.Rect(0, 0, int(math.Round(Width*scale)), int(math.Round(h*scale))))
	c := canvas{img, scale, face(13 * scale), face(11 * scale)}
	defer c.title.Close()
	defer c.small.Close()
	const cx = Width / 2
	c.box(cx, h/2, Width, h, 16, 0, color.NRGBA{8, 16, 23, 229})
	c.box(cx, h/2, Width-2, h-2, 15, 1, color.NRGBA{128, 189, 203, 65})
	bottom := h - 55
	for i, r := range rooms {
		cy := bottom - r.Height/2
		if i == 0 {
			d := r.Find(geometry.In)
			x, y := cx+d.X, cy+d.Y
			c.label(x, bottom+37, "SPAWN", c.small, white)
			c.line(x, bottom+24, x, y+4, 3, white)
			c.chevron(x, y+3, 0, -1, white)
		}
		if i+1 < len(rooms) {
			c.connect(cy, r, rooms[i+1])
		}
		c.room(cx, cy, r, i == 0)
		bottom -= r.Height + gap
	}
	return img
}

func (c canvas) chevron(x, y, dx, dy float64, ink color.NRGBA) {
	for _, s := range []float64{-1, 1} {
		c.line(x, y, x-dx*6+dy*5*s, y-dy*6+dx*5*s, 3, ink)
	}
}

func (c canvas) connect(cy float64, r, next geometry.Room) {
	const cx = Width / 2
	d := r.Find(geometry.Through)
	x, y := cx+d.X, cy+d.Y
	nx, ny := d.Normal.X, d.Normal.Y
	entry := next.Find(geometry.In)
	tx := cx + entry.X
	top := cy - r.Height/2
	lane := top - gap/2
	end := top - gap - next.Height/2 + entry.Y + 3
	c.chevron(x+nx*15, y+ny*15, nx, ny, green)
	segment := func(a, b float64) {
		c.line(x, y, a, b, 3.5, green)
		x, y = a, b
	}
	if ny >= 0 {
		side := nx
		if ny > 0 {
			side = math.Copysign(1, d.X)
			segment(x, y+22)
		}
		segment(cx+side*94, y)
	}
	segment(x, lane)
	segment(tx, lane)
	segment(tx, end)
	c.chevron(tx, end, 0, -1, green)
}

func (c canvas) room(cx, cy float64, r geometry.Room, first bool) {
	c.box(cx, cy, r.Width, r.Height, r.Radius, 0, color.NRGBA{24, 48, 58, 250})
	c.box(cx, cy, r.Width, r.Height, r.Radius, 1.8, border)
	title := r.Name
	if len(title) > 10 || r.Width < 96 {
		title = strings.Replace(title, " ", "\n", 1)
	}
	c.label(cx, cy, title, c.title, white)
	for _, d := range r.Doors {
		x, y := cx+d.X, cy+d.Y
		nx, ny := d.Normal.X, d.Normal.Y
		ink := red
		switch d.Role {
		case geometry.In:
			ink = green
			if first {
				ink = white
			}
		case geometry.Through:
			ink = green
		case geometry.DeadEnd:
			ink = yellow
			a, b := x+nx*19, y+ny*19
			c.line(x, y, a, b, 3, ink)
			c.line(a-ny*5, b+nx*5, a+ny*5, b-nx*5, 3, ink)
		}
		if d.Floor != "" {
			labelInk := ink
			if d.Role == geometry.Closed {
				labelInk = border
			}
			c.label(x-13*nx, y-13*ny, d.Floor, c.small, labelInk)
		}
		cornerX, cornerY := r.Width/2-r.Radius, r.Height/2-r.Radius
		if r.Radius == r.Width/2 {
			angle := math.Atan2(d.Y, d.X)
			c.paint(x, y, 24, 24, ink, func(a, b float64) float64 {
				a += d.X
				b += d.Y
				arc := math.Remainder(math.Atan2(b, a)-angle, 2*math.Pi) * r.Radius
				return math.Hypot(max(math.Abs(arc)-6, 0), math.Hypot(a, b)-r.Radius) - 2.7
			})
		} else if math.Abs(d.X) >= cornerX && math.Abs(d.Y) >= cornerY {
			offset := math.Atan2(math.Abs(d.Y)-cornerY, math.Abs(d.X)-cornerX) * r.Radius
			c.paint(x, y, 24, 24, ink, func(a, b float64) float64 {
				u, v := math.Abs(d.X+a)-cornerX, math.Abs(d.Y+b)-cornerY
				along := math.Atan2(v, u) * r.Radius
				if u < 0 {
					along = math.Pi/2*r.Radius - u
				} else if v < 0 {
					along = v
				}
				depth := math.Hypot(max(0, u), max(0, v)) - r.Radius
				return math.Hypot(max(math.Abs(along-offset)-6, 0), depth) - 2.7
			})
		} else {
			c.line(x-ny*6, y+nx*6, x+ny*6, y-nx*6, 5.4, ink)
		}
	}
}

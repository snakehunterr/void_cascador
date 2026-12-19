package routemap

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"strings"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gomedium"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

type canvas struct {
	*image.RGBA
	scale        float64
	title, small font.Face
}

var typeface = sync.OnceValue(func() *opentype.Font {
	f, err := opentype.Parse(gomedium.TTF)
	if err != nil {
		panic(err)
	}
	return f
})

func face(size float64) font.Face {
	f, err := opentype.NewFace(typeface(), &opentype.FaceOptions{Size: size, DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		panic(err)
	}
	return f
}

func (c canvas) label(x, y float64, text string, f font.Face, ink color.NRGBA) {
	d := font.Drawer{Dst: c.RGBA, Src: image.NewUniform(ink), Face: f}
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		bounds, _ := font.BoundString(f, line)
		centerY := y + (float64(i)-float64(len(lines)-1)/2)*16
		d.Dot = fixed.Point26_6{X: fixed.Int26_6(x*c.scale*64) - (bounds.Min.X+bounds.Max.X)/2, Y: fixed.Int26_6(centerY*c.scale*64) - (bounds.Min.Y+bounds.Max.Y)/2}
		d.DrawString(line)
	}
}

func (c canvas) paint(x, y, w, h float64, ink color.NRGBA, distance func(float64, float64) float64) {
	s := c.scale
	area := image.Rect(int((x-w/2)*s)-1, int((y-h/2)*s)-1, int((x+w/2)*s)+2, int((y+h/2)*s)+2).Intersect(c.Bounds())
	mask := image.NewAlpha(area)
	for j := area.Min.Y; j < area.Max.Y; j++ {
		for i := area.Min.X; i < area.Max.X; i++ {
			d := distance((float64(i)+.5)/s-x, (float64(j)+.5)/s-y)
			mask.SetAlpha(i, j, color.Alpha{A: uint8(255*min(1, max(0, .5-d*s)) + .5)})
		}
	}
	draw.DrawMask(c.RGBA, area, image.NewUniform(ink), image.Point{}, mask, area.Min, draw.Over)
}

func (c canvas) box(x, y, w, h, r, stroke float64, ink color.NRGBA) {
	c.paint(x, y, w+stroke, h+stroke, ink, func(dx, dy float64) float64 {
		a, b := math.Abs(dx)-w/2+r, math.Abs(dy)-h/2+r
		d := math.Hypot(max(a, 0), max(b, 0)) + min(max(a, b), 0) - r
		if stroke > 0 {
			return math.Abs(d) - stroke/2
		}
		return d
	})
}

func (c canvas) line(x, y, x2, y2, width float64, ink color.NRGBA) {
	a, b := (x2-x)/2, (y2-y)/2
	length := a*a + b*b
	if length == 0 {
		return
	}
	c.paint(x+a, y+b, 2*math.Abs(a)+width, 2*math.Abs(b)+width, ink, func(dx, dy float64) float64 {
		t := min(1, max(-1, (dx*a+dy*b)/length))
		return math.Hypot(dx-t*a, dy-t*b) - width/2
	})
}

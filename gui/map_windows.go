package gui

import (
	"math"
	"os"

	"void_cascador/gui/routemap"
	"void_cascador/internal/geometry"
	"void_cascador/internal/logging"
)

func (u *windowsUI) setRoute(rooms []geometry.Room) {
	u.mu.Lock()
	u.pendingRoute = rooms
	u.mu.Unlock()
	win("PostMessageW", u.control, wmRoute, 0, 0)
}

func (u *windowsUI) refreshRoute() {
	if u.routeWindow == 0 {
		return
	}
	if !u.mapPref.enabled.Load() || len(u.route) == 0 {
		win("ShowWindow", u.routeWindow, 0)
		return
	}
	m := u.workArea
	scale := u.scale
	if proc := user32.NewProc("GetDpiForWindow"); proc.Find() == nil {
		if dpi, _, _ := proc.Call(u.routeWindow); dpi > 0 {
			scale = float64(dpi) / 96
		}
	}
	scale = math.Min(scale, float64(m.Bottom-m.Top)*.58/routemap.Height(u.route))
	scale = math.Min(scale, float64(m.Right-m.Left)/(routemap.Width+32))
	if scale <= 0 {
		return
	}
	img := routemap.Render(u.route, scale)
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	var f overlayFrame
	defer f.close()
	if !f.allocate(w, h) {
		win("ShowWindow", u.routeWindow, 0)
		logging.Error.Printf(os.Stderr, "Cannot allocate map overlay frame")
		return
	}
	for i := range f.pixels {
		p := img.Pix[i*4:]
		f.pixels[i] = uint32(p[2]) | uint32(p[1])<<8 | uint32(p[0])<<16 | uint32(p[3])<<24
	}
	margin := int(math.Round(16 * scale))
	if !f.present(u.routeWindow, int(m.Left)+margin, int(m.Bottom)-margin-h, w, h, 255) {
		win("ShowWindow", u.routeWindow, 0)
		logging.Error.Printf(os.Stderr, "Cannot render map overlay")
		return
	}
	win("ShowWindow", u.routeWindow, 8)
	if u.debug {
		logging.Debug.Printf(os.Stderr, "[map] display=%d scale=%.2f size=%dx%d", u.display, scale, w, h)
	}
}

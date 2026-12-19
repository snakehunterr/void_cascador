//go:build windows

package gui

import (
	"bytes"
	_ "embed"
	"fmt"
	"image"
	_ "image/png"
	"math"
	"os"
	"runtime"
	"sort"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"void_cascador/internal/geometry"
	"void_cascador/internal/logging"
)

//go:embed assets/icon.png
var windowsIcon []byte

var user32 = syscall.NewLazyDLL("user32.dll")
var gdi32 = syscall.NewLazyDLL("gdi32.dll")
var createDIBSection = gdi32.NewProc("CreateDIBSection")
var updateLayeredWindow = user32.NewProc("UpdateLayeredWindow")
var shell32 = syscall.NewLazyDLL("shell32.dll")
var kernel32 = syscall.NewLazyDLL("kernel32.dll")

func win(name string, args ...uintptr) uintptr {
	r, _, _ := user32.NewProc(name).Call(args...)
	return r
}
func gdi(name string, args ...uintptr) uintptr {
	r, _, _ := gdi32.NewProc(name).Call(args...)
	return r
}
func ptr[T any](v *T) uintptr  { return uintptr(unsafe.Pointer(v)) }
func wide(s string) *uint16    { p, _ := syscall.UTF16PtrFromString(s); return p }
func signed(n int) uintptr     { return uintptr(n) }
func rgb(r, g, b byte) uintptr { return uintptr(r) | uintptr(g)<<8 | uintptr(b)<<16 }

type rect struct{ Left, Top, Right, Bottom int32 }
type point struct{ X, Y int32 }
type message struct {
	Window  uintptr
	ID      uint32
	W, L    uintptr
	Time    uint32
	Point   point
	Private uint32
}
type windowClass struct {
	Size, Style                        uint32
	Proc                               uintptr
	ClassExtra, WindowExtra            int32
	Instance, Icon, Cursor, Background uintptr
	Menu, Name                         *uint16
	SmallIcon                          uintptr
}
type monitorInfo struct {
	Size          uint32
	Monitor, Work rect
	Flags         uint32
}
type notifyIcon struct {
	Size                uint32
	Window              uintptr
	ID, Flags, Callback uint32
	Icon                uintptr
	Tip                 [128]uint16
	State, StateMask    uint32
	Info                [256]uint16
	Version             uint32
	Title               [64]uint16
	InfoFlags           uint32
	GUID                [16]byte
	Balloon             uintptr
}
type iconInfo struct {
	IsIcon      int32
	X, Y        uint32
	Mask, Color uintptr
}
type bitmapHeader struct {
	Size                   uint32
	Width, Height          int32
	Planes, Bits           uint16
	Compression, ImageSize uint32
	XPels, YPels           int32
	Used, Important        uint32
}

type windowsUI struct {
	workArea                                             rect
	routeWindow                                          uintptr
	mapPref                                              *preference
	route, pendingRoute                                  []geometry.Room
	notifications                                        *preference
	popupMenu                                            uintptr
	window, control, instance, icon, fontName, fontCount uintptr
	activeIcon                                           uintptr
	trayView, pendingTray                                Tray
	frame                                                overlayFrame
	tray                                                 notifyIcon
	corner                                               Corner
	display                                              int
	debug                                                bool
	quit                                                 func()
	quitRequested, finished                              bool
	view                                                 View
	since                                                time.Time
	shownAt                                              time.Time
	monitor                                              rect
	scale                                                float64
	width, height                                        int
	mu                                                   sync.Mutex
	queue                                                []View
	taskbar                                              uint32
}

const (
	menuRoute         = 5
	wmRoute           = 0x8006
	menuNotifications = 4
	wmUpdate          = 0x8001
	wmTrayUpdate      = 0x8005
	wmLayout          = 0x8004
	wmDone            = 0x8002
	wmTray            = 0x8003
	timerID           = 1
)

var activeUI *windowsUI

func monitorRects(index int) (rect, rect) {
	var monitors []monitorInfo
	cb := syscall.NewCallback(func(handle, dc, r, l uintptr) uintptr {
		m := monitorInfo{Size: uint32(unsafe.Sizeof(monitorInfo{}))}
		if win("GetMonitorInfoW", handle, ptr(&m)) != 0 {
			monitors = append(monitors, m)
		}
		return 1
	})
	win("EnumDisplayMonitors", 0, 0, cb, 0)
	sort.SliceStable(monitors, func(i, j int) bool { return monitors[i].Flags&1 > monitors[j].Flags&1 })
	if len(monitors) == 0 {
		area := rect{0, 0, int32(win("GetSystemMetrics", 0)), int32(win("GetSystemMetrics", 1))}
		return area, area
	}
	if index < 1 || index > len(monitors) {
		logging.Warn.Printf(os.Stderr, "Display %d is unavailable. Using the primary display.", index)
		index = 1
	}
	return monitors[index-1].Monitor, monitors[index-1].Work
}

func (u *windowsUI) requestQuit() {
	if u.quitRequested {
		return
	}
	u.quitRequested = true
	logging.Info.Printf(os.Stdout, "Exit requested from the system tray.")
	u.quit()
}

func (u *windowsUI) addTray() {
	r, _, err := shell32.NewProc("Shell_NotifyIconW").Call(0, ptr(&u.tray))
	if r == 0 {
		logging.Warn.Printf(os.Stderr, "Cannot add tray icon: %v", err)
	}
}

func (u *windowsUI) notify(title, body string) {
	n := notifyIcon{Size: uint32(unsafe.Sizeof(notifyIcon{})), Window: u.control, ID: 1, Flags: 0x10, InfoFlags: 1}
	copy(n.Title[:len(n.Title)-1], syscall.StringToUTF16(title))
	copy(n.Info[:len(n.Info)-1], syscall.StringToUTF16(body))
	if ok, _, err := shell32.NewProc("Shell_NotifyIconW").Call(1, uintptr(unsafe.Pointer(&n))); ok == 0 {
		logging.Warn.Printf(os.Stderr, "Cannot display notification: %v", err)
	}
}

func (u *windowsUI) updateTray(v Tray) {
	if u.popupMenu != 0 && u.trayView.Tip != "" {
		win("ModifyMenuW", u.popupMenu, 2, 1, 2, ptr(wide(v.Tip)))
		switch {
		case v.Active && u.trayView.Active:
			win("ModifyMenuW", u.popupMenu, 3, 1, 3, ptr(wide(v.Remaining)))
		case v.Active:
			win("InsertMenuW", u.popupMenu, 1, 0x401, 3, ptr(wide(v.Remaining)))
		case u.trayView.Active:
			win("DeleteMenu", u.popupMenu, 3, 0)
		}
	}
	u.trayView = v
	u.tray.Icon = u.icon
	if v.Active {
		u.tray.Icon = u.activeIcon
	}
	clear(u.tray.Tip[:])
	copy(u.tray.Tip[:], syscall.StringToUTF16(v.Tip))
	if ok, _, err := shell32.NewProc("Shell_NotifyIconW").Call(1, ptr(&u.tray)); ok == 0 {
		logging.Warn.Printf(os.Stderr, "Cannot update tray icon: %v", err)
	}
}

func (u *windowsUI) popup() {
	menu := win("CreatePopupMenu")
	u.popupMenu = menu
	defer func() { u.popupMenu = 0; win("DestroyMenu", menu) }()
	if u.trayView.Tip != "" {
		win("AppendMenuW", menu, 1, 2, ptr(wide(u.trayView.Tip)))
		if u.trayView.Active {
			win("AppendMenuW", menu, 1, 3, ptr(wide(u.trayView.Remaining)))
		}
		win("AppendMenuW", menu, 0x800, 0, 0)
	}
	var flags uintptr
	if u.notifications.enabled.Load() {
		flags = 0x8
	}
	win("AppendMenuW", menu, flags, menuNotifications, ptr(wide("Уведомления о разломах")))
	flags = 0
	if u.mapPref.enabled.Load() {
		flags = 8
	}
	win("AppendMenuW", menu, flags, menuRoute, ptr(wide("Показывать карту")))
	win("AppendMenuW", menu, 0, 1, ptr(wide("Выход")))
	var p point
	win("GetCursorPos", ptr(&p))
	win("SetForegroundWindow", u.control)
	result := win("TrackPopupMenu", menu, 0x100|2, signed(int(p.X)), signed(int(p.Y)), 0, u.control, 0)
	win("PostMessageW", u.control, 0, 0, 0)
	switch result {
	case menuRoute:
		u.mapPref.toggle()
		u.refreshRoute()
	case menuNotifications:
		u.notifications.toggle()
	case 1:
		u.requestQuit()
	}
}

func windowProc(hwnd uintptr, msg uint32, w, l uintptr) uintptr {
	u := activeUI
	if u == nil {
		return win("DefWindowProcW", hwnd, uintptr(msg), w, l)
	}
	if msg == u.taskbar && msg != 0 {
		u.addTray()
		return 0
	}
	switch msg {
	case wmRoute:
		u.mu.Lock()
		u.route = u.pendingRoute
		u.mu.Unlock()
		u.refreshRoute()
		return 0
	case wmTrayUpdate:
		u.mu.Lock()
		v := u.pendingTray
		u.mu.Unlock()
		u.updateTray(v)
		return 0
	case wmUpdate:
		u.mu.Lock()
		q := u.queue
		u.queue = nil
		u.mu.Unlock()
		for _, v := range q {
			u.apply(v)
		}
		return 0
	case wmDone:
		u.finished = true
		if u.view.State == Hidden {
			win("PostQuitMessage", 0)
		}
		return 0
	case wmTray:
		if l == 0x202 || l == 0x205 || l == 0x203 {
			u.popup()
		}
		return 0
	case 0x10:
		u.requestQuit()
		return 0
	case 0x113:
		u.tick()
		return 0
	case 0x7e, 0x2e0:
		if hwnd == u.window || hwnd == u.routeWindow {
			win("PostMessageW", u.control, wmLayout, 0, 0)
		}
		return 0
	case wmLayout:
		u.relayout()
		u.refreshRoute()
		u.tick()
		return 0
	case 0x84:
		if hwnd == u.window || hwnd == u.routeWindow {
			return ^uintptr(0)
		}
	case 0x21:
		if hwnd == u.window || hwnd == u.routeWindow {
			return 3
		}
	case 0x14:
		if hwnd == u.window || hwnd == u.routeWindow {
			return 1
		}

	}
	return win("DefWindowProcW", hwnd, uintptr(msg), w, l)
}

func (u *windowsUI) relayout() {
	u.monitor, u.workArea = monitorRects(u.display)
	u.scale = 1
	if proc := user32.NewProc("GetDpiForWindow"); proc.Find() == nil {
		dpi, _, _ := proc.Call(u.window)
		if dpi > 0 {
			u.scale = float64(dpi) / 96
		}
	}
	u.frame.close()
	u.width = int(math.Round(360 * u.scale))
	u.height = int(math.Round(124 * u.scale))
	for _, f := range []uintptr{u.fontName, u.fontCount} {
		if f != 0 {
			gdi("DeleteObject", f)
		}
	}
	u.fontName = gdi("CreateFontW", signed(-int(13*u.scale)), 0, 0, 0, 600, 0, 0, 0, 1, 0, 0, 4, 0, ptr(wide("Segoe UI")))
	u.fontCount = gdi("CreateFontW", signed(-int(40*u.scale)), 0, 0, 0, 700, 0, 0, 0, 1, 0, 0, 4, 0, ptr(wide("Segoe UI")))
}

func (u *windowsUI) apply(v View) {
	if v.State > Dismissing {
		return
	}
	if v.State == Hidden {
		u.view = v
		win("ShowWindow", u.window, 0)
		win("KillTimer", u.control, timerID)
		return
	}
	if v.State == Dismissing && (u.view.State == Hidden || u.view.State == Dismissing) {
		return
	}
	now := time.Now()
	if v.State == RoomsShown || v.State == FirstExolizerCleansed {
		if u.view.State == Hidden || u.view.State == Dismissing {
			u.shownAt = now
		}
	}
	if v.State != u.view.State {
		u.since = now
	}
	u.view = v
	win("SetTimer", u.control, timerID, 16, 0)
	u.tick()
	if u.debug {
		logging.Debug.Printf(os.Stderr, "Overlay state=%d display=%d scale=%.2f", v.State, u.display, u.scale)
	}
}

func ease(x float64) float64 { x = math.Max(0, math.Min(1, x)); return x * x * (3 - 2*x) }

func (u *windowsUI) tick() {
	if u.view.State == Hidden {
		return
	}
	elapsed := time.Since(u.since).Seconds()
	offset := float64(-u.height-4) * (1 - ease(time.Since(u.shownAt).Seconds()/.42))
	alpha := 255.0
	if u.view.State == Dismissing {
		if elapsed >= 1.34 {
			u.apply(View{State: Hidden})
			if u.finished {
				win("PostQuitMessage", 0)
			}
			return
		}
		if elapsed < 1 {
			alpha = 255 * (.89 + .11*math.Cos(elapsed*4*math.Pi))
		} else {
			offset = -float64(u.height+4) * ease((elapsed-1)/.34)
		}
	}
	x := int(u.monitor.Right) - int(16*u.scale) - u.width
	if u.corner == TopLeft {
		x = int(u.monitor.Left) + int(16*u.scale)
	}
	if u.corner == TopCenter {
		x = int(u.monitor.Left) + (int(u.monitor.Right-u.monitor.Left)-u.width)/2
	}
	y := int(u.monitor.Top) + int(4*u.scale) + int(offset)
	if !u.present(x, y, byte(alpha), elapsed) {
		logging.Error.Printf(os.Stderr, "Cannot render layered overlay window")
		u.apply(View{State: Hidden})
		u.requestQuit()
		if u.finished {
			win("PostQuitMessage", 0)
		}
		return
	}
	win("ShowWindow", u.window, 8)

	if u.view.State == RoomsShown && time.Since(u.shownAt).Seconds() >= .42 {
		win("KillTimer", u.control, timerID)
	}
}

type overlayFrame struct {
	dc, bitmap, previous uintptr
	pixels               []uint32
	rim                  []rimPixel
	view                 View
}

func (f *overlayFrame) close() {
	if f.dc != 0 {
		gdi("SelectObject", f.dc, f.previous)
		gdi("DeleteDC", f.dc)
	}
	if f.bitmap != 0 {
		gdi("DeleteObject", f.bitmap)
	}
	*f = overlayFrame{}
}

func (f *overlayFrame) allocate(width, height int) bool {
	if f.dc == 0 {
		header := bitmapHeader{Size: 40, Width: int32(width), Height: -int32(height), Planes: 1, Bits: 32}
		var bits unsafe.Pointer
		f.bitmap, _, _ = createDIBSection.Call(0, uintptr(unsafe.Pointer(&header)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
		f.dc = gdi("CreateCompatibleDC", 0)
		if f.bitmap == 0 || f.dc == 0 {
			f.close()
			return false
		}
		f.previous = gdi("SelectObject", f.dc, f.bitmap)
		if f.previous == 0 {
			f.close()
			return false
		}
		f.pixels = unsafe.Slice((*uint32)(bits), width*height)
	}
	return true
}

func (u *windowsUI) prepareFrame() bool {
	f := &u.frame
	if !f.allocate(u.width, u.height) {
		return false
	}
	if f.view == u.view {
		return true
	}
	f.view = u.view
	dismissing := u.view.State == Dismissing
	f.rim = drawPanel(f.pixels, u.width, u.height, u.scale, dismissing)
	dc := f.dc
	s := func(n float64) int32 { return int32(math.Round(n * u.scale)) }
	r := func(x, y, w, h float64) rect { return rect{s(x), s(y), s(x + w), s(y + h)} }
	accent := rgb(122, 240, 227)
	if dismissing {
		accent = rgb(255, 214, 56)
	}
	for i, c := range u.view.Cards {
		x := float64(6 + i*118)
		gdi("SetBkMode", dc, 1)
		gdi("SetTextColor", dc, rgb(255, 255, 255))
		font := gdi("SelectObject", dc, u.fontName)
		nameBox := r(x+5, 10, 102, 45)
		win("DrawTextW", dc, ptr(wide(c.Name)), ^uintptr(0), ptr(&nameBox), 1|0x10|0x800)
		gdi("SelectObject", dc, u.fontCount)
		gdi("SetTextColor", dc, accent)
		count := "?"
		if c.Count > 0 {
			count = fmt.Sprint(c.Count)
		}
		countBox := r(x+3, 60, 106, 52)
		win("DrawTextW", dc, ptr(wide(count)), ^uintptr(0), ptr(&countBox), 1|4|0x20)
		gdi("SelectObject", dc, font)
		gdi("GdiFlush")
		for _, box := range []rect{nameBox, countBox} {
			for y := box.Top; y < box.Bottom; y++ {
				row := f.pixels[int(y)*u.width:]
				for x := box.Left; x < box.Right; x++ {
					row[x] |= 0xff000000
				}
			}
		}
	}
	return true
}

func (u *windowsUI) present(x, y int, opacity byte, elapsed float64) bool {
	if !u.prepareFrame() {
		return false
	}
	if u.view.State == FirstExolizerCleansed || u.view.State == Dismissing {
		drawRim(u.frame.pixels, u.frame.rim, elapsed, u.view.State == Dismissing)
	}
	return u.frame.present(u.window, x, y, u.width, u.height, opacity)
}

func (f *overlayFrame) present(window uintptr, x, y, width, height int, opacity byte) bool {
	dst, size, src := point{int32(x), int32(y)}, point{int32(width), int32(height)}, point{}
	blend := [4]byte{0, 0, opacity, 1}
	ok, _, _ := updateLayeredWindow.Call(window, 0, uintptr(unsafe.Pointer(&dst)), uintptr(unsafe.Pointer(&size)),
		f.dc, uintptr(unsafe.Pointer(&src)), 0, uintptr(unsafe.Pointer(&blend)), 2)
	return ok != 0
}

func loadIcon(active bool) uintptr {
	img, _, err := image.Decode(bytes.NewReader(windowsIcon))
	if err != nil {
		return win("LoadIconW", 0, 32512)
	}
	const size = 32
	header := bitmapHeader{Size: 40, Width: size, Height: -size, Planes: 1, Bits: 32}
	var bits unsafe.Pointer
	bitmap := gdi("CreateDIBSection", 0, ptr(&header), 0, ptr(&bits), 0, 0)
	if bitmap == 0 {
		return win("LoadIconW", 0, 32512)
	}
	defer gdi("DeleteObject", bitmap)
	pixels := unsafe.Slice((*byte)(bits), size*size*4)
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			r, g, b, a := img.At(img.Bounds().Min.X+x*img.Bounds().Dx()/size, img.Bounds().Min.Y+y*img.Bounds().Dy()/size).RGBA()
			if active {
				d := math.Abs(float64(x)-23) + math.Abs(float64(y)-23)
				if d <= 8 {
					r, g, b, a = 0x2222, 0x2222, 0x2222, 0xffff
					if d <= 6 {
						r, g, b = 0xffff, 0xd1d1, 0x3838
					}
				}
			}
			i := (y*size + x) * 4
			pixels[i] = byte(b >> 8)
			pixels[i+1] = byte(g >> 8)
			pixels[i+2] = byte(r >> 8)
			pixels[i+3] = byte(a >> 8)
		}
	}
	maskBits := make([]byte, size*size/8)
	mask := gdi("CreateBitmap", size, size, 1, 1, ptr(&maskBits[0]))
	defer gdi("DeleteObject", mask)
	info := iconInfo{IsIcon: 1, Mask: mask, Color: bitmap}
	return win("CreateIconIndirect", ptr(&info))
}

func Run(corner Corner, display int, debug bool, quit func(), watch Watch) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if p := user32.NewProc("SetProcessDpiAwarenessContext"); p.Find() == nil {
		p.Call(^uintptr(3))
	}
	instance, _, _ := kernel32.NewProc("GetModuleHandleW").Call(0)
	u := &windowsUI{mapPref: loadMapPreference(), notifications: loadNotificationPreference(), instance: instance, corner: corner, display: display, debug: debug, quit: quit}
	activeUI = u
	defer func() { activeUI = nil }()
	className := wide("VoidCascadorWindow")
	wc := windowClass{Size: uint32(unsafe.Sizeof(windowClass{})), Proc: syscall.NewCallback(windowProc), Instance: instance, Name: className}
	if win("RegisterClassExW", ptr(&wc)) == 0 {
		logging.Error.Printf(os.Stderr, "Cannot register overlay window")
		quit()
		return
	}
	defer win("UnregisterClassW", ptr(className), instance)
	u.control = win("CreateWindowExW", 0x80, ptr(className), ptr(wide("Void Cascador")), 0, 0, 0, 0, 0, 0, 0, instance, 0)
	u.window = win("CreateWindowExW", 0x80000|0x20|0x80|0x8000000|8, ptr(className), ptr(wide("Void Cascador Overlay")), 0x80000000, 0, 0, 360, 124, 0, 0, instance, 0)
	if u.control == 0 || u.window == 0 {
		if u.control != 0 {
			win("DestroyWindow", u.control)
		}
		if u.window != 0 {
			win("DestroyWindow", u.window)
		}
		logging.Error.Printf(os.Stderr, "Cannot create overlay windows")
		quit()
		return
	}
	u.routeWindow = win("CreateWindowExW", 0x80000|0x20|0x80|0x8000000|8, ptr(className), ptr(wide("Void Cascador Map")), 0x80000000, 0, 0, 1, 1, 0, 0, instance, 0)
	if u.routeWindow != 0 {
		defer win("DestroyWindow", u.routeWindow)
	} else {
		logging.Error.Printf(os.Stderr, "Cannot create map overlay")
	}
	defer win("DestroyWindow", u.control)
	defer win("DestroyWindow", u.window)
	defer u.frame.close()
	u.relayout()
	defer func() { gdi("DeleteObject", u.fontName); gdi("DeleteObject", u.fontCount) }()
	u.icon = loadIcon(false)
	u.activeIcon = loadIcon(true)
	defer win("DestroyIcon", u.activeIcon)
	defer win("DestroyIcon", u.icon)
	u.tray = notifyIcon{Size: uint32(unsafe.Sizeof(notifyIcon{})), Window: u.control, ID: 1, Flags: 1 | 2 | 4, Callback: wmTray, Icon: u.icon}
	copy(u.tray.Tip[:], syscall.StringToUTF16("Void Cascador"))
	u.taskbar = uint32(win("RegisterWindowMessageW", ptr(wide("TaskbarCreated"))))
	u.addTray()
	defer shell32.NewProc("Shell_NotifyIconW").Call(2, ptr(&u.tray))
	done := make(chan struct{})
	go func() {
		defer close(done)
		watch(func(v View) {
			u.mu.Lock()
			u.queue = append(u.queue, v)
			u.mu.Unlock()
			win("PostMessageW", u.control, wmUpdate, 0, 0)
		}, func(v Tray) {
			u.mu.Lock()
			u.pendingTray = v
			u.mu.Unlock()
			win("PostMessageW", u.control, wmTrayUpdate, 0, 0)
		}, u.notifications.filter(u.notify), u.setRoute)
		win("PostMessageW", u.control, wmDone, 0, 0)
	}()
	defer func() { quit(); <-done }()
	var msg message
	for {
		result := win("GetMessageW", ptr(&msg), 0, 0, 0)
		if result == 0 || int32(result) == -1 {
			break
		}
		win("TranslateMessage", ptr(&msg))
		win("DispatchMessageW", ptr(&msg))
	}
}

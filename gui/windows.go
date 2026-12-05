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

	"void_cascador/internal/logging"
)

//go:embed assets/icon.png
var windowsIcon []byte

var user32 = syscall.NewLazyDLL("user32.dll")
var gdi32 = syscall.NewLazyDLL("gdi32.dll")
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
type paintStruct struct {
	DC              uintptr
	Erase           int32
	Rect            rect
	Restore, Update int32
	Reserved        [32]byte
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
	window, control, instance, icon, fontName, fontCount uintptr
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
	wmUpdate = 0x8001
	wmDone   = 0x8002
	wmTray   = 0x8003
	timerID  = 1
)

var activeUI *windowsUI

func monitorRect(index int) rect {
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
		return rect{0, 0, int32(win("GetSystemMetrics", 0)), int32(win("GetSystemMetrics", 1))}
	}
	if index < 1 || index > len(monitors) {
		logging.Warn.Printf(os.Stderr, "Display %d is unavailable. Using the primary display.", index)
		index = 1
	}
	return monitors[index-1].Monitor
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

func (u *windowsUI) popup() {
	menu := win("CreatePopupMenu")
	defer win("DestroyMenu", menu)
	win("AppendMenuW", menu, 0, 1, ptr(wide("Выход")))
	var p point
	win("GetCursorPos", ptr(&p))
	win("SetForegroundWindow", u.control)
	result := win("TrackPopupMenu", menu, 0x100|2, signed(int(p.X)), signed(int(p.Y)), 0, u.control, 0)
	win("PostMessageW", u.control, 0, 0, 0)
	if result == 1 {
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
		u.relayout()
		u.tick()
		return 0
	case 0x84:
		if hwnd == u.window {
			return ^uintptr(0)
		}
	case 0x21:
		if hwnd == u.window {
			return 3
		}
	case 0x14:
		if hwnd == u.window {
			return 1
		}
	case 0xf:
		var p paintStruct
		dc := win("BeginPaint", hwnd, ptr(&p))
		if hwnd == u.window {
			u.paint(dc)
		}
		win("EndPaint", hwnd, ptr(&p))
		return 0
	}
	return win("DefWindowProcW", hwnd, uintptr(msg), w, l)
}

func (u *windowsUI) relayout() {
	u.monitor = monitorRect(u.display)
	u.scale = 1
	if proc := user32.NewProc("GetDpiForWindow"); proc.Find() == nil {
		dpi, _, _ := proc.Call(u.window)
		if dpi > 0 {
			u.scale = float64(dpi) / 96
		}
	}
	u.width = int(360 * u.scale)
	u.height = int(124 * u.scale)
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
	win("SetLayeredWindowAttributes", u.window, rgb(255, 0, 255), uintptr(alpha), 3)
	win("SetWindowPos", u.window, ^uintptr(0), signed(x), signed(y), uintptr(u.width), uintptr(u.height), 0x10|0x40)
	win("InvalidateRect", u.window, 0, 0)
	if u.view.State == RoomsShown && time.Since(u.shownAt).Seconds() >= .42 {
		win("KillTimer", u.control, timerID)
	}
}

func fill(dc uintptr, r rect, color uintptr) {
	brush := gdi("CreateSolidBrush", color)
	win("FillRect", dc, ptr(&r), brush)
	gdi("DeleteObject", brush)
}

func rounded(dc uintptr, r rect, radius int, color uintptr) {
	brush := gdi("CreateSolidBrush", color)
	oldBrush := gdi("SelectObject", dc, brush)
	pen := gdi("GetStockObject", 8)
	oldPen := gdi("SelectObject", dc, pen)
	gdi("RoundRect", dc, signed(int(r.Left)), signed(int(r.Top)), signed(int(r.Right)), signed(int(r.Bottom)), uintptr(radius*2), uintptr(radius*2))
	gdi("SelectObject", dc, oldPen)
	gdi("SelectObject", dc, oldBrush)
	gdi("DeleteObject", brush)
}

func (u *windowsUI) paint(target uintptr) {
	dc := gdi("CreateCompatibleDC", target)
	bitmap := gdi("CreateCompatibleBitmap", target, uintptr(u.width), uintptr(u.height))
	old := gdi("SelectObject", dc, bitmap)
	defer func() { gdi("SelectObject", dc, old); gdi("DeleteObject", bitmap); gdi("DeleteDC", dc) }()
	s := func(n float64) int32 { return int32(n * u.scale) }
	r := func(x, y, w, h float64) rect { return rect{s(x), s(y), s(x + w), s(y + h)} }
	fill(dc, r(0, 0, 360, 124), rgb(255, 0, 255))
	rounded(dc, r(0, 0, 360, 124), int(s(14)), rgb(10, 10, 10))
	yellow := rgb(255, 214, 56)
	accent := rgb(122, 240, 227)
	if u.view.State == Dismissing {
		accent = yellow
	}
	for i, c := range u.view.Cards {
		x := float64(6 + i*118)
		rounded(dc, r(x, 6, 112, 112), int(s(9)), accent)
		rounded(dc, r(x+1, 7, 110, 110), int(s(8)), rgb(23, 41, 48))
		gdi("SetBkMode", dc, 1)
		gdi("SetTextColor", dc, rgb(255, 255, 255))
		font := gdi("SelectObject", dc, u.fontName)
		box := r(x+5, 10, 102, 45)
		win("DrawTextW", dc, ptr(wide(c.Name)), ^uintptr(0), ptr(&box), 1|0x10|0x800)
		gdi("SelectObject", dc, u.fontCount)
		gdi("SetTextColor", dc, accent)
		count := "?"
		if c.Count > 0 {
			count = fmt.Sprint(c.Count)
		}
		box = r(x+3, 60, 106, 52)
		win("DrawTextW", dc, ptr(wide(count)), ^uintptr(0), ptr(&box), 1|4|0x20)
		gdi("SelectObject", dc, font)
	}
	if u.view.State == FirstExolizerCleansed || u.view.State == Dismissing {
		phase := time.Since(u.since).Seconds() / 3.6 * 2 * math.Pi
		for i := 0; i < 360; i++ {
			a := float64(i) * math.Pi / 180
			b := float64(i+1) * math.Pi / 180
			pointOn := func(angle float64) (float64, float64) {
				dx, dy := math.Cos(angle), math.Sin(angle)
				k := math.Min(164/math.Max(math.Abs(dx), 1e-9), 46/math.Max(math.Abs(dy), 1e-9))
				return 180 + dx*(k+12.5), 62 + dy*(k+12.5)
			}
			x, y := pointOn(a)
			xx, yy := pointOn(b)
			mix := 1.0
			if u.view.State == FirstExolizerCleansed {
				mix = math.Max(0, math.Min(1, .5+math.Cos(a-phase)*3))
			}
			col := rgb(byte(10+245*mix), byte(10+204*mix), byte(10+46*mix))
			pen := gdi("CreatePen", 0, uintptr(math.Max(1, 3*u.scale)), col)
			previous := gdi("SelectObject", dc, pen)
			gdi("MoveToEx", dc, signed(int(s(x))), signed(int(s(y))), 0)
			gdi("LineTo", dc, signed(int(s(xx))), signed(int(s(yy))))
			gdi("SelectObject", dc, previous)
			gdi("DeleteObject", pen)
		}
	}
	gdi("BitBlt", target, 0, 0, uintptr(u.width), uintptr(u.height), dc, 0, 0, 0xcc0020)
}

func loadIcon() uintptr {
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

func Run(corner Corner, display int, debug bool, quit func(), watch func(func(View))) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if p := user32.NewProc("SetProcessDpiAwarenessContext"); p.Find() == nil {
		p.Call(^uintptr(3))
	}
	instance, _, _ := kernel32.NewProc("GetModuleHandleW").Call(0)
	u := &windowsUI{instance: instance, corner: corner, display: display, debug: debug, quit: quit}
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
	defer win("DestroyWindow", u.control)
	defer win("DestroyWindow", u.window)
	u.relayout()
	defer func() { gdi("DeleteObject", u.fontName); gdi("DeleteObject", u.fontCount) }()
	u.icon = loadIcon()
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
		})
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

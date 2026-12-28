package main

import (
	"os"
	"path/filepath"
	"unsafe"

	"github.com/wailsapp/go-webview2/pkg/edge"
	"github.com/wailsapp/go-webview2/webviewloader"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// The program's own window on Windows, with WebView2, which is part of Windows 11 and comes with Edge on Windows 10.

var (
	user32          = windows.NewLazySystemDLL("user32.dll")
	registerClass   = user32.NewProc("RegisterClassExW")
	createWindow    = user32.NewProc("CreateWindowExW")
	destroyWindow   = user32.NewProc("DestroyWindow")
	defWindowProc   = user32.NewProc("DefWindowProcW")
	showWindowProc  = user32.NewProc("ShowWindow")
	setWindowPos    = user32.NewProc("SetWindowPos")
	getMessage      = user32.NewProc("GetMessageW")
	translate       = user32.NewProc("TranslateMessage")
	dispatch        = user32.NewProc("DispatchMessageW")
	postQuit        = user32.NewProc("PostQuitMessage")
	loadCursor      = user32.NewProc("LoadCursorW")
	systemParameter = user32.NewProc("SystemParametersInfoW")
	dpiForSystem    = user32.NewProc("GetDpiForSystem")
	dpiForWindow    = user32.NewProc("GetDpiForWindow")
	setForeground   = user32.NewProc("SetForegroundWindow")
	extractIcon     = windows.NewLazySystemDLL("shell32.dll").NewProc("ExtractIconExW")
	solidBrush      = windows.NewLazySystemDLL("gdi32.dll").NewProc("CreateSolidBrush")
	windowAttribute = windows.NewLazySystemDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")
)

const (
	wmMove       = 0x0003
	wmSize       = 0x0005
	wmSetFocus   = 0x0007
	wmClose      = 0x0010
	wmMoving     = 0x0216
	wmMinMax     = 0x0024
	wmDPIChanged = 0x02E0
	minimized    = 1
	overlapped   = 0x00CF0000 // with a title, a border and the usual buttons
	workArea     = 0x30
)

type windowClass struct {
	size, style                        uint32
	proc                               uintptr
	classExtra, windowExtra            int32
	instance, icon, cursor, background uintptr
	menu, name                         *uint16
	iconSmall                          uintptr
}
type rect struct{ left, top, right, bottom int32 }
type message struct {
	window         uintptr
	message        uint32
	wParam, lParam uintptr
	time           uint32
	x, y           int32
	private        uint32
}

func showWindow(url, home string, mayClose func() bool, browser func()) bool {
	if v, err := webviewloader.GetAvailableCoreWebView2BrowserVersionString(""); err != nil || v == "" {
		return false
	}
	dpiOf := func(w uintptr) int32 { // 96 is a scale of 100%
		if w != 0 && dpiForWindow.Find() == nil {
			d, _, _ := dpiForWindow.Call(w)
			return int32(d)
		}
		if dpiForSystem.Find() == nil {
			d, _, _ := dpiForSystem.Call()
			return int32(d)
		}
		return 96
	}
	dark := false
	if k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`, registry.QUERY_VALUE); err == nil {
		light, _, err := k.GetIntegerValue("AppsUseLightTheme")
		dark = err == nil && light == 0
		k.Close()
	}
	red, green, blue := uint8(0xf4), uint8(0xf6), uint8(0xf9) // --bg in the page
	if dark {
		red, green, blue = 0x12, 0x16, 0x1d
	}

	web, ready, done := edge.NewChromium(), false, false
	var win uintptr
	wide, high := int32(1280), int32(720) // the room on the main screen
	instead := func() {                   // the browser takes over
		showWindowProc.Call(win, 0)
		browser()
	}
	var class windowClass
	class.proc = windows.NewCallback(func(w, msg, wParam, lParam uintptr) uintptr {
		switch msg {
		case wmClose:
			if !ready || mayClose() {
				done = true
				showWindowProc.Call(w, 0)
				postQuit.Call(0)
				if !ready {
					os.Exit(0)
				}
			}
			return 0
		case wmMinMax: // MINMAXINFO: five pairs, the fourth is the smallest size
			p := *(**[10]int32)(unsafe.Pointer(&lParam))
			d := dpiOf(w)
			p[6], p[7] = min(1000*d/96, wide), min(640*d/96, high)
			return 0
		}
		if ready {
			switch msg {
			case wmSize:
				if wParam != minimized {
					web.Resize()
				}
			case wmMove, wmMoving:
				web.NotifyParentWindowPositionChanged()
			case wmSetFocus:
				web.Focus()
				return 0
			case wmDPIChanged: // moved to a screen with another scale
				r := *(**rect)(unsafe.Pointer(&lParam))
				if c := web.GetController().GetICoreWebView2Controller3(); c != nil {
					c.PutRasterizationScale(float64(wParam&0xffff) / 96)
				}
				const noZOrderOrActivate = 0x4 | 0x10
				setWindowPos.Call(w, 0, uintptr(r.left), uintptr(r.top), uintptr(r.right-r.left), uintptr(r.bottom-r.top), noZOrderOrActivate)
				return 0
			}
		}
		r, _, _ := defWindowProc.Call(w, msg, wParam, lParam)
		return r
	})
	var instance windows.Handle
	windows.GetModuleHandleEx(0, nil, &instance)
	title, _ := windows.UTF16PtrFromString(programName)
	class.size, class.instance, class.name = uint32(unsafe.Sizeof(class)), uintptr(instance), title
	class.cursor, _, _ = loadCursor.Call(0, 32512) // the arrow
	class.background, _, _ = solidBrush.Call(uintptr(red) | uintptr(green)<<8 | uintptr(blue)<<16)
	if exe, err := os.Executable(); err == nil {
		p, _ := windows.UTF16PtrFromString(exe)
		extractIcon.Call(uintptr(unsafe.Pointer(p)), 0, uintptr(unsafe.Pointer(&class.icon)), uintptr(unsafe.Pointer(&class.iconSmall)), 1)
	}
	if r, _, _ := registerClass.Call(uintptr(unsafe.Pointer(&class))); r == 0 {
		return false
	}
	// in the middle of the main screen
	area, d := rect{0, 0, 1280, 720}, dpiOf(0)
	systemParameter.Call(workArea, 0, uintptr(unsafe.Pointer(&area)), 0)
	wide, high = area.right-area.left, area.bottom-area.top
	width, height := min(1500*d/96, wide*95/100), min(900*d/96, high*95/100)
	win, _, _ = createWindow.Call(0, uintptr(unsafe.Pointer(title)), uintptr(unsafe.Pointer(title)), overlapped,
		uintptr(area.left+(wide-width)/2), uintptr(area.top+(high-height)/2), uintptr(width), uintptr(height), 0, 0, uintptr(instance), 0)
	if win == 0 {
		return false
	}
	if dark && windowAttribute.Find() == nil {
		on := int32(1)
		const darkTitle = 20
		windowAttribute.Call(win, darkTitle, uintptr(unsafe.Pointer(&on)), 4)
	}
	const normal = 1
	showWindowProc.Call(win, normal)
	setForeground.Call(win)

	web.DataPath = filepath.Join(home, "window")
	web.SetErrorCallback(func(error) { instead() })
	web.ProcessFailedCallback = func(_ *edge.ICoreWebView2, args *edge.ICoreWebView2ProcessFailedEventArgs) {
		if kind, err := args.GetProcessFailedKind(); err == nil && !done &&
			(kind == edge.COREWEBVIEW2_PROCESS_FAILED_KIND_BROWSER_PROCESS_EXITED || kind == edge.COREWEBVIEW2_PROCESS_FAILED_KIND_RENDER_PROCESS_EXITED) {
			instead()
		}
	}
	if !web.Embed(win) {
		destroyWindow.Call(win)
		return false
	}
	ready = true
	if s, err := web.GetSettings(); err == nil {
		s.PutIsStatusBarEnabled(false)
		s.PutAreDevToolsEnabled(false)
	}
	web.PutIsGeneralAutofillEnabled(false)
	web.PutIsPasswordAutosaveEnabled(false)
	web.SetBackgroundColour(red, green, blue, 255)
	web.Resize()
	web.Navigate(url)
	web.Focus()
	var m message
	for {
		if r, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0); int32(r) <= 0 {
			return true
		}
		translate.Call(uintptr(unsafe.Pointer(&m)))
		dispatch.Call(uintptr(unsafe.Pointer(&m)))
	}
}

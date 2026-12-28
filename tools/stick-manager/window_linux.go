package main

import (
	_ "embed"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"unsafe"

	"github.com/ebitengine/purego"
)

// The program's own window on Linux: GTK 3 with WebKitGTK, which most desktops have. They are loaded while the
// program runs, so that it also starts, in the browser, on a system without them.

//go:embed icon/icon.png
var iconPNG []byte

var gtk struct {
	win              uintptr // the window, once it is there
	setenv           func(string, string, int32) int32
	idleAdd          func(uintptr, uintptr) uint32
	connect          func(uintptr, string, uintptr, uintptr, uintptr, int32) uint64
	setPrgname       func(string)
	setAppName       func(string)
	free             func(uintptr)
	listFree         func(uintptr)
	unref            func(uintptr)
	init             func(uintptr, uintptr) int32
	main, quit       func()
	newWindow        func(int32) uintptr
	title            func(uintptr, string)
	size             func(uintptr, int32, int32)
	smallest         func(uintptr, int32, int32)
	icon             func(string, uintptr) int32
	add, transient   func(uintptr, uintptr)
	showAll, destroy func(uintptr)
	screenW, screenH func() int32
	chooser          func(string, uintptr, int32, string, uintptr) uintptr
	several          func(uintptr, int32)
	folder           func(uintptr, string) int32
	run              func(uintptr) int32
	names            func(uintptr) uintptr
	context          func() uintptr
	webView          func(uintptr) uintptr
	load             func(uintptr, string)
}

// gtkLoad finds the libraries. The names are those of the stable interfaces, the same on every system.
func gtkLoad() (err error) {
	defer func() {
		if r := recover(); r != nil { // a function is missing
			err = errors.New("the web view is too old")
		}
	}()
	open := func(names ...string) (h uintptr, err error) {
		for _, n := range names {
			if h, err = purego.Dlopen(n, purego.RTLD_NOW|purego.RTLD_GLOBAL); err == nil {
				return h, nil
			}
		}
		return 0, err
	}
	g, err := open("libgtk-3.so.0")
	if err != nil {
		return err
	}
	w, err := open("libwebkit2gtk-4.1.so.0", "libwebkit2gtk-4.0.so.37")
	if err != nil {
		return err
	}
	for name, f := range map[string]any{
		"g_setenv": &gtk.setenv, "g_idle_add": &gtk.idleAdd, "g_signal_connect_data": &gtk.connect, "g_set_prgname": &gtk.setPrgname, "g_set_application_name": &gtk.setAppName,
		"g_free": &gtk.free, "g_slist_free": &gtk.listFree, "g_object_unref": &gtk.unref,
		"gtk_init_check": &gtk.init, "gtk_main": &gtk.main, "gtk_main_quit": &gtk.quit, "gtk_window_new": &gtk.newWindow, "gtk_window_set_title": &gtk.title, "gtk_window_set_default_size": &gtk.size, "gtk_widget_set_size_request": &gtk.smallest,
		"gtk_window_set_default_icon_from_file": &gtk.icon, "gtk_container_add": &gtk.add, "gtk_widget_show_all": &gtk.showAll, "gtk_widget_destroy": &gtk.destroy,
		"gdk_screen_width": &gtk.screenW, "gdk_screen_height": &gtk.screenH,
		"gtk_file_chooser_native_new": &gtk.chooser, "gtk_file_chooser_set_select_multiple": &gtk.several, "gtk_file_chooser_set_current_folder": &gtk.folder,
		"gtk_native_dialog_run": &gtk.run, "gtk_native_dialog_set_transient_for": &gtk.transient, "gtk_file_chooser_get_filenames": &gtk.names,
	} {
		purego.RegisterLibFunc(f, g, name)
	}
	purego.RegisterLibFunc(&gtk.context, w, "webkit_web_context_new_ephemeral")
	purego.RegisterLibFunc(&gtk.webView, w, "webkit_web_view_new_with_context")
	purego.RegisterLibFunc(&gtk.load, w, "webkit_web_view_load_uri")
	return nil
}

func showWindow(url, home string, mayClose func() bool, _ func()) bool {
	if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" || gtkLoad() != nil {
		return false
	}
	gtk.setenv("WEBKIT_DISABLE_DMABUF_RENDERER", "1", 0) // with it, some NVIDIA drivers show an empty window
	gtk.setPrgname(shortName)                            // ties the window to the entry in the applications menu
	gtk.setAppName(programName)
	if gtk.init(0, 0) == 0 {
		return false
	}
	icon := filepath.Join(home, "icon.png")
	if os.WriteFile(icon, iconPNG, 0o600) == nil {
		gtk.icon(icon, 0)
	}
	win := gtk.newWindow(0)
	gtk.title(win, programName)
	gtk.size(win, min(1500, gtk.screenW()*9/10), min(900, gtk.screenH()*85/100))
	gtk.smallest(win, min(1000, gtk.screenW()*9/10), min(620, gtk.screenH()*85/100))
	view, closed := gtk.webView(gtk.context()), false // ephemeral: WebKit keeps nothing on the disk
	gtk.add(win, view)
	gtk.connect(win, "delete-event", purego.NewCallback(func(_, _, _ uintptr) uintptr {
		if mayClose() {
			closed = true
			gtk.quit()
		}
		return 1 // GTK leaves the window alone
	}), 0, 0, 0)
	gtk.connect(view, "web-process-terminated", purego.NewCallback(func(_, _, _ uintptr) uintptr {
		gtk.quit() // the browser takes over
		return 0
	}), 0, 0, 0)
	gtk.load(view, url)
	gtk.showAll(win)
	gtk.win = win
	gtkUp.Store(true)
	gtk.main()
	gtkUp.Store(false)
	if !closed {
		gtk.destroy(win)
	}
	return closed
}

var gtkUp atomic.Bool
var gtkCalls = make(chan func(), 1)
var gtkCall = purego.NewCallback(func(uintptr) uintptr { (<-gtkCalls)(); return 0 })

// windowBrowse shows the desktop's folder window in front of our own.
func windowBrowse(title, button, start string, several bool) ([]string, bool) {
	if !gtkUp.Load() {
		return nil, false
	}
	done := make(chan []string, 1)
	gtkCalls <- func() {
		const selectFolder, accept = 2, -3
		out := []string{}
		d := gtk.chooser(title, gtk.win, selectFolder, button, 0)
		if several {
			gtk.several(d, 1)
		}
		gtk.folder(d, start)
		if gtk.run(d) == accept {
			l := gtk.names(d)
			for n := l; n != 0; {
				node := *(**[2]uintptr)(unsafe.Pointer(&n))
				out = append(out, cString(node[0]))
				gtk.free(node[0])
				n = node[1]
			}
			gtk.listFree(l)
		}
		gtk.unref(d)
		done <- out
	}
	gtk.idleAdd(gtkCall, 0)
	return <-done, true
}

func cString(p uintptr) string {
	var b strings.Builder
	for q := *(**byte)(unsafe.Pointer(&p)); q != nil && *q != 0; q = (*byte)(unsafe.Add(unsafe.Pointer(q), 1)) {
		b.WriteByte(*q)
	}
	return b.String()
}

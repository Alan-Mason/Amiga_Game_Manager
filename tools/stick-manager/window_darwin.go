package main

import (
	"structs"
	"sync/atomic"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

// The program's own window on a Mac, with WKWebView, which is part of macOS.

type nsPoint struct {
	_    structs.HostLayout
	X, Y float64
}
type nsRect struct {
	_            structs.HostLayout
	Origin, Size nsPoint
}

func sel(s string) objc.SEL     { return objc.RegisterName(s) }
func class(s string) objc.ID    { return objc.ID(objc.GetClass(s)) }
func nsString(s string) objc.ID { return class("NSString").Send(sel("stringWithUTF8String:"), s) }

func showWindow(url, _ string, mayClose func() bool, _ func()) bool {
	for _, f := range []string{"Cocoa", "WebKit"} {
		if _, err := purego.Dlopen("/System/Library/Frameworks/"+f+".framework/"+f, purego.RTLD_GLOBAL|purego.RTLD_LAZY); err != nil {
			return false
		}
	}
	class("NSAutoreleasePool").Send(sel("new"))
	app := class("NSApplication").Send(sel("sharedApplication"))
	const regular = 0 // an app with an icon in the Dock and a menu
	app.Send(sel("setActivationPolicy:"), regular)

	var win, web objc.ID
	object := objc.GetClass("NSObject")
	c, err := objc.RegisterClass("CompanionDelegate", object, nil, nil, []objc.MethodDef{
		{Cmd: sel("applicationDidFinishLaunching:"), Fn: func(objc.ID, objc.SEL, objc.ID) {
			win.Send(sel("makeKeyAndOrderFront:"), objc.ID(0))
			app.Send(sel("activateIgnoringOtherApps:"), true)
		}},
		{Cmd: sel("applicationShouldTerminate:"), Fn: func(objc.ID, objc.SEL, objc.ID) uint {
			if mayClose() {
				return 1
			}
			win.Send(sel("makeKeyAndOrderFront:"), objc.ID(0)) // the page says why not
			return 0
		}},
		{Cmd: sel("applicationShouldHandleReopen:hasVisibleWindows:"), Fn: func(objc.ID, objc.SEL, objc.ID, bool) bool {
			win.Send(sel("makeKeyAndOrderFront:"), objc.ID(0))
			return true
		}},
		{Cmd: sel("windowShouldClose:"), Fn: func(_ objc.ID, _ objc.SEL, _ objc.ID) bool {
			app.Send(sel("terminate:"), objc.ID(0)) // closing the window ends the program
			return false
		}},
		{Cmd: sel("webViewWebContentProcessDidTerminate:"), Fn: func(objc.ID, objc.SEL, objc.ID) {
			web.Send(sel("reload"))
		}},
		{Cmd: sel("runCall:"), Fn: func(objc.ID, objc.SEL, objc.ID) { (<-macCalls)() }},
	})
	if err != nil {
		return false
	}
	delegate := objc.ID(c).Send(sel("new"))
	app.Send(sel("setDelegate:"), delegate)

	// The menu. Without the Edit menu, Command+C and Command+V would do nothing.
	bar := class("NSMenu").Send(sel("new"))
	menu := func(title string) func(string, string, string) objc.ID {
		m := class("NSMenu").Send(sel("alloc")).Send(sel("initWithTitle:"), nsString(title))
		top := class("NSMenuItem").Send(sel("new"))
		top.Send(sel("setSubmenu:"), m)
		bar.Send(sel("addItem:"), top)
		return func(title, action, key string) objc.ID {
			if title == "" {
				m.Send(sel("addItem:"), class("NSMenuItem").Send(sel("separatorItem")))
				return m
			}
			return m.Send(sel("addItemWithTitle:action:keyEquivalent:"), nsString(title), sel(action), nsString(key))
		}
	}
	add := menu(programName)
	add("About "+programName, "orderFrontStandardAboutPanel:", "")
	add("", "", "")
	add("Hide "+programName, "hide:", "h")
	const optionCommand = 1<<19 | 1<<20
	add("Hide Others", "hideOtherApplications:", "h").Send(sel("setKeyEquivalentModifierMask:"), optionCommand)
	add("Show All", "unhideAllApplications:", "")
	add("", "", "")
	add("Quit "+programName, "terminate:", "q")
	add = menu("Edit")
	add("Undo", "undo:", "z")
	add("Redo", "redo:", "Z")
	add("", "", "")
	add("Cut", "cut:", "x")
	add("Copy", "copy:", "c")
	add("Paste", "paste:", "v")
	add("Select All", "selectAll:", "a")
	add = menu("Window")
	add("Close", "performClose:", "w")
	add("Minimize", "performMiniaturize:", "m")
	add("Zoom", "performZoom:", "")
	add("Enter Full Screen", "toggleFullScreen:", "f").Send(sel("setKeyEquivalentModifierMask:"), 1<<18|1<<20) // Control+Command+F
	app.Send(sel("setMainMenu:"), bar)

	size := nsRect{Size: nsPoint{X: 1500, Y: 900}}
	if screen := class("NSScreen").Send(sel("mainScreen")); screen != 0 {
		v := objc.Send[nsRect](screen, sel("visibleFrame"))
		size.Size.X, size.Size.Y = min(1500, v.Size.X*0.95), min(900, v.Size.Y*0.92)
	}
	const titleCloseMinimizeResize, buffered = 1 | 2 | 4 | 8, 2
	win = class("NSWindow").Send(sel("alloc")).Send(sel("initWithContentRect:styleMask:backing:defer:"), size, titleCloseMinimizeResize, buffered, false)
	if win == 0 {
		return false
	}
	win.Send(sel("setReleasedWhenClosed:"), false)
	win.Send(sel("setTitle:"), nsString(programName))
	win.Send(sel("setContentMinSize:"), nsPoint{X: 1000, Y: 620})
	const fullScreen = 1 << 7
	win.Send(sel("setCollectionBehavior:"), fullScreen)
	win.Send(sel("setDelegate:"), delegate)
	settings := class("WKWebViewConfiguration").Send(sel("new"))
	settings.Send(sel("setWebsiteDataStore:"), class("WKWebsiteDataStore").Send(sel("nonPersistentDataStore"))) // keep nothing on the disk
	web = class("WKWebView").Send(sel("alloc")).Send(sel("initWithFrame:configuration:"), size, settings)
	if web == 0 {
		return false
	}
	web.Send(sel("setNavigationDelegate:"), delegate)
	win.Send(sel("setContentView:"), web)
	win.Send(sel("center"))
	web.Send(sel("loadRequest:"), class("NSURLRequest").Send(sel("requestWithURL:"), class("NSURL").Send(sel("URLWithString:"), nsString(url))))
	macDelegate.Store(uintptr(delegate))
	app.Send(sel("run"))
	return true
}

var (
	macDelegate atomic.Uintptr // once the window is there
	macCalls    = make(chan func(), 1)
)

// windowBrowse shows the Mac's folder window in front of our own.
func windowBrowse(title, button, start string, several bool) ([]string, bool) {
	delegate := objc.ID(macDelegate.Load())
	if delegate == 0 {
		return nil, false
	}
	done := make(chan []string, 1)
	macCalls <- func() { // on the first thread, as the Mac wants it
		out := []string{}
		panel := class("NSOpenPanel").Send(sel("openPanel"))
		panel.Send(sel("setCanChooseDirectories:"), true)
		panel.Send(sel("setCanChooseFiles:"), false)
		panel.Send(sel("setAllowsMultipleSelection:"), several)
		panel.Send(sel("setMessage:"), nsString(title))
		panel.Send(sel("setPrompt:"), nsString(button))
		if start != "" {
			panel.Send(sel("setDirectoryURL:"), class("NSURL").Send(sel("fileURLWithPath:"), nsString(start)))
		}
		const ok = 1
		if objc.Send[int](panel, sel("runModal")) == ok {
			urls := panel.Send(sel("URLs"))
			for i := range objc.Send[int](urls, sel("count")) {
				out = append(out, objc.Send[string](urls.Send(sel("objectAtIndex:"), i).Send(sel("path")), sel("UTF8String")))
			}
		}
		done <- out
	}
	delegate.Send(sel("performSelectorOnMainThread:withObject:waitUntilDone:"), sel("runCall:"), objc.ID(0), false)
	return <-done, true
}

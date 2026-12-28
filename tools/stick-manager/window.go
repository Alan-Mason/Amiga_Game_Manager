package main

// showWindow (window_linux.go, window_darwin.go, window_windows.go) shows the page in a window of the program's own,
// with the web view that the system has, and returns true when the window is closed. It returns false if that can't
// be done. Where it can't return any more, it calls browser instead, which never returns.
const (
	programName = "Amiga Game Manager Companion"
	shortName   = "amiga-game-manager-companion"
)

package main

import (
	"os"
	"time"
)

const inUse = "The stick is still in use, so it was not ejected. Close other programs and windows that show files on it, and try again."

// ejectStick makes the stick safe to take out. Nothing is forced: when another program uses the stick, it stays as it is.
func (a *App) ejectStick() error {
	a.mu.Lock()
	stick := a.set.Stick
	err := a.idle()
	switch {
	case err != nil:
	case a.progress.Running:
		err = bad{"Wait until the scan is done."}
	case stick == "" || !isDir(stick):
		err = bad{"The stick isn't there. Put it in, or choose it again."}
	}
	if err != nil {
		a.mu.Unlock()
		return err
	}
	a.endQuiet()
	a.ejecting = true
	a.mu.Unlock()

	os.Chdir(os.TempDir()) // the folder window of Windows can leave the program in a folder on the stick, which keeps it in use
	if drive := stickDrive(stick); drive == "" {
		err = bad{"This isn't a USB stick, so it can't be ejected here."}
	} else {
		err = eject(drive)
	}
	if err != nil {
		a.mu.Lock()
		a.ejecting = false
		a.mu.Unlock()
		return err
	}
	a.afterWork(stick, func() { a.ejecting = false })
	return nil
}

// tryFor repeats f until it works or the time is up. A stick is often in use for a moment, by a virus scanner for example.
func tryFor(d time.Duration, f func() error) error {
	for end := time.Now().Add(d); ; time.Sleep(500 * time.Millisecond) {
		if err := f(); err == nil || time.Now().After(end) {
			return err
		}
	}
}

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
	a.afterWork(stick, func() { a.ejecting, a.seen = false, "" })
	return nil
}

// watchStick looks every two seconds if the chosen stick was put in or taken out.
func (a *App) watchStick() {
	a.mu.Lock()
	a.seen = stickNow(a.set.Stick)
	a.mu.Unlock()
	for range time.Tick(2 * time.Second) {
		a.lookAtStick()
	}
}

// stickNow says which disk is at the stick's folder now, or "" when there is none. The folder alone isn't enough: while a
// Mac or Linux gets a stick ready, its folder is there already, but still empty and on the computer's own disk.
func stickNow(stick string) string {
	if stick == "" || !isDir(stick) {
		return ""
	}
	return stick + " " + diskID(stick)
}

// lookAtStick reads the stick again when it came or went since the last look.
func (a *App) lookAtStick() {
	a.mu.Lock()
	busy, stick, seen, games, list := a.working() || a.progress.Running || a.progress.Quiet, a.set.Stick, a.seen, a.games, a.list
	a.mu.Unlock()
	if busy { // that work reads the stick itself; look again after it
		return
	}
	now := stickNow(stick)
	if now == seen {
		return
	}
	games, there, bare := withStick(games, stick, a.names(stick))
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.working() || a.progress.Running || a.progress.Quiet || a.list != list || a.set.Stick != stick {
		return // something else changed the list meanwhile: look again
	}
	addDetails(games, a.index)
	a.games, a.stick, a.noCover = games, there, bare
	a.list++
	a.seen = now
}

// ejectWait: longer makes people wait for the answer that the stick is in use, shorter gives that answer too easily.
const ejectWait = 2 * time.Second

// tryFor repeats f until it works or the time is up. A stick is often in use for a moment, by a virus scanner for example.
func tryFor(d time.Duration, f func() error) error {
	for end := time.Now().Add(d); ; time.Sleep(250 * time.Millisecond) {
		if err := f(); err == nil || time.Now().After(end) {
			return err
		}
	}
}

package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Prepares a new, formatted stick: the newest Amiga Game Manager, and Retro Games' WHDLoad package. The package comes straight
// from Retro Games, because it isn't ours to share: never put it in this program or the repository.
// Nothing on the stick is replaced, and nothing is formatted.

const packageVersion = "1.0.0" // a newer package has another address and checksum: https://retrogames.biz/support/thea1200/whdload/

var ( // variables for the tests
	packageURL = "https://dl.retrogames.biz/software/THEA1200-WHDLoad-package-1.0.0.zip"
	packageSum = "130a6072a50eb6227064c555e56db44033414f727738fcd454bb4a64033c2af3"
	stickOf    = stickDrive
	formatOf   = stickFormat
)

var onlyText = []string{readMe, "FIRST INSTALL.txt"} // Amiga Game Manager works without these

const (
	packageMark = "THEA1200/whdboot/WHDLoad" // the last file of the package to be written
	readMe      = "READ ME.txt"
	startDisk   = "Amiga Game Manager.adf" // the last file of all: with it the stick counts as ready
)

// ownWorkbench: Workbench mode, which can be set for power-on, starts thea1200_system.* from the stick. Someone may have their own there: the
// THEA1200 itself makes a .uae and a .vhd, others have an .hdf. The start disk and its .cfg are enough for Media Access, so then ours stay
// away. From 0.27, Amiga Game Manager leaves such files alone, see own_workbench in launcher.c.
var systemFiles = []string{"thea1200_system.hdf", "thea1200_system.uae"} // ours

const leavesWorkbench = "0.27"

func ownWorkbench(stick string) bool {
	there := func(n string) bool { _, err := os.Lstat(filepath.Join(stick, n)); return err == nil }
	says := func(n, text string) bool {
		b, _ := os.ReadFile(filepath.Join(stick, n))
		return bytes.Contains(b, []byte(text))
	}
	hdf, uae := systemFiles[0], systemFiles[1]
	if there("thea1200_system.vhd") {
		return true
	}
	if i, err := os.Lstat(filepath.Join(stick, hdf)); err == nil { // every version of ours has 2 MB and this program on it
		return i.Size() != 2<<20 || !says(hdf, "LauncherStart")
	}
	return there(uae) && !says(uae, "Starts the game launcher")
}

func hasPackage(stick string) bool {
	_, err := os.Stat(filepath.Join(stick, filepath.FromSlash(packageMark)))
	return err == nil && isDir(filepath.Join(stick, "THEA1200", "Kickstarts"))
}

// canPrepare: it is a stick, not a folder on it or on the computer, and Amiga Game Manager isn't on it.
func canPrepare(stick string) bool {
	d := stickOf(stick)
	return d != "" && inside(d, stick) && !hasLauncher(stick)
}

// emptyStick doesn't count what Windows and Macs put on every stick.
func emptyStick(stick string) bool {
	l, err := os.ReadDir(stick)
	for _, e := range l {
		if n := e.Name(); n != "System Volume Information" && !strings.HasPrefix(n, ".") && !strings.HasPrefix(n, "$") {
			return false
		}
	}
	return err == nil
}

// wrongFormat: formats that the THEA1200 is known not to take. An unknown one is not refused.
func wrongFormat(f string) bool {
	f = strings.ToLower(f)
	for _, w := range []string{"ntfs", "ext2", "ext3", "ext4", "btrfs", "xfs", "f2fs", "apfs", "hfs", "mac os extended"} {
		if strings.Contains(f, w) {
			return true
		}
	}
	return false
}

// prepareStick returns the version of Amiga Game Manager that it put on the stick.
func (a *App) prepareStick() (string, error) {
	a.mu.Lock()
	r, stick := a.latest, a.set.Stick
	err := a.idle()
	switch {
	case err != nil:
	case a.progress.Running:
		err = bad{"Wait until the scan is done."}
	case stick == "" || !isDir(stick):
		err = bad{"The stick isn't there. Put it in, or choose it again."}
	case hasLauncher(stick):
		err = bad{"Amiga Game Manager is on this stick already, so nothing was changed."}
	case !canPrepare(stick):
		err = bad{"This isn't a USB stick, or it's a folder on one, so it can't be prepared. Choose the stick itself."}
	}
	if err != nil {
		a.mu.Unlock()
		return "", err
	}
	a.endQuiet()
	a.preparing = true
	a.mu.Unlock()
	defer a.afterWork(stick, func() { a.preparing = false })

	if f := formatOf(stick); wrongFormat(f) {
		return "", bad{"This stick is formatted as " + f + ", but the THEA1200 needs exFAT or FAT32. Format it first. That erases everything on it, so copy what you want to keep."}
	}
	if r == nil { // the look for new versions is off, or didn't work
		if r, err = latestRelease(); err != nil {
			return "", bad{"The newest version could not be found, so nothing was changed. Check your internet connection and try again. (" + err.Error() + ")"}
		}
	}
	if r.sum == "" {
		return "", bad{"The newest version can't be checked now, so nothing was changed. Try again later."}
	}
	var files []newFile
	var dirs []string
	if !hasPackage(stick) {
		b, err := getAll(packageURL, 64<<20)
		if err == nil {
			files, dirs, err = unpack(b, packageSum)
		}
		if err != nil {
			return "", bad{"Retro Games' WHDLoad package could not be downloaded, so nothing was changed. There may be a newer one. Try again later, or unzip it to the stick yourself from https://retrogames.biz/support/thea1200/whdload/ and then prepare the stick again. (" + err.Error() + ")"}
		}
		if files = toEnd(files, packageMark); files == nil {
			return "", bad{"Retro Games' WHDLoad package isn't complete, so nothing was changed."}
		}
	}
	b, err := r.zip()
	if err != nil {
		return "", bad{"Amiga Game Manager could not be downloaded, so nothing was changed: " + err.Error()}
	}
	ours, d, err := unpack(b, r.sum)
	if err != nil {
		return "", bad{"The download of Amiga Game Manager isn't right, so nothing was changed: " + err.Error()}
	}
	if ours = toEnd(ours, startDisk); ours == nil {
		return "", bad{"The download of Amiga Game Manager isn't complete, so nothing was changed."}
	}
	own := ownWorkbench(stick)
	number, _, _ := strings.Cut(r.stick, "-") // 0.27-test has it too
	if own && newer(leavesWorkbench, number) {
		return "", bad{"This stick has its own Workbench, which needs Amiga Game Manager " + leavesWorkbench + " or later. Nothing was changed."}
	}
	for _, f := range ours {
		if own && slices.Contains(systemFiles, f.name) {
			continue
		}
		// someone's own text with that name stays, and so does our own starter from another version, which works the same
		if (slices.Contains(onlyText, f.name) || slices.Contains(systemFiles, f.name)) && inTheWay(stick, []newFile{f}, nil) != "" {
			continue
		}
		files = append(files, f)
	}
	dirs = append(dirs, d...)

	if n := inTheWay(stick, files, dirs); n != "" {
		return "", bad{"This stick already has something else called " + n + ". Nothing was changed. Use an empty stick, or move that away first."}
	}
	var need int64
	for _, f := range files {
		need += (int64(len(f.body)) + 65535) / 65536 * 65536 // files take whole blocks
	}
	if free, ok := freeBytes(stick); ok && need > free {
		return "", bad{fmt.Sprintf("Not enough room: this needs %d MB and the stick has %d MB free. Nothing was changed.", need/1e6+1, free/1e6)}
	}
	started := false
	for _, d := range dirs {
		if err = os.MkdirAll(filepath.Join(stick, filepath.FromSlash(d)), 0o755); err != nil {
			break
		}
	}
	if err == nil {
		started, err = putUpdate(stick, files)
	}
	if err != nil {
		s := "The stick was not prepared. A file "
		if started {
			s = "The stick is only partly prepared. Nothing that was on it is changed. Prepare it again before you use it. A file "
		}
		return "", bad{s + copyError(err)}
	}
	return r.stick, nil
}

// unpack checks a zip and gives everything in it. dirs has the folders, because some are empty.
func unpack(b []byte, sum string) (files []newFile, dirs []string, err error) {
	if s := sha256.Sum256(b); !strings.EqualFold(hex.EncodeToString(s[:]), sum) {
		return nil, nil, errors.New("its checksum is different")
	}
	z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		return nil, nil, err
	}
	for _, f := range z.File {
		if !filepath.IsLocal(filepath.FromSlash(f.Name)) || strings.Contains(f.Name, `\`) {
			return nil, nil, errors.New("a strange file name: " + f.Name)
		}
		if f.FileInfo().IsDir() {
			dirs = append(dirs, strings.TrimSuffix(f.Name, "/"))
			continue
		}
		in, err := f.Open()
		if err != nil {
			return nil, nil, err
		}
		body, err := io.ReadAll(io.LimitReader(in, 64<<20)) // also compares the zip's own checksum
		in.Close()
		if err != nil {
			return nil, nil, err
		}
		files = append(files, newFile{f.Name, body})
	}
	return files, dirs, nil
}

// toEnd moves a file to the end of the list, or gives nil if it isn't there.
func toEnd(files []newFile, name string) []newFile {
	for i, f := range files {
		if f.name == name {
			return append(append(append([]newFile{}, files[:i]...), files[i+1:]...), f)
		}
	}
	return nil
}

// inTheWay gives the first thing on the stick that would have to be replaced. The same file is fine: an earlier try may have stopped halfway.
func inTheWay(stick string, files []newFile, dirs []string) string {
	for _, d := range dirs {
		if i, err := os.Stat(filepath.Join(stick, filepath.FromSlash(d))); err == nil && !i.IsDir() {
			return d
		}
	}
	for _, f := range files {
		p := filepath.Join(stick, filepath.FromSlash(f.name))
		i, err := os.Lstat(p)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil || !i.Mode().IsRegular() || i.Size() != int64(len(f.body)) {
			return f.name
		}
		if b, err := os.ReadFile(p); err != nil || !bytes.Equal(b, f.body) {
			return f.name
		}
	}
	return ""
}

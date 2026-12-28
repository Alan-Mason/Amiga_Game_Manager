# Amiga Game Manager Companion

Scans folders for WHDLoad (`.lha`) and floppy (`.adf`, `.zip`) games, filters them by what their names say, and copies the chosen ones to the USB stick of Amiga Game Manager. For Windows and macOS. How to use it is in [`READ ME.txt`](READ%20ME.txt).

One Go program without other libraries. It serves its page (`ui/index.html`) to this computer only, on a random port and with a random key.

- `names.go`: what file names mean. `diskPart` and `pretty` follow `disk_part` and `pretty` in the launcher, so change them together.
- `scan.go`: finds the games and groups their disks as the launcher does (`add_disk`, `complete_sets`).
- `covers.go`: covers and details from the LaunchBox Games Database. `Get covers and details.cs` had the same matching, but is no longer on the stick.
- `details.go`: types, pictures and descriptions for the list, and the list remembered from last time.
- `browse_*.go`: the folder window of Windows and macOS.
- `copy.go`: copies to the stick, never replacing a file.

```sh
go test .
RCODESIGN=/path/to/rcodesign ./build.sh   # needs apple-codesign (cargo), nsis and genisoimage; makes everything in out/
```

- `setup.nsi`: the Windows installer, for the current user only.
- `icon/`: the logo. `icon/make.sh` makes the icon files from the two drawings (the small one for 32 pixels and below).

The Mac app gets an ad hoc signature, not Apple's, so macOS asks before it opens it the first time.

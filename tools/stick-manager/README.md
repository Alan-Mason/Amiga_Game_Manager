# Amiga Game Manager Companion

Choose Amiga games from the folders on your computer and copy them to the USB stick for [Amiga Game Manager](../../README.md) on the THEA1200, with their covers, screenshots and descriptions. For Windows, Mac and Linux.

You don't need it to play: you can also copy games to the stick by hand.

![The Companion with a list of games, filters on the left and the cover, pictures and description of Lionheart on the right](../../docs/companion.jpg)

**[Download for Windows (.exe)](https://github.com/Alan-Mason/Amiga_Game_Manager/releases/latest/download/Amiga-Game-Manager-Companion-Windows.exe)** · **[Download for Mac (.dmg)](https://github.com/Alan-Mason/Amiga_Game_Manager/releases/latest/download/Amiga-Game-Manager-Companion-Mac.dmg)** · **[Download for Linux (.tar.gz)](https://github.com/Alan-Mason/Amiga_Game_Manager/releases/latest/download/Amiga-Game-Manager-Companion-Linux.tar.gz)** · **[Report a problem](https://github.com/Alan-Mason/Amiga_Game_Manager/issues)**

> **Test version.** Tried on Windows. The Mac version has worked for a few people, on a Mac mini with an M2 for example. The Linux version is new: it has been tried on test systems with Ubuntu and Debian, and one person has opened it with their own USB stick. Linux on ARM hasn't been tried. **Prepare this stick**, **Eject stick** and **Remove from stick** work with real sticks on Windows, but have only been tried with test disks on Mac and Linux.

## Features

- Finds WHDLoad games (`.lha`) and floppy games (`.adf`, or `.zip` with the `.adf` inside) in your folders and the folders inside them.
- Copies the games you tick to the right folder on the stick, with all their disks.
- Adds a cover, release date, type and description for each copied game. **Get covers** does the same for games that were on the stick already.
- Shows pictures and a description before you choose, from the LaunchBox Games Database.
- Filters by type of game, AGA or older Amigas, CD32, CDTV, NTSC, language, year, number of disks and Kickstart. They go by what the file names say, and the types come from LaunchBox.
- Hides what you may not want, such as NTSC versions, games with missing disks, bad copies, demos and data disks.
- **One version of each game** leaves out duplicates, and floppy games that you also have as WHDLoad.
- Shows what is on the stick already, how much space is free and which games have no cover.
- Remembers your folders and games, so the list is there when you start it again.
- **Careful with your files:** your game folders are only read, and copying never replaces or deletes anything on the stick. Only **Update stick** replaces files (the program's own), and only **Remove from stick** deletes games. Both ask first.
- From version 0.15: removes games from the stick, with their covers, screenshots and descriptions. It shows a list and asks first, and says which games are in none of your folders. Your saved games stay, unless you choose otherwise.
- From version 0.15: marks WHDLoad files that are only an installer, without the game in it, and leaves them out of **Tick all**.
- From version 0.15: **Prepare this stick** makes an empty, formatted stick ready for the THEA1200. It puts the newest Amiga Game Manager on it, and the WHDLoad package from Retro Games' website. It never formats a stick or replaces a file.
- From version 0.15: **Eject stick** makes the stick safe to take out, on Windows, Mac and Linux.
- From version 0.14: says when there is a newer Companion, with a button to download it, and when the stick has an older Amiga Game Manager. **Update stick** then puts the new one on it and keeps your games, covers, saves, favourites and settings.

![After copying: 7 files copied, with covers, screenshots and details for 7 games](../../docs/companion-copied.jpg)

*Made with version 0.15 and example files. The covers and game pictures belong to their owners and are only here to show how the program looks.*

## Install it

The program isn't signed, so Windows and macOS may warn about it.

- **Windows:** download and run the [Windows installer](https://github.com/Alan-Mason/Amiga_Game_Manager/releases/latest/download/Amiga-Game-Manager-Companion-Windows.exe), then start it from the Start menu. If Windows says it protected your PC and you're happy to go on, choose **More info**, then **Run anyway**.
- **Mac** (macOS 13 or later): open the [Mac download](https://github.com/Alan-Mason/Amiga_Game_Manager/releases/latest/download/Amiga-Game-Manager-Companion-Mac.dmg), drag the program to Applications and start it there. The first time, open **System Settings > Privacy & Security** and choose **Open Anyway**. When macOS asks if the program may use files on a removable volume, choose **Allow**: that is your USB stick.
- **Linux** (64-bit PC or ARM): get the [Linux download](https://github.com/Alan-Mason/Amiga_Game_Manager/releases/latest/download/Amiga-Game-Manager-Companion-Linux.tar.gz). Unpack it, open a terminal in the unpacked folder and run `./install.sh`. It installs for you only, without root. Then start the program from your applications menu. `uninstall.sh` removes it.

Microsoft Defender blocked one of our earlier test builds (0.10). We believe that was a false alarm, but Microsoft hasn't confirmed it. If Defender blocks or removes the program, leave Defender on, don't force it, and [tell us](https://github.com/Alan-Mason/Amiga_Game_Manager/issues) what it said and which version you have.

## Mac testers wanted

The Mac version has only been tried on a few Macs. If you have one, please try it and [open an issue](https://github.com/Alan-Mason/Amiga_Game_Manager/issues/new) that says:

- which Mac and macOS version you have
- whether the program opened, and what macOS said
- whether it found your games, copied them to the stick and got their covers

It helps to hear that it works, too.

## Use it

1. Put a stick in your computer that is formatted as exFAT or FAT32. The [first installation guide](../../INSTALL.md) says how.
2. Click **Choose stick** and pick the stick. If it's a new one, click **Prepare this stick**.
3. Click **Add folder** and pick the folders with your games.
4. Click **Get game types and pictures** if you want them in the list. The first time this downloads about 110 MB.
5. Tick the games you want, and click **Copy to stick**.
6. To remove games, open the tab **On your stick**, tick them and click **Remove from stick**.
7. Click **Eject stick** before you take it out, and wait until it says that you can.

The program uses the internet for covers, types, pictures and descriptions, and to ask GitHub for the newest version when it starts. Untick **Look for new versions** on the left to turn that off.

From version 0.13 it has a window of its own, before that it opened in your browser. It still does that on a system without a web view, such as some Linux desktops. To get the window there, install WebKitGTK (`libwebkit2gtk-4.1-0` on Ubuntu, Debian and Mint, `webkit2gtk4.1` on Fedora).

More tips are in [`READ ME.txt`](READ%20ME.txt).

## For developers

One Go program. It serves its page (`ui/index.html`) to this computer only, on a random port and with a random key.

- `names.go`: what file names mean. `diskPart` and `pretty` follow `disk_part` and `pretty` in the launcher, so change them together.
- `scan.go`: finds the games and groups their disks as the launcher does (`add_disk`, `complete_sets`).
- `covers.go`: covers, screenshots and details from the LaunchBox Games Database. `Get covers and details.cs` on the stick has the same matching, so change them together.
- `details.go`: types, pictures and descriptions for the list, and the list remembered from last time.
- `window_*.go`: the program's own window, with the web view that the system has: WebView2, WKWebView or WebKitGTK. No C compiler is needed, thanks to [go-webview2](https://github.com/wailsapp/go-webview2) and [purego](https://github.com/ebitengine/purego). Without a web view, the page opens in the browser.
- `browse_*.go`: the folder window of Windows, macOS and Linux, else one in the page.
- `linux/`: installs and removes the program on Linux.
- `copy.go`: copies to the stick, never replacing a file.
- `remove.go`: removes games from the stick. It first lists what would go, and deletes only that, after a yes.
- `eject*.go`: ejects the stick, with Windows itself, `diskutil` on a Mac and `udisksctl` on Linux. It never forces it.
- `prepare.go`: puts Amiga Game Manager and Retro Games' WHDLoad package on a new stick. The package is downloaded from Retro Games and never kept here. Its version, address and checksum are at the top of the file: change them when there is a newer one, also in `ui/index.html`.
- `update.go`: looks for new versions and updates the program on the stick. It reads the numbers from `VERSION` and `tools/stick-manager/VERSION` at the tag of the newest release, so merge before you publish. It compares the zip with the checksum that GitHub gives.
- `test/window.py`: opens the real window, copies and closes it. `.github/workflows/companion.yml` runs it on Windows, Macs and Linux for every pull request.
- `setup.nsi`: the Windows installer, for the current user only.
- `icon/`: the logo. `icon/make.sh` makes the icon files from the two drawings (the small one for 32 pixels and below).

```sh
go test .
RCODESIGN=/path/to/rcodesign ./build.sh   # needs apple-codesign (cargo), nsis and genisoimage; makes everything in out/
```

The Mac app gets an ad hoc signature, not Apple's, so macOS asks before it opens it the first time.

## Licence

Copyright (C) 2026 Alan-Mason. Free software under the [GNU GPL version 3](LICENSE.txt), with no warranty. This is an unofficial project, not connected to Amiga Corporation, Retro Games Ltd or LaunchBox. Amiga, A1200 and THEA1200 are trademarks of their owners.

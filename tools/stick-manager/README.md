# Amiga Game Manager Companion

Choose Amiga games from the folders on your computer and copy them to the USB stick for [Amiga Game Manager](../../README.md) on the THEA1200, with their covers and descriptions. For Windows and Mac.

You don't need it to play: you can also copy games to the stick by hand.

![The Companion with a list of games, filters on the left and the cover, pictures and description of Pinball Dreams on the right](../../docs/companion.jpg)

**[Download for Windows (.exe)](https://github.com/Alan-Mason/Amiga_Game_Manager/releases/latest/download/Amiga-Game-Manager-Companion-Windows.exe)** · **[Download for Mac (.dmg)](https://github.com/Alan-Mason/Amiga_Game_Manager/releases/latest/download/Amiga-Game-Manager-Companion-Mac.dmg)** · **[Report a problem](https://github.com/Alan-Mason/Amiga_Game_Manager/issues)**

> **Test version.** Tried on Windows. The Mac version has not been tried on a real Mac yet.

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
- **Careful with your files:** your game folders are only read, and nothing on the stick is replaced or deleted.

![After copying: 37 files copied, with covers and details for 36 games](../../docs/companion-copied.jpg)

*Made with version 0.11 and example files. The covers and game pictures belong to their owners and are only here to show how the program looks.*

## Install it

The program isn't signed, so Windows and macOS may warn about it.

- **Windows:** download and run the [Windows installer](https://github.com/Alan-Mason/Amiga_Game_Manager/releases/latest/download/Amiga-Game-Manager-Companion-Windows.exe), then start it from the Start menu. If Windows says it protected your PC and you're happy to go on, choose **More info**, then **Run anyway**.
- **Mac** (macOS 13 or later): open the [Mac download](https://github.com/Alan-Mason/Amiga_Game_Manager/releases/latest/download/Amiga-Game-Manager-Companion-Mac.dmg), drag the program to Applications and start it there. The first time, open **System Settings > Privacy & Security** and choose **Open Anyway**.

Microsoft Defender blocked one of our earlier test builds (0.10). We believe that was a false alarm, but Microsoft hasn't confirmed it. If Defender blocks or removes the program, leave Defender on, don't force it, and [tell us](https://github.com/Alan-Mason/Amiga_Game_Manager/issues) what it said and which version you have.

## Mac testers wanted

The Mac version hasn't been tried on a real Mac yet. If you have one, please try it and [open an issue](https://github.com/Alan-Mason/Amiga_Game_Manager/issues/new) that says:

- which Mac and macOS version you have
- whether the program opened, and what macOS said
- whether it found your games, copied them to the stick and got their covers

It helps to hear that it works, too.

## Use it

1. Set up the stick with the [first installation guide](../../INSTALL.md), and put it in your computer.
2. Click **Choose stick** and pick the stick.
3. Click **Add folder** and pick the folders with your games.
4. Click **Get game types and pictures** if you want them in the list. The first time this downloads about 110 MB.
5. Tick the games you want, and click **Copy to stick**.
6. Eject the stick before you take it out.

The window is a page in your browser, which only works on your own computer. The program uses the internet only for covers, types, pictures and descriptions. It stops by itself a minute after you close the page.

More tips are in [`READ ME.txt`](READ%20ME.txt).

## For developers

One Go program without other libraries. It serves its page (`ui/index.html`) to this computer only, on a random port and with a random key.

- `names.go`: what file names mean. `diskPart` and `pretty` follow `disk_part` and `pretty` in the launcher, so change them together.
- `scan.go`: finds the games and groups their disks as the launcher does (`add_disk`, `complete_sets`).
- `covers.go`: covers and details from the LaunchBox Games Database. `Get covers and details.cs` on the stick has the same matching, so change them together.
- `details.go`: types, pictures and descriptions for the list, and the list remembered from last time.
- `browse_*.go`: the folder window of Windows and macOS.
- `copy.go`: copies to the stick, never replacing a file.
- `setup.nsi`: the Windows installer, for the current user only.
- `icon/`: the logo. `icon/make.sh` makes the icon files from the two drawings (the small one for 32 pixels and below).

```sh
go test .
RCODESIGN=/path/to/rcodesign ./build.sh   # needs apple-codesign (cargo), nsis and genisoimage; makes everything in out/
```

The Mac app gets an ad hoc signature, not Apple's, so macOS asks before it opens it the first time.

## Licence

Copyright (C) 2026 Alan-Mason. Free software under the [GNU GPL version 3](LICENSE.txt), with no warranty. This is an unofficial project, not connected to Amiga Corporation, Retro Games Ltd or LaunchBox. Amiga, A1200 and THEA1200 are trademarks of their owners.

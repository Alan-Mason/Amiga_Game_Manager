# Amiga Game Manager

Play your own WHDLoad games (`.lha`) and floppy disk games (`.adf`) from a USB stick on the THEA1200, with covers, favourites and saved games. No Workbench needed, and nothing is installed on the THEA1200 itself.

![Amiga Game Manager with a game in the middle, its screenshots and description on the right, and the buttons at the bottom](docs/screen.jpg)

There are two programs here:

| Program | Runs on | What it does |
| --- | --- | --- |
| **Amiga Game Manager** | THEA1200, from a USB stick | Shows your games and plays them. This page is about it. |
| **[Amiga Game Manager Companion](tools/stick-manager/README.md)** | Windows, Mac and Linux | Optional. Prepares a new stick, finds the games on your computer, copies them to the stick and fetches covers, screenshots and descriptions. |

## Download

| | File | What it's for |
| --- | --- | --- |
| **1. Needed** | **[Amiga Game Manager (.zip)](https://github.com/Alan-Mason/Amiga_Game_Manager/releases/latest/download/amiga-game-manager.zip)** | Unzip it onto your USB stick |
| **2. Needed** | **[THEA1200 WHDLoad package](https://retrogames.biz/support/thea1200/whdload/)** | From Retro Games. Unzip it onto the same stick |
| Optional | **[Companion for Windows (.exe)](https://github.com/Alan-Mason/Amiga_Game_Manager/releases/latest/download/Amiga-Game-Manager-Companion-Windows.exe)** | Prepares the stick, copies games to it and gets covers |
| Optional | **[Companion for Mac (.dmg)](https://github.com/Alan-Mason/Amiga_Game_Manager/releases/latest/download/Amiga-Game-Manager-Companion-Mac.dmg)** | The same for a Mac. [Mac testers wanted](tools/stick-manager/README.md#mac-testers-wanted) |
| Optional | **[Companion for Linux (.tar.gz)](https://github.com/Alan-Mason/Amiga_Game_Manager/releases/latest/download/Amiga-Game-Manager-Companion-Linux.tar.gz)** | The same for a 64-bit PC or ARM computer with Linux. [How to install it](tools/stick-manager/README.md#install-it) |

Then follow the **[first installation guide](INSTALL.md)**. The links always give you the newest version. What's new is in the [changelog](CHANGELOG.md), and you can [report a problem](https://github.com/Alan-Mason/Amiga_Game_Manager/issues) too.

**Questions, news and tips:** join the [Amiga Game Manager group on Facebook](https://www.facebook.com/groups/amigagamemanager/).

> **Test version.** Playing, pausing, saving, changing disks and the settings for each game work on a real THEA1200 (firmware 1.0.5), with both WHDLoad and floppy games. Most games are untested.

## Features

**Games**
- Plays WHDLoad games straight from their `.lha` files, without unpacking them.
- Plays floppy games from `.adf` files, or `.zip` files with the `.adf` inside.
- Shows a game on several disks as one game, puts the first four disks in the four drives, and changes disks with HOME + R.
- Picks the Amiga and Kickstart for each floppy game: A500, A500 Plus or A1200. You can choose another one.
- Settings for each game: speed, Amiga model, autofire, gamepad type, 50 or 60 Hz, scanlines and more. Fast mode also makes the floppy drives quicker and silent.
- Never changes your `.adf` files. If a game saves on its disk, the saved copy is kept separately.
- Can use a newer WHDLoad than the one in Retro Games' package.

**Saved games**
- Press HOME to pause any game and go back to your games, and HOME again to carry on.
- Four save slots for every game, WHDLoad or floppy, each with a small picture of where you were.
- A blue floppy mark shows which games have a save.
- A pause mark shows which game is paused, and the bottom row names it: HOME or F6 resumes it.

**Finding a game**
- Search by any part of the name, with a keyboard or with letters on the screen.
- Three layouts: carousel, tiles and list.
- Tabs for all games, favourites, WHDLoad and ADF.
- A filter by type of game, such as puzzle, shooter or platform.
- Favourites, and jumping from letter to letter.
- Covers, screenshots, release dates, makers and descriptions.

**The rest**
- Works with THEGamepad or a keyboard. The buttons on screen have the gamepad's colours.
- Eight Amiga style themes: dusk, grid, copper bars, plasma, floppy disks, blue, grey and demo. The last three also have square boxes and a pixel font from the Amiga scene.
- Can start by itself when you switch the THEA1200 on.
- Opens the THEA1200's own Workbench when you want it.
- Help page and version number on screen, and a log file if something goes wrong.

## Screenshots

**Saved games:** four slots for each game.

![The four save slots of a game, three with a picture and one empty](docs/saves.jpg)

**Tiles:** 15 covers at a time, with the cover, screenshots and description of the chosen game beside them. A star marks a favourite, a blue floppy a saved game, and two white bars the paused game.

![Games as tiles](docs/tiles.jpg)

**List:** names and types, with the cover, screenshots and description beside them.

![Games as a list](docs/list.jpg)

**Search:** press X or F2, and the games that fit show while you type.

![Searching for TU, with the letters on the screen and the four games that fit](docs/search.jpg)

**Settings for one game:** hold A or Enter on it. Three pages: the game (speed, Amiga model and more), the controls (autofire, gamepad type, second gamepad or mouse) and the screen (50 or 60 Hz, whole picture, pixels, scanlines).

![The settings of one game, with the pages Game, Controls and Screen](docs/settings.jpg)

**Layout, type of game and theme:** press MENU or Esc.

![The menu, with the settings for this game, the list of games and the program](docs/menu.jpg)

**Themes:** press F5, or use the menu, to choose one of eight from a list. Each one shows as you move over it. These are blue, grey and demo:

![The blue, grey and demo themes, each with the carousel and the list](docs/looks.jpg)

And these are dusk, grid, copper bars, plasma and floppy disks:

![The five themes with their own background](docs/backgrounds.jpg)

*Made with version 0.27 on a PC, with example games and saves. The covers and game pictures belong to their owners and are only here to show how the program looks. Games and covers are not included. If you own one and want it removed, please open an issue.*

## Install it

**New here? Follow the [first installation guide](INSTALL.md).** It goes from an empty USB stick to your first game, step by step.

In short: put Retro Games' [THEA1200 WHDLoad package](https://retrogames.biz/support/thea1200/whdload/), the [Amiga Game Manager zip](https://github.com/Alan-Mason/Amiga_Game_Manager/releases/latest/download/amiga-game-manager.zip) and your own games on a USB stick. The [Companion](tools/stick-manager/README.md) can do all of that for you. Then open **Media Access** on the THEA1200 and choose **Amiga Game Manager**.

To use a newer WHDLoad, see [step 6 of the guide](INSTALL.md#6-add-a-newer-whdload-optional).

The controls, saving, speed settings and cover file names are in [`stick/READ ME.txt`](stick/READ%20ME.txt), which also goes on the stick.

## Open the THEA1200's own Workbench

1. In the launcher, press **MENU** on the gamepad or **Esc** on the keyboard, and choose **Go to the THEA1200's Workbench**. The launcher closes.
2. In the THEA1200's own menu, choose **Switch to Workbench mode**, or **Start Workbench** if you see that instead.
3. The first time, wait while the THEA1200 copies its Workbench to the stick. This needs some free space.

Your Workbench is kept in `AGM Data/Workbench` on the stick, with everything you change in it. Don't rename or delete files there. While you use it, the game folders may look empty in Workbench and Media Access. Your games are still on the stick.

### Go back to the launcher

Save your work and close your programs first. Then use one of these:

- **Without switching off:** hold the **HOME** button on the side of the THEA1200 for two seconds, and choose **Switch to Carousel mode**. Then open **Media Access** and choose **Amiga Game Manager**.
- **By switching off and on:** if **Boot mode** is set to **Workbench mode**, the launcher starts by itself. Otherwise, open **Media Access** and choose **Amiga Game Manager**.

## What's where

| Folder | What it holds |
| --- | --- |
| `src/launcher` | The launcher itself: C, SDL2, runs on the THEA1200's Linux |
| `src/starter` | The small Amiga program that copies the launcher to memory and starts it |
| `src/linux` | The scripts that pause the THEA1200's menu and bring it back afterwards |
| `stick` | Files that go on the stick as they are |
| `build` | Build scripts |
| `docs` | Pictures for these pages |
| `releases` | The newest zip and Windows installer |
| `tools/stick-manager` | Amiga Game Manager Companion, the program for Windows, Mac and Linux that copies games to the stick and fetches covers |
| `third-party` | Source of BusyBox, which the launcher's scripts use |

## Build it

On Ubuntu 24.04:

```sh
sudo apt install gcc-arm-linux-gnueabihf gcc-m68k-linux-gnu python3 zip curl
pip install amitools        # makes the Amiga disk images
build/sysroot.sh            # once: fetches the ARM libraries
build/build.sh              # makes releases/amiga-game-manager-<VERSION>.zip
```

## How it starts

1. The THEA1200 starts a tiny Amiga disk, which copies the launcher to `/tmp` and asks Linux to run it.
2. `run.sh` pauses the THEA1200's menu, waits for the emulator to end, and shows the launcher.
3. For a WHDLoad game, the launcher writes an emulator configuration and a boot script. For a floppy game, it copies the disks to memory, so your `.adf` files never change; if the game saves on its disk, the saved copy goes to `AGM Data/Saved disks`. Then it starts the emulator.
4. For a floppy game it picks the Kickstart from the tags in the name (`[KS1.2]`, `[KS2.0]`, `(AGA)`) or the disk's format; the game's settings override it. Games run fast by default (`cpu_speed=max` for WHDLoad, `floppy_speed=800` for floppies); the game's settings can switch it to normal speed.
5. HOME leaves a game and makes the emulator write a snapshot (`-ssoe`). `-restore` resumes it, and saving copies it to `AGM Data/Saved games`.
6. For the THEA1200's own Workbench, the launcher uses bind mounts to show the THEA1200 the stick without the launcher's `thea1200_system.*` starter. The THEA1200 then puts its Workbench in `AGM Data/Workbench`. The THEA1200 may show that folder without the mounts inside it, so it also gets real copies of the files that the launcher needs to start. The mounts are gone after a power-off.
7. A WHDLoad program in `AGM Data/WHDLoad` on the stick is used instead of the 19.1 in Retro Games' package. It is not included here, because its licence doesn't say that it may be passed on.
8. When you leave, the THEA1200's menu carries on.

Nothing is written to the THEA1200 itself, only to its memory and the stick.

## Not included

Games, Kickstart ROMs, AmigaOS and the WHDLoad package are not in this repo, and `.gitignore` keeps them out. Please don't add them.

Other people's work used here is listed in [`stick/AGM Data/licences`](stick/AGM%20Data/licences). This is an unofficial project. It is not connected to Amiga Corporation, AmigaKit Ltd, Retro Games Ltd or LaunchBox. Amiga, A1200 and THEA1200 are trademarks of their owners.

## Thanks

Thank you to **Dimitri Hilverda**, whose work on [OMEGA Carousel](https://retroshop.hilverda.eu/tools/omega-carousel) for the THEA1200 inspired this project. Amiga Game Manager is a separate program with its own code.

## Take part

Ideas, bug reports and changes are welcome. You can ask for help and share ideas in the [Facebook group](https://www.facebook.com/groups/amigagamemanager/). Problems and ideas are tracked as [issues](https://github.com/Alan-Mason/Amiga_Game_Manager/issues), so you can also add them there yourself. Changes come in as pull requests, and Alan-Mason looks at each one before it goes in. See [CONTRIBUTING.md](CONTRIBUTING.md).

## Support the project

Amiga Game Manager is free. If you're enjoying it, you can [buy me a coffee on Ko-fi](https://ko-fi.com/alanmason). Trying it out and reporting problems helps just as much.

## Licence

Copyright (C) 2026 Alan-Mason. Both programs are free software under the [GNU GPL version 3](LICENSE): you may use, change and share them, but versions you share must stay open source under the same licence. They come with no warranty. The parts made by others keep their own licences.

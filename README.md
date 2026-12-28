# Amiga Game Manager

A game launcher for the THEA1200 that plays WHDLoad games (`.lha`) and floppy disk games (`.adf`, zipped or not) straight from a USB stick, with three views (carousel, tiles and list), favourites, filters by kind and type of game, Amiga style backgrounds and four save slots per game. No Workbench needed.

![The launcher with a favourite, saved game in the middle, its cover, date and description, and the buttons at the bottom](docs/screen.jpg)

![The same games as tiles, as a list, and the page with views and filters](docs/views.jpg)

*Amiga Game Manager 0.23. The covers belong to their owners and are only here to show how the launcher looks. Games and covers are not included. If you own one and want it removed, please open an issue.*

> **Test version.** Playing, pausing and saving work on a real THEA1200 (firmware 1.0.5), with both WHDLoad and floppy games. Most games are untested.

## Install it

**New here? Follow the [first installation guide](INSTALL.md).** It goes from an empty USB stick to your first game, step by step.

In short: put Retro Games' [THEA1200 WHDLoad package](https://retrogames.biz/support/thea1200/whdload/), the newest zip from [`releases`](releases) and your own games on a USB stick. Then open **Media Access** on the THEA1200 and choose **Amiga Game Manager**.

To update, unzip the new version over the old one. Your games, saves and favourites stay as they are. Coming from 0.21 or older? See [Updating later](INSTALL.md#updating-later). To use a newer WHDLoad, see [step 6 of the guide](INSTALL.md#6-add-a-newer-whdload-optional).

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
| `releases` | Ready-made zips |
| `tools/stick-manager` | Amiga Game Manager Companion, the program for Windows and Mac that copies games to the stick and fetches covers |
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
4. For a floppy game it picks the Kickstart from the tags in the name (`[KS1.2]`, `[KS2.0]`, `(AGA)`) or the disk's format; F3 overrides it. Games run fast by default (`cpu_speed=max` for WHDLoad, `floppy_speed=800` for floppies); F4 switches a game to normal speed.
5. HOME leaves a game and makes the emulator write a snapshot (`-ssoe`). `-restore` resumes it, and saving copies it to `AGM Data/Saved games`.
6. For the THEA1200's own Workbench, the launcher uses bind mounts to show the THEA1200 the stick without the launcher's `thea1200_system.*` starter. The THEA1200 then puts its Workbench in `AGM Data/Workbench`. The THEA1200 may show that folder without the mounts inside it, so it also gets real copies of the files that the launcher needs to start. The mounts are gone after a power-off.
7. A WHDLoad program in `AGM Data/WHDLoad` on the stick is used instead of the 19.1 in Retro Games' package. It is not included here, because its licence doesn't say that it may be passed on.
8. When you leave, the THEA1200's menu carries on.

Nothing is written to the THEA1200 itself, only to its memory and the stick.

## Not included

Games, Kickstart ROMs, AmigaOS and the WHDLoad package are not in this repo, and `.gitignore` keeps them out. Please don't add them.

Other people's work used here is listed in [`stick/AGM Data/licences`](stick/AGM%20Data/licences). This is an unofficial project. It is not connected to Amiga Corporation, AmigaKit Ltd, Retro Games Ltd or LaunchBox. Amiga, A1200 and THEA1200 are trademarks of their owners.

## Take part

Ideas, bug reports and changes are welcome. Changes come in as pull requests, and Alan-Mason looks at each one before it goes in. See [CONTRIBUTING.md](CONTRIBUTING.md).

## Licence

Copyright (C) 2026 Alan-Mason. Both programs are free software under the [GNU GPL version 3](LICENSE): you may use, change and share them, but versions you share must stay open source under the same licence. They come with no warranty. The parts made by others keep their own licences.

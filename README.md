# Amiga Game Manager

Play your own WHDLoad games (`.lha`), floppy disk games (`.adf`) and CD32 games (`.cue` or `.iso`) from a USB stick on the THEA1200, with covers, favourites and saved games. No Workbench needed, and nothing is installed on the THEA1200 itself.

![Amiga Game Manager with a game in the middle, its screenshots and description on the right, and the buttons at the bottom](docs/screen.jpg)

There are two programs here:

| Program | Runs on | What it does |
| --- | --- | --- |
| **Amiga Game Manager** | THEA1200, from a USB stick | Shows your games and plays them. This page is about it. |
| **[Amiga Game Manager Companion](tools/stick-manager/README.md)** | Windows, Mac and Linux | Optional. Prepares a new stick, finds the games on your computer, also those in hard disk files (`.hdf`), copies them to the stick and fetches covers, screenshots and descriptions. |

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

> **Test version.** Playing, pausing, saving, changing disks and the settings for each game work on a real THEA1200 (firmware 1.0.5), with WHDLoad, floppy and CD32 games. Most games are untested.

## Features

**Games**
- Plays WHDLoad games straight from their `.lha` files, without unpacking them.
- Plays floppy games from `.adf` files, or `.zip` files with the `.adf` inside.
- Plays CD32 games from a `.cue` with its files, or a single `.iso`, with their CD music. What a game saves in the CD32's own memory is kept for each game.
- Shows a game on several disks as one game, puts the first four disks in the four drives, and changes disks with HOME + R.
- Picks the Amiga and Kickstart for each floppy game: A500, A500 Plus or A1200. You can choose another one.
- Many games that need special settings get them from the start, when the Companion copies them.
- Settings for each game or for all games at once: speed, Amiga model, autofire, gamepad type, 50 or 60 Hz, scanlines and more. Fast mode also makes the floppy drives quicker and silent.
- Never changes your `.adf` files. If a game saves on its disk, the saved copy is kept separately. A game that wants an empty disk to save on can get one.
- Can use a newer WHDLoad than the one in Retro Games' package.

**Saved games**
- Press HOME to pause any game and go back to your games, and HOME again to carry on.
- Four save slots for every game, each with a small picture of where you were.
- A blue floppy mark shows which games have a save.
- A pause mark shows which game is paused, and the bottom row names it: HOME or F6 resumes it.

**Finding a game**
- Search by any part of the name, with a keyboard or with letters on the screen.
- Three layouts: carousel, tiles and list.
- Tabs for all games, favourites, WHDLoad, ADF and CD32.
- Your own name for a game, if you don't like the one it has.
- Shows how long you have played each game.
- A filter by type of game, such as puzzle, shooter or platform.
- Separate groups for games, demos, music and programs, by the folder they are in, such as `WHDLoad/Demos` or `ADF/Music`.
- Your own folders as groups too: games in folders such as `WHDLoad/Platform` and `ADF/Platform` are under **Platform** in the list **Type of game**.
- Favourites, and jumping from letter to letter.
- Covers, screenshots, release dates, makers and descriptions. A game without a cover gets a picture with its name.

**The rest**
- Works with THEGamepad or a keyboard. The buttons on screen have the gamepad's colours.
- Eight Amiga style themes: dusk, grid, copper bars, plasma, floppy disks, blue, grey and demo. The last three also have square boxes and a pixel font from the Amiga scene.
- Can start by itself when you switch the THEA1200 on.
- Opens the THEA1200's own Workbench when you want it.
- Switches the THEA1200 off from the menu, and closes the stick first.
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

**Settings for one game:** hold A or Enter on it. Three pages: the game (speed, Amiga model, a blank save disk and more), the controls (autofire, gamepad type, second gamepad or mouse) and the screen (50 or 60 Hz, whole picture, 4:3 shape, pixels, scanlines).

**Settings for all games:** in the menu. Choose sharp pixels, scanlines, speed and more once, for every game. What you choose for one game wins.

![The settings of one game, with the pages Game, Controls and Screen](docs/settings.jpg)

**Layout, type of game and theme:** press MENU or Esc. The buttons at the top and with the game show what to press for them, on the gamepad and on the keyboard.

![The list of games, with the buttons of the game under it and the menu open](docs/menu.jpg)

**Themes:** in the menu, change it with Left and Right, or press F5 for a list. There are eight, and each one shows at once. These are blue, grey and demo:

![The blue, grey and demo themes, each with the carousel and the list](docs/looks.jpg)

And these are dusk, grid, copper bars, plasma and floppy disks:

![The five themes with their own background](docs/backgrounds.jpg)

*Made with version 0.28 on a PC, with example games and saves. The covers and game pictures belong to their owners and are only here to show how the program looks. Games and covers are not included. If you own one and want it removed, please open an issue.*

## Install it

**New here? Follow the [first installation guide](INSTALL.md).** It goes from an empty USB stick to your first game, step by step.

In short: put Retro Games' [THEA1200 WHDLoad package](https://retrogames.biz/support/thea1200/whdload/), the [Amiga Game Manager zip](https://github.com/Alan-Mason/Amiga_Game_Manager/releases/latest/download/amiga-game-manager.zip) and your own games on a USB stick. The [Companion](tools/stick-manager/README.md) can do all of that for you. Then open **Media Access** on the THEA1200 and choose **Amiga Game Manager**.

To use a newer WHDLoad, see [step 6 of the guide](INSTALL.md#6-add-a-newer-whdload-optional).

The controls, saving, speed settings and cover file names are in [`stick/READ ME.txt`](stick/READ%20ME.txt), which also goes on the stick.

## Open the THEA1200's own Workbench

1. In the launcher, press **MENU** on the gamepad or **Esc** on the keyboard, and choose **THEA1200's Workbench**. The launcher closes.
2. In the THEA1200's own menu, choose **Switch to Workbench mode**, or **Start Workbench** if you see that instead.
3. The first time, wait while the THEA1200 copies its Workbench to the stick. This needs some free space.

Your Workbench is kept in `AGM Data/Workbench` on the stick, with everything you change in it. Don't rename or delete files there. While you use it, the game folders may look empty in Workbench and Media Access. Your games are still on the stick.

### Go back to the launcher

Save your work and close your programs first. Then use one of these:

- **Without switching off:** hold the **HOME** button on the side of the THEA1200 for two seconds, and choose **Switch to Carousel mode**. Then open **Media Access** and choose **Amiga Game Manager**.
- **By switching off and on:** if **Boot mode** is set to **Workbench mode**, the launcher starts by itself. Otherwise, open **Media Access** and choose **Amiga Game Manager**.

## Not included

Games, Kickstart ROMs, AmigaOS and the WHDLoad package are not included.

Other people's work used here is listed in [`stick/AGM Data/licences`](stick/AGM%20Data/licences). This is an unofficial project. It is not connected to Amiga Corporation, AmigaKit Ltd, Retro Games Ltd or LaunchBox. Amiga, A1200 and THEA1200 are trademarks of their owners.

## Thanks

Thank you to **Dimitri Hilverda**, whose work on [OMEGA Carousel](https://retroshop.hilverda.eu/tools/omega-carousel) for the THEA1200 inspired this project. Amiga Game Manager is a separate program with its own code.

## Take part

Ideas and reports of games that work, or don't, are welcome. You can ask for help and share ideas in the [Facebook group](https://www.facebook.com/groups/amigagamemanager/). Problems and ideas are tracked as [issues](https://github.com/Alan-Mason/Amiga_Game_Manager/issues), so you can also add them there yourself. See [CONTRIBUTING.md](CONTRIBUTING.md).

## Support the project

Amiga Game Manager is free. If you're enjoying it, you can [buy me a coffee on Ko-fi](https://ko-fi.com/alanmason). Trying it out and reporting problems helps just as much.

## Licence

Copyright (C) 2026 Alan-Mason. Both programs are free to use, with no warranty.

- **Amiga Game Manager up to 0.27 and the Companion up to 0.15** are free software under the [GNU GPL version 3](LICENSE-GPL-3.txt), and [their source](https://github.com/Alan-Mason/Amiga_Game_Manager/tree/v0.27) stays available.
- **Newer versions** have [their own licence](LICENSE), and their source is not public. You may pass on complete, unchanged copies for free, but not sell them or share changed versions.

The parts made by others keep their own licences.

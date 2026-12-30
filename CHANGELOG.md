# Changelog

What changed in each release, the newest first. The files are on the [releases page](https://github.com/Alan-Mason/Amiga_Game_Manager/releases).

Amiga Game Manager, the program on the USB stick, and the Companion, the app for your computer, have their own version numbers.

## [0.27](https://github.com/Alan-Mason/Amiga_Game_Manager/releases/tag/v0.27) · 30 December 2026

Amiga Game Manager 0.27, Companion 0.15

### Fixed

- Changing disks in a floppy game: hold HOME and press R ([#27](https://github.com/Alan-Mason/Amiga_Game_Manager/issues/27)). The texts said to press R alone, and that did nothing on the THEA1200.
- WHDLoad games that the package's list marks for exact timing, such as Ghosts 'n Goblins, asked the emulator for something it doesn't have. They now get the exact timing that it can do.

### Added

- Settings for each game: hold A or Enter on a game ([#6](https://github.com/Alan-Mason/Amiga_Game_Manager/issues/6)). Three pages, for the game, the controls and the screen: speed, Amiga model, exact timing, a faster graphics chip, gamepad type, autofire, second gamepad or mouse, keys on the gamepad's buttons, 50 or 60 Hz, whole picture, sharp pixels and scanlines. WHDLoad games can also run at 7 MHz, like an A500 ([#5](https://github.com/Alan-Mason/Amiga_Game_Manager/issues/5)). The settings are kept in a small text file for each game in `AGM Data/Game settings`. Other settings of the emulator can be added to that file on a PC. A short press on A still plays the game, and it now starts when you let go.
- Search for a game by name: press X or F2 ([#8](https://github.com/Alan-Mason/Amiga_Game_Manager/issues/8)). Type on a keyboard, or choose letters on the screen with a gamepad. You can start a game right from the list of results.
- A clear message instead of a DOS error when a WHDLoad file is only an installer and the game itself isn't in it, such as the packages on whdload.de ([#28](https://github.com/Alan-Mason/Amiga_Game_Manager/issues/28)). Such a file no longer starts.
- Screenshots of the games as well as covers ([#38](https://github.com/Alan-Mason/Amiga_Game_Manager/issues/38)). The carousel, the tiles and the list have a panel on the right with screenshots and the description of the chosen game. The Companion fetches the screenshots together with the covers, also for games that are already on the stick: choose **Get covers**.
- The Companion marks these files, leaves them out of **Tick all**, and can hide them.
- The Companion can remove games from the stick: tick them on the tab **On your stick** and choose **Remove from stick** ([#12](https://github.com/Alan-Mason/Amiga_Game_Manager/issues/12)). It shows a list and asks first. Your own game folders are never changed, and your saved games stay unless you choose otherwise.
- The Companion can prepare a new stick ([#41](https://github.com/Alan-Mason/Amiga_Game_Manager/issues/41)). Choose an empty, formatted stick and click **Prepare this stick**: it puts Amiga Game Manager on it, and the WHDLoad package from Retro Games' website. It never formats a stick or replaces a file.
- A stick with your own Workbench (files called `thea1200_system`, with `.uae`, `.vhd` or `.hdf`) can have Amiga Game Manager too: leave out its own two files with that name when you copy it. **Go to the THEA1200's Workbench** then starts your own Workbench, and nothing of it is moved or hidden.
- **Eject stick** in the Companion makes the stick safe to take out ([#40](https://github.com/Alan-Mason/Amiga_Game_Manager/issues/40)). It says when you can take it out, or that another program is still using it. The Companion also notices by itself when the stick is put in again.

### Changed

- The paused game has a pause mark on its card, tile or line in the list ([#43](https://github.com/Alan-Mason/Amiga_Game_Manager/issues/43)). The bottom row names the game that HOME resumes, and the text at the top right says whether it is saved.
- Speed and Amiga model are only in the game's settings now. F3 opens these settings, and F4 does nothing any more.
- The message that the screen can go black shows only with your first game ([#4](https://github.com/Alan-Mason/Amiga_Game_Manager/issues/4)). After that, a loading screen shows the cover, the name, the file and the buttons to use while you play.
- The tiles show 15 games at a time instead of 24, to make room for the panel.
- The bottom row has only the buttons you need most, and shows them for the gamepad or the keyboard, whichever you used last.
- The menu has everything else, in three groups: this game (its settings), the list of games (layout, type of game) and Amiga Game Manager (theme, help, Workbench, leave). F2 and X now open the search instead of the views and filters. The other F keys still work, except F3 and F4 (see above).
- `AGM Data/log.txt` shows which disks were in the drives when you paused a floppy game.

## [0.26.1](https://github.com/Alan-Mason/Amiga_Game_Manager/releases/tag/v0.26.1) · 29 December 2026

Amiga Game Manager 0.26 (not changed), Companion 0.14

### Added

- The Companion says when there is a newer version of itself, with a button to download it ([#25](https://github.com/Alan-Mason/Amiga_Game_Manager/issues/25)). You can turn this off with **Look for new versions**.
- It also shows which version of Amiga Game Manager is on your stick. If there is a newer one, **Update stick** puts it on the stick and keeps your games, covers, saves, favourites and settings.

## [0.26](https://github.com/Alan-Mason/Amiga_Game_Manager/releases/tag/v0.26) · 29 December 2026

Amiga Game Manager 0.26, Companion 0.13 (not changed)

### Fixed

- The THEA1200 froze with a black screen when you started the seventh game in a row ([#23](https://github.com/Alan-Mason/Amiga_Game_Manager/issues/23)).

### Changed

- `AGM Data/log.txt` is also saved before each game, and shows how much memory is free.
- The log of the time before is kept as `AGM Data/log before.txt`.

## [0.25.1](https://github.com/Alan-Mason/Amiga_Game_Manager/releases/tag/v0.25.1) · 28 December 2026

Amiga Game Manager 0.25 (not changed), Companion 0.13

### Added

- The Companion has a version for Linux.
- The Companion has its own window instead of a page in your browser ([#15](https://github.com/Alan-Mason/Amiga_Game_Manager/issues/15)). On a Mac it also has a Dock icon and a menu.

### Changed

- When copying fails, the Companion says whether your game folder or the USB stick was the problem.

## [0.25](https://github.com/Alan-Mason/Amiga_Game_Manager/releases/tag/v0.25) · 28 December 2026

Amiga Game Manager 0.25, Companion 0.12 (not changed)

### Added

- Three new themes: blue, grey and demo, with square boxes and a pixel font from the Amiga scene.
- A list to choose one of the eight themes from, with F5 or from the menu.
- Install steps for a Mac, and help for when the THEA1200 doesn't see your stick.

### Changed

- The log is also saved on the stick while the program starts, which helps when the screen stays black.

### Fixed

- Windows asked to scan and fix a FAT32 stick after it had been used in the THEA1200. The stick is now closed while nothing is being saved, so this shouldn't happen any more if you switch off at the list of games.

## [0.24](https://github.com/Alan-Mason/Amiga_Game_Manager/releases/tag/v0.24) · 28 December 2026

Amiga Game Manager 0.24, Companion 0.12

- The first public version. The [README](README.md#features) lists what the program does.

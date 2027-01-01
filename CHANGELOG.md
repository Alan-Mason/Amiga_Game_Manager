# Changelog

What changed in each release, the newest first. The files are on the [releases page](https://github.com/Alan-Mason/Amiga_Game_Manager/releases).

Amiga Game Manager, the program on the USB stick, and the Companion, the app for your computer, have their own version numbers.

## [0.29](https://github.com/Alan-Mason/Amiga_Game_Manager/releases/tag/v0.29) · 1 January 2027

Amiga Game Manager 0.29, Companion 0.17

### Fixed

- The WHDLoad game MadTV starts at normal speed by itself ([#42](https://github.com/Alan-Mason/Amiga_Game_Manager/issues/42)). In fast mode it stopped with an error. You can still choose another speed in its settings.
- On some THEA1200s every game stopped right away with error 134 ([#35](https://github.com/Alan-Mason/Amiga_Game_Manager/issues/35)). Amiga Game Manager now starts the emulator with the rights it needs. We could not see this error ourselves, so please say so in the issue if you still get it.

### Added

- CD32 games ([#21](https://github.com/Alan-Mason/Amiga_Game_Manager/issues/21)). The Companion finds them as a `.cue` with its files, a single `.iso`, or a `.zip` with those inside, and puts each in a folder of its own in `CD` on the stick. The CD32's Kickstart comes with Retro Games' WHDLoad package. HOME, save slots and what games save themselves all work. Discs with several games that restart the CD32 to start one work too, but not with every game on them. Most CD32 games are untested.
- The Companion copies WHDLoad games out of hard disk files (`.hdf`), such as those of AmigaVision and AGS ([#32](https://github.com/Alan-Mason/Amiga_Game_Manager/issues/32)). Add the folder with the file, tick games, and each goes to the stick as one `.lha`. The hard disk file is never changed. Amiga Game Manager itself doesn't play from such a file yet.
- Your own folders in `WHDLoad`, `ADF` and `CD` are groups in **Type of game** ([#63](https://github.com/Alan-Mason/Amiga_Game_Manager/issues/63)), also folders within folders.
- Give a game your own name ([#50](https://github.com/Alan-Mason/Amiga_Game_Manager/issues/50)): on the THEA1200 hold A on the game and press X, or press F2 on the keyboard. In the Companion, click the game on the tab **On your stick**. Cover, star, settings and saved games stay.
- See how long you have played each game ([#60](https://github.com/Alan-Mason/Amiga_Game_Manager/issues/60)).
- The Companion has a settings page ([#68](https://github.com/Alan-Mason/Amiga_Game_Manager/issues/68)).
- Games that need special settings get them from the start ([#67](https://github.com/Alan-Mason/Amiga_Game_Manager/issues/67)). The Companion adds them while it copies: about 2,000 versions of floppy games, recognised by what is on their first disk, and a few CD32 games. Most come from [OpenRetro](https://openretro.org), and not all of them were tried on a THEA1200. The settings page of a game says when its settings come from this list, and what you choose yourself always wins.
- WHDLoad games that are newer than the list in the WHDLoad package get the settings of the version before. The Companion can also put the newest list on the stick.
- New settings for a game: **Disk drives** for floppy games that only work with one or two, and **Start without the CD** for CD32 games that stop before they begin.
- Floppy games with NTSC in their name run at 60 Hz.
- New setting **Shape**, on the page Screen: 4:3 shows games the way an old TV did ([#57](https://github.com/Alan-Mason/Amiga_Game_Manager/issues/57)), for one game or for all. Games with a low picture no longer look wide and flat with it.
- **Settings for all games** in the menu: choose sharp pixels, scanlines, speed, autofire and more once, and every game starts with them ([#56](https://github.com/Alan-Mason/Amiga_Game_Manager/issues/56)). What you choose for one game wins. The line `normal *` in `my games.txt` still works, and moves there when you change something.

### Changed

- Drag the edges of the panels in the Companion to make them wider or narrower ([#69](https://github.com/Alan-Mason/Amiga_Game_Manager/issues/69)). It remembers the sizes.
- The Companion shows how fast it copies and how long it still takes, and takes away a half copied CD32 game when you stop.

## [0.28](https://github.com/Alan-Mason/Amiga_Game_Manager/releases/tag/v0.28) · 31 December 2026

Amiga Game Manager 0.28, Companion 0.16

### Fixed

- Floppy games at normal speed have the sound of the drive ([#49](https://github.com/Alan-Mason/Amiga_Game_Manager/issues/49)). It was never turned on. Fast mode stays silent.
- **THEA1200's Workbench** could lead back to the THEA1200's games when its Work drive was on the stick without its system drive. That Work drive now goes to `AGM Data/Old Workbench`, so the THEA1200 can make both again.

### Added

- A blank save disk for floppy games that want to save on a disk of their own, such as Ultimate Soccer Manager ([#45](https://github.com/Alan-Mason/Amiga_Game_Manager/issues/45)). Hold A on the game and set **Save disk** to On. The disk comes after the game's last one: use HOME + R when the game asks for it. What is saved on it stays on the stick, in `AGM Data/Saved disks`.
- Groups for games, demos, music and programs, at the top of the list **Type of game** ([#9](https://github.com/Alan-Mason/Amiga_Game_Manager/issues/9)). The folder decides: put demos in a folder `Demos` and music disks in a folder `Music`, at the top of the stick or inside `WHDLoad` or `ADF`. The groups only show when the stick has more than games.
- **Switch off** in the menu closes the stick and switches the THEA1200 off ([#58](https://github.com/Alan-Mason/Amiga_Game_Manager/issues/58)). It asks for a second press first.
- The Companion keeps demos, music and programs apart: from a folder with such a name on your computer, they go to a folder `Demos`, `Music` or `Programs` inside `WHDLoad` or `ADF` on the stick. Files that are already on the stick stay where they are.

### Changed

- A picture with a loading bar shows while Amiga Game Manager starts, instead of an Amiga shell window ([#54](https://github.com/Alan-Mason/Amiga_Game_Manager/issues/54)). **Update stick** in the new Companion also replaces the start files that this needs.
- New look for the menu and the bottom bar ([#39](https://github.com/Alan-Mason/Amiga_Game_Manager/issues/39)). Everything you can do with a game is under it or beside it, with the button and the key to press. Search, type of game, layout and the menu are at the top. The bottom bar shows how to get around. All buttons work as before.
- Games without a cover get a nicer picture: a joystick in front of a sunset, with the name of the game. The colours differ from game to game ([#51](https://github.com/Alan-Mason/Amiga_Game_Manager/issues/51)).
- Change the theme in the menu with Left and Right, like the layout. F5 still opens the list.
- Amiga Game Manager starts with one small program of its own now, instead of two scripts and BusyBox ([#53](https://github.com/Alan-Mason/Amiga_Game_Manager/issues/53)). **Update stick** in Companion 0.16 takes the old files off the stick. With an older Companion the update works too, but the old start files stay, and you don't see the start picture.
- New [licence](LICENSE): both programs stay free to use, and you may pass on unchanged copies for free, but not sell them or share changed versions. The source of new versions is not public. Versions up to 0.27 and Companion 0.15 stay free software under the GNU GPL version 3.

## [0.27](https://github.com/Alan-Mason/Amiga_Game_Manager/releases/tag/v0.27) · 30 December 2026

Amiga Game Manager 0.27, Companion 0.15

### Fixed

- Changing disks in a floppy game: hold HOME and press R ([#27](https://github.com/Alan-Mason/Amiga_Game_Manager/issues/27)). The texts said to press R alone, and that did nothing on the THEA1200.
- WHDLoad games that the package's list marks for exact timing, such as Ghosts 'n Goblins, asked the emulator for something it doesn't have. They now get the exact timing that it can do.

### Added

- Settings for each game: hold A or Enter on a game ([#6](https://github.com/Alan-Mason/Amiga_Game_Manager/issues/6)). Three pages, for the game, the controls and the screen: speed, Amiga model, exact timing, a faster graphics chip, gamepad type, autofire, second gamepad or mouse, 50 or 60 Hz, whole picture, sharp pixels and scanlines. WHDLoad games can also run at 7 MHz, like an A500 ([#5](https://github.com/Alan-Mason/Amiga_Game_Manager/issues/5)). The settings are kept in a small text file for each game in `AGM Data/Game settings`. Other settings of the emulator can be added to that file on a PC. A short press on A still plays the game, and it now starts when you let go.
- Search for a game by name: press X or F2 ([#8](https://github.com/Alan-Mason/Amiga_Game_Manager/issues/8)). Type on a keyboard, or choose letters on the screen with a gamepad. You can start a game right from the list of results.
- A clear message instead of a DOS error when a WHDLoad file is only an installer and the game itself isn't in it, such as the packages on whdload.de ([#28](https://github.com/Alan-Mason/Amiga_Game_Manager/issues/28)). Such a file no longer starts.
- The Companion marks such installer files, leaves them out of **Tick all**, and can hide them.
- Screenshots of the games as well as covers ([#38](https://github.com/Alan-Mason/Amiga_Game_Manager/issues/38)). The carousel, the tiles and the list have a panel on the right with screenshots and the description of the chosen game. The Companion fetches the screenshots together with the covers, also for games that are already on the stick: choose **Get covers**.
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

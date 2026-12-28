# First installation

This guide sets up a USB stick with Amiga Game Manager, from an empty stick to your first game. Nothing is installed on the THEA1200 itself: everything runs from the stick.

## What you need

- A THEA1200. Amiga Game Manager has been tried on firmware 1.0.5. To see yours, look in **Options > Advanced options > System information**.
- A USB stick. Use a spare one, because step 1 erases it.
- A PC. The steps use Windows names, but only the cover tool in step 5 needs Windows.
- Your own games. WHDLoad games are `.lha` files, and floppy games are `.adf` files. No games are included.

## 1. Format the stick

This gives you a clean stick that the THEA1200 can read. **It erases everything on the stick**, so copy anything you want to keep first.

1. In File Explorer, right-click the stick and choose **Format**. Check that it's the right drive.
2. Choose **exFAT** or **FAT32**, then press **Start**.

If the THEA1200 can't read the stick afterwards, it may use GPT partitions. The THEA1200 needs MBR.

## 2. Add Retro Games' WHDLoad package

The launcher needs this for WHDLoad, the Kickstarts and the list of games.

1. Download the [THEA1200 WHDLoad package](https://retrogames.biz/support/thea1200/whdload/) from Retro Games.
2. Unzip it to the top of the stick, not into a folder. The stick now has a folder called `THEA1200`.

The package may also make the folders `Games`, `Demos` and `Programs`. You can leave them empty.

## 3. Add Amiga Game Manager

1. Download the `amiga-game-manager` zip from the [downloads](https://github.com/Alan-Mason/Amiga_Game_Manager/releases).
2. Unzip it to the top of the same stick. If Windows asks about folders that already exist, let it merge them.

The top of the stick should now look like this:

```text
ADF                          your floppy games go here
Covers                       cover pictures and descriptions
AGM Data                     the program itself, your saved games and settings
THEA1200                     Retro Games' package
WHDLoad                      your WHDLoad games go here
Amiga Game Manager.adf       starts the launcher
Amiga Game Manager.cfg
Get covers and details.bat   fetches covers on a Windows PC
READ ME.txt                  controls and tips
FIRST INSTALL.txt            a short version of this guide
thea1200_system.hdf          starts the launcher at power-on
thea1200_system.uae
```

## 4. Copy your games

- **WHDLoad games:** copy the `.lha` files into the folder `WHDLoad` at the top of the stick. Don't unpack them.
- **Floppy games:** copy `.adf` files, or `.zip` files with an `.adf` inside, into `ADF`.

You can use folders inside these. If a game has several disks, give them matching names, such as `Turrican (Disk 1 of 2).adf` and `Turrican (Disk 2 of 2).adf`, and they show as one game.

## 5. Get covers and descriptions (optional)

[Amiga Game Manager Companion](tools/stick-manager/README.md), the program for Windows and Mac, fetches covers, dates and descriptions from the [LaunchBox Games Database](https://gamesdb.launchbox-app.com). It can also copy your games to the stick. Without it, double-click `Get covers and details.bat` on the stick in a Windows PC.

## 6. Add a newer WHDLoad (optional)

Retro Games' package comes with WHDLoad 19.1, which works as it is. If you want a newer version:

1. Download `WHDLoad_usr.lha` from [whdload.de](https://whdload.de), the author's site.
2. Open it with a program that can unpack `.lha` files, such as [7-Zip](https://www.7-zip.org).
3. In the download, find the file `WHDLoad` in the folder `WHDLoad/C`. It has no extension.
4. Copy it into the folder `AGM Data/WHDLoad` on the stick. That folder is already there.

The launcher only uses this WHDLoad if it's in that folder and really is the WHDLoad program. Otherwise it uses the one in Retro Games' package. After you've played a WHDLoad game and left the launcher, `AGM Data/log.txt` on the stick names the newer version if it was used.

To go back, delete the file `WHDLoad` from `AGM Data/WHDLoad`. Keep the `THEA1200` folder either way, because the games need the other files in it.

## 7. Start the launcher

1. Eject the stick in Windows, then unplug it.
2. With the THEA1200 switched off, plug in the stick. Use only this one stick.
3. Switch the THEA1200 on, open **Media Access** and choose **Amiga Game Manager**.
4. Choose a game with Left and Right, and press **A** or **Enter** to play.

The first start can take a little longer while the THEA1200 prepares the stick. Don't switch off or pull the stick out while the drive light flashes. A WHDLoad game can also show a black screen for half a minute or more while it loads.

Press **HOME** on the gamepad to pause a game and return to the launcher. Press **F10** in the launcher for all the buttons.

## 8. Start it at power-on (optional)

In the THEA1200's own menu, set **Options > Device options > Boot mode** to **Workbench mode**. From the next power-on, the launcher starts by itself. To undo this, set it back to **Carousel mode**.

## Updating later

Unzip the new version to the top of the stick and replace the files. Your games, covers, saved games, favourites and newer WHDLoad stay as they are.

To replace 0.21 or older, first rename the folder `Launcher` on the stick to `AGM Data`. Your saved games and favourites are in it.

Before you format a stick that you've already used, copy these to your PC: `ADF`, `WHDLoad`, `Covers`, and from `AGM Data` the folders `Saved games`, `Saved disks`, `WHDLoad` and `Workbench` and the file `my games.txt`. Some of them only exist once you've used them.

## If it doesn't work

- **Amiga Game Manager isn't in Media Access:** check that `Amiga Game Manager.adf` is at the top of the stick and not inside another folder.
- **The launcher shows no games:** check that they are in `WHDLoad` or `ADF` at the top of the stick.
- **A floppy game doesn't start:** choose it and press **F3** to try another Amiga, or **F4** for normal speed.
- **Anything else:** `AGM Data/log.txt` on the stick says what happened.

To stop using the launcher, set **Boot mode** back to **Carousel mode**, switch the THEA1200 off and take the stick out.

# First installation

This guide sets up a USB stick with Amiga Game Manager, from an empty stick to your first game. Nothing is installed on the THEA1200 itself: everything runs from the stick.

## What you need

- A THEA1200. Amiga Game Manager has been tried on firmware 1.0.5. To see yours, look in **Options > Advanced options > System information**.
- A USB stick. Use a spare one, because step 1 erases it.
- A computer with Windows, macOS or Linux. Where they differ, there are steps for each. The Mac and Linux steps have not been tried yet.
- Your own games. WHDLoad games are `.lha` files, floppy games are `.adf` files, and CD32 games are a `.cue` with its files or an `.iso`. No games are included.

## 1. Format the stick

**Already have a stick with games that the THEA1200 can read?** Skip this step and keep your games. The launcher finds `.lha` and `.adf` files in the folders `WHDLoad`, `ADF`, `Games`, `Demos`, `Programs` and `Music` at the top of the stick. If the stick already has files called `thea1200_system`, such as `thea1200_system.uae` and `thea1200_system.vhd`, they are your own Workbench. Keep them: in step 3, copy everything except `thea1200_system.hdf` and `thea1200_system.uae`. The launcher then starts from **Media Access**, but not by itself at power-on.

This gives you a clean stick that the THEA1200 can read. **It erases everything on the stick**, so copy anything you want to keep first.

**On Windows**

1. In File Explorer, right-click the stick and choose **Format**. Check that it's the right drive.
2. Choose **exFAT** or **FAT32**, then press **Start**.

**On a Mac**

1. Open **Disk Utility** and choose **View > Show All Devices**. Without this, you can't choose the scheme in step 3.
2. In the list on the left, choose the stick itself, not the line under it. Check that it's the right drive, then press **Erase**.
3. Set **Format** to **ExFAT** and **Scheme** to **Master Boot Record**, then press **Erase**.

**On Linux**

Use a disk program, such as GNOME Disks or GParted. Check that you have the right drive, then give the stick an **MBR** partition table (also called msdos or DOS) with one **FAT32** or **exFAT** partition.

If the THEA1200 can't read the stick afterwards, it may use GPT partitions. The THEA1200 needs MBR.

## Steps 2 and 3 in one go, with the Companion

From version 0.15, [Amiga Game Manager Companion](tools/stick-manager/README.md) can do steps 2 and 3 for you. It needs the internet for that.

1. Start the Companion, click **Choose stick** and pick the formatted stick.
2. Click **Prepare this stick**, then **Prepare stick**.
3. When it says that your stick is ready, add your games in the Companion or go on with step 4.

It never formats a stick or replaces a file, and your own Workbench on the stick stays. If something is in the way, it says what, and changes nothing. If you don't see the button, Amiga Game Manager is already on the stick, or your computer doesn't see it as a USB stick. Then use the steps below.

## 2. Add Retro Games' WHDLoad package

The launcher needs this for WHDLoad, the Kickstarts and the list of games.

1. Download the [THEA1200 WHDLoad package](https://retrogames.biz/support/thea1200/whdload/) from Retro Games.
2. Unzip it to the top of the stick, not into a folder. The stick now has a folder called `THEA1200`.

The package may also make the folders `Games`, `Demos` and `Programs`. You can leave them empty.

On a Mac, unzipping usually makes a new folder on the Mac. Open that folder and copy what is **inside** it to the top of the stick. If the Mac asks whether to replace a folder on the stick, stop: **Replace** removes what was in it.

## 3. Add Amiga Game Manager

1. Download the [Amiga Game Manager zip](https://github.com/Alan-Mason/Amiga_Game_Manager/releases/latest/download/amiga-game-manager.zip).
2. Unzip it to the top of the same stick. If Windows asks about folders that already exist, let it merge them. On a Mac, copy what is inside the unzipped folder, as in step 2.

The top of the stick should now look like this. If you see one folder with all of this inside it, move its contents up to the top, or the launcher won't start.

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

- **WHDLoad games:** copy the `.lha` files into the folder `WHDLoad` at the top of the stick. Don't unpack them. The game itself must be in the file: the packages on whdload.de only install a game from its original disks.
- **Floppy games:** copy `.adf` files, or `.zip` files with an `.adf` inside, into `ADF`.
- **CD32 games:** make a folder `CD` at the top of the stick, and in it a folder for each game. Put the `.cue` there with all the files that belong to it (`.iso` or `.bin`, and often `.wav` music), or the `.iso` if there is no `.cue`. Unpack a `.zip` first. The Companion does all of that for you.
- **Games in a hard disk file (`.hdf`)**, such as those of AmigaVision and AGS: the Companion can copy the WHDLoad games out of it. Amiga Game Manager doesn't play from the `.hdf` itself.

You can use folders inside these. If a game has several disks, give them matching names, such as `Turrican (Disk 1 of 2).adf` and `Turrican (Disk 2 of 2).adf`, and they show as one game.

## 5. Get covers, screenshots and descriptions (optional)

[Amiga Game Manager Companion](tools/stick-manager/README.md), the program for [Windows](https://github.com/Alan-Mason/Amiga_Game_Manager/releases/latest/download/Amiga-Game-Manager-Companion-Windows.exe), [Mac](https://github.com/Alan-Mason/Amiga_Game_Manager/releases/latest/download/Amiga-Game-Manager-Companion-Mac.dmg) and [Linux](https://github.com/Alan-Mason/Amiga_Game_Manager/releases/latest/download/Amiga-Game-Manager-Companion-Linux.tar.gz), fetches covers, screenshots, dates and descriptions from the [LaunchBox Games Database](https://gamesdb.launchbox-app.com). It can also copy your games to the stick. Without it, double-click `Get covers and details.bat` on the stick in a Windows PC. That gets no screenshots.

## 6. Add a newer WHDLoad (optional)

Retro Games' package comes with WHDLoad 19.1, which works as it is. If you want a newer version:

1. Download `WHDLoad_usr.lha` from [whdload.de](https://whdload.de), the author's site.
2. Open it with a program that can unpack `.lha` files, such as [7-Zip](https://www.7-zip.org).
3. In the download, find the file `WHDLoad` in the folder `WHDLoad/C`. It has no extension.
4. Copy it into the folder `AGM Data/WHDLoad` on the stick. That folder is already there.

The launcher only uses this WHDLoad if it's in that folder and really is the WHDLoad program. Otherwise it uses the one in Retro Games' package. After you've played a WHDLoad game and left the launcher, `AGM Data/log.txt` on the stick names the newer version if it was used.

To go back, delete the file `WHDLoad` from `AGM Data/WHDLoad`. Keep the `THEA1200` folder either way, because the games need the other files in it.

## 7. Start the launcher

1. Eject the stick on your computer, for example with **Eject stick** in the Companion, then unplug it.
2. With the THEA1200 switched off, plug in the stick. Use only this one stick, and unplug any other USB drive, because the launcher may not start from a second one.
3. Switch the THEA1200 on, open **Media Access** and choose **Amiga Game Manager**.
4. Choose a game with Left and Right, and press **A** or **Enter** to play.

The first start can take a little longer while the THEA1200 prepares the stick. Don't switch off or pull the stick out while the drive light flashes. A WHDLoad game can also show a black screen for half a minute or more while it loads.

Press **HOME** on the gamepad to pause a game and return to the launcher. Press **F10** in the launcher for all the buttons.

## 8. Start it at power-on (optional)

In the THEA1200's own menu, set **Options > Device options > Boot mode** to **Workbench mode**. From the next power-on, the launcher starts by itself. To undo this, set it back to **Carousel mode**.

## Before you format the stick again

Your saved games are only on the stick. To keep everything, copy these to your PC first: `ADF`, `WHDLoad`, `CD`, `Covers`, and from `AGM Data` the folders `Game settings`, `Saved games`, `Saved disks`, `WHDLoad` and `Workbench` and the files `my games.txt`, `my names.txt` and `playtime.txt`. Some of them only exist once you've used them.

## Switching off

Press MENU or Esc, choose **Switch off** and press again to confirm. The launcher closes the stick and switches the THEA1200 off. Wait until the power light is off before you take the stick out. If it is still on after half a minute, use the power button.

You can also use the power button straight away. Switch the THEA1200 off while you see the list of games, not during a game, and after the drive light has stopped flashing. The launcher closes a FAT32 stick by itself when nothing is being saved. Without that, Windows asks to scan and fix the stick the next time you plug it in. If it still asks, let it: that is safe.

## If it doesn't work

- **The THEA1200 doesn't see the stick at all:** try the other USB port, then another stick, if you can one of a known brand. Some sticks work on a PC but not on the THEA1200. A stick can also lack a partition table, and formatting it in File Explorer doesn't add one.
- **Amiga Game Manager isn't in Media Access:** check that `Amiga Game Manager.adf` is at the top of the stick and not inside another folder.
- **The screen stays black, or the launcher doesn't start:** check that the files are at the top of the stick, as in step 3, that the folder `THEA1200` is there, and that no other USB stick or drive is plugged in.
- **The launcher shows no games:** check that they are in `WHDLoad`, `ADF` or `CD` at the top of the stick. CD32 games in a `.zip` have to be unpacked.
- **"The file is only an installer":** the `.lha` file is a package that installs the game from its original disks, and the game itself isn't in it. You need a file with the installed game.
- **A floppy game doesn't start:** choose it and hold **A** or **Enter** and try another Amiga model, or normal speed.
- **A CD32 game doesn't start:** hold **A** or **Enter** on it and try the other speed, **Extra memory** or **Start without the CD**. If a disc's own menu asks you to hold a button, keep holding it until the game appears.
- **Anything else:** `AGM Data/log.txt` on the stick says what happened. The log of the time before is in `AGM Data/log before.txt`. You can also ask in the [Facebook group](https://www.facebook.com/groups/amigagamemanager/).

To stop using the launcher, set **Boot mode** back to **Carousel mode**, switch the THEA1200 off and take the stick out.

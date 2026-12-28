"""Tries the program's window on a real desktop: python3 test/window.py PROGRAM PICTURES
It opens the window, checks that the page is in it, tries to close it during a copy (it must stay) and after it (it must
end), and saves pictures of the screen in the folder PICTURES. It makes its own folders, with 6 GB of empty "games"."""
import json, os, platform, shutil, subprocess, sys, tempfile, time, urllib.request

program, pictures = os.path.abspath(sys.argv[1]), os.path.abspath(sys.argv[2])
os.makedirs(pictures, exist_ok=True)
system, title = platform.system(), "Amiga Game Manager Companion"
top = tempfile.mkdtemp()
home, games, stick = (os.path.join(top, n) for n in ("home", "games", "stick"))
for d in (home, games, stick):
    os.mkdir(d)
for n in range(1, 4):
    with open(os.path.join(games, f"Zool{n}_v1.0_AGA.lha"), "wb") as f:
        f.truncate(2_000_000_000)
with open(os.path.join(home, "settings.json"), "w") as f:
    json.dump({"sources": [games], "stick": stick, "noCovers": True}, f)


def picture(name):
    file = os.path.join(pictures, f"{system}-{name}.png")
    if system == "Darwin":
        subprocess.run(["screencapture", "-x", file])
    elif system == "Windows":
        subprocess.run(["powershell", "-NoProfile", "-Command",
            "Add-Type -AssemblyName System.Windows.Forms, System.Drawing; $s=[Windows.Forms.Screen]::PrimaryScreen.Bounds; $b=New-Object Drawing.Bitmap $s.Width,$s.Height;"
            f"[Drawing.Graphics]::FromImage($b).CopyFromScreen(0,0,0,0,$b.Size); $b.Save('{file}')"])
    else:
        subprocess.run(["import", "-window", "root", file])


def close():
    if system == "Darwin":
        subprocess.run(["osascript", "-e", f'tell application "System Events" to tell (first process whose unix id is {p.pid}) to click (first button of window 1 whose subrole is "AXCloseButton")'], check=True)
    elif system == "Windows":
        import ctypes
        u = ctypes.windll.user32
        u.FindWindowW.restype = ctypes.c_void_p
        w = u.FindWindowW(None, title)
        assert w, "no window"
        u.PostMessageW(ctypes.c_void_p(w), 0x10, 0, 0)
    else:
        subprocess.run(["xdotool", "search", "--onlyvisible", "--name", title, "windowactivate", "--sync"], check=True)
        subprocess.run(["xdotool", "key", "alt+F4"], check=True)


def look(what, expected):
    """On a Mac, reads the window as a screen reader does."""
    if system != "Darwin":
        return
    s = f'tell application "System Events" to tell (first process whose unix id is {p.pid})\n' + """
        set o to "in the Dock: " & (not background only) & ", in front: " & frontmost & ", window: " & (name of window 1) & " " & (item 1 of (size of window 1 as list)) & "x" & (item 2 of (size of window 1 as list)) & ", menus: "
        repeat with m in menu bar items of menu bar 1
            set o to o & (name of m) & "; "
        end repeat
        repeat with e in (entire contents of window 1)
            try
                if role of e is "AXStaticText" then set o to o & linefeed & (value of e)
            end try
        end repeat
        return o
    end tell"""
    for _ in range(3):
        r = subprocess.run(["osascript", "-e", s], capture_output=True, text=True)
        if expected in r.stdout:
            break
        time.sleep(1)
    print(f"--- {what}:", " | ".join(r.stdout.split("\n"))[:900], r.stderr[:300], flush=True)
    assert expected in r.stdout, f"not in the window: {expected}"


def ask(path, data=None):
    r = urllib.request.Request(f"http://{host}/api/{path}", None if data is None else json.dumps(data).encode(), {"X-Key": key})
    return json.load(urllib.request.build_opener(urllib.request.ProxyHandler({})).open(r, timeout=20))


def wait(what, f, seconds=40):
    end = time.time() + seconds
    while time.time() < end:
        if f():
            print("ok:", what, flush=True)
            return
        time.sleep(0.3)
    picture("failed")
    sys.exit(f"FAILED: {what}")


p = subprocess.Popen([program], stdout=subprocess.PIPE, text=True, env={**os.environ, "STICKMANAGER_HOME": home, "STICKMANAGER_SHOWURL": "1"})
try:
    host, key = p.stdout.readline().strip().removeprefix("http://").split("/?k=")
    wait("the page is open", lambda: ask("state")["pages"] == 1)
    wait("the games are found", lambda: len(ask("games") or []) == 3)
    time.sleep(3)
    picture("1-open")
    look("open", "WHDLoad games")
    ask("copy", {"ids": [g["id"] for g in ask("games")], "covers": False})
    close()
    time.sleep(1)
    picture("2-closed-during-copy")
    look("closed during the copy", "still being copied")
    copied = lambda: sum(e.stat().st_size for e in os.scandir(os.path.join(stick, "WHDLoad")) if e.name.endswith(".lha"))
    print("copied when the window was closed:", copied(), "of 6000000000")
    assert p.poll() is None, "the program ended during a copy"
    wait("the copy is complete", lambda: copied() == 6_000_000_000, 120)
    time.sleep(2)
    picture("3-copied")
    assert p.poll() is None, "the program ended by itself"
    close()
    wait("closing the window ends the program", lambda: p.poll() is not None, 10)
    assert p.returncode == 0, p.returncode
finally:
    if p.poll() is None:
        p.kill()
    shutil.rmtree(top, ignore_errors=True)

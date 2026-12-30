"""Tries the program's window on a real desktop: python3 test/window.py PROGRAM PICTURES
It opens the window, checks that the page is in it, tries to close it during a copy (it must stay) and after it (it must
end), and saves pictures of the screen in the folder PICTURES. It makes its own folders, with 6 GB of empty "games"."""
import json, os, platform, shutil, subprocess, sys, tempfile, threading, time, urllib.request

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
        w = u.FindWindowW(title, title)  # the class too: Explorer keeps a hidden window with the same title
        assert w, "no window"
        u.PostMessageW(ctypes.c_void_p(w), 0x10, 0, 0)
    else:
        subprocess.run(["xdotool", "search", "--onlyvisible", "--name", title, "windowactivate", "--sync"], check=True)
        subprocess.run(["xdotool", "key", "alt+F4"], check=True)


def look(name, expected):
    """On a Mac, reads the text in the picture, so that the log shows what was on the screen."""
    if system != "Darwin":
        return
    r = subprocess.run(["osascript", "-e", f'tell application "System Events" to tell (first process whose unix id is {p.pid}) to get {{not background only, frontmost, name of window 1, size of window 1, name of menu bar items of menu bar 1}}'], capture_output=True, text=True)
    print("in the Dock, in front, window, size, menus:", r.stdout.strip(), r.stderr.strip())
    r = subprocess.run(["swift", os.path.join(os.path.dirname(os.path.abspath(__file__)), "read.swift"), os.path.join(pictures, f"{system}-{name}.png")], capture_output=True, text=True)
    print(f"--- {name}:", " | ".join(r.stdout.split("\n"))[:1500], r.stderr[:500], flush=True)
    assert expected in " ".join(r.stdout.split()), f"not on the screen: {expected}"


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


def copied():
    """The size of the games on the stick. One can be removed between finding it and asking for its size."""
    size = 0
    for e in os.scandir(os.path.join(stick, "WHDLoad")):
        try:
            size += e.stat().st_size if e.name.endswith(".lha") else 0
        except FileNotFoundError:
            pass
    return size


p = subprocess.Popen([program], stdout=subprocess.PIPE, text=True, env={**os.environ, "STICKMANAGER_HOME": home, "STICKMANAGER_SHOWURL": "1"})
try:
    host, key = p.stdout.readline().strip().removeprefix("http://").split("/?k=")
    wait("the page is open", lambda: ask("state")["pages"] == 1)
    wait("the games are found", lambda: len(ask("games") or []) == 3)
    time.sleep(3)
    picture("1-open")
    look("1-open", "WHDLoad games")
    if system == "Darwin":
        answer = []
        t = threading.Thread(target=lambda: answer.append(ask("browse", {"path": "add"})), daemon=True)
        t.start()
        time.sleep(4)
        picture("folder-window")
        look("folder-window", "Cancel")
        subprocess.run(["osascript", "-e", 'tell application "System Events" to key code 53'])  # Escape
        t.join(10)
        print("the folder window answered:", answer, flush=True)
        assert answer, "the folder window did not close"
    ask("copy", {"ids": [g["id"] for g in ask("games")], "covers": False})
    time.sleep(1)
    close()
    time.sleep(1)
    picture("2-closed-during-copy")
    look("2-closed-during-copy", "still being copied")
    print("copied when the window was closed:", copied(), "of 6000000000")
    assert p.poll() is None, "the program ended during a copy"
    wait("the copy is complete", lambda: copied() == 6_000_000_000, 120)
    time.sleep(2)
    picture("3-copied")
    wait("the copied games are listed as on the stick", lambda: all(g.get("stick") == "yes" for g in ask("games")))
    question = ask("unstick", {"ids": [g["id"] for g in ask("games")][:2]})
    assert len(question["games"]) == 2 and copied() == 6_000_000_000, "asking must not remove anything"
    ask("unstickNow", {"key": question["key"]})
    wait("two games are removed from the stick", lambda: copied() == 2_000_000_000)
    assert len(os.listdir(games)) == 3, "the games in the user's folder changed"
    wait("the list shows it", lambda: sum(g.get("stick") == "yes" for g in ask("games")) == 1)
    time.sleep(1)
    picture("4-removed")
    look("4-removed", "WHDLoad games 2")  # the message from 2 still covers the window about removing
    assert p.poll() is None, "the program ended by itself"
    close()
    wait("closing the window ends the program", lambda: p.poll() is not None, 10)
    assert p.returncode == 0, p.returncode
finally:
    if p.poll() is None:
        p.kill()
    shutil.rmtree(top, ignore_errors=True)

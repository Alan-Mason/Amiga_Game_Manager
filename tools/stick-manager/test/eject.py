"""Tries "Eject stick" with a stick made for it: python3 test/eject.py PROGRAM [TESTPROGRAM]
TESTPROGRAM carries the zip for the stick (see testzip.go). It tries "Prepare this stick" on Mac and Linux without asking GitHub
for the newest version, because GitHub limits how often the shared machines may ask.
Mac: a disk image. Linux: a disk of the kernel's scsi_debug module (needs root and udisks2). Windows: a virtual disk, which
counts as a fixed disk there, so the program must refuse it, and eject_windows_test.go tries the steps before the eject itself."""
import json, os, platform, subprocess, sys, tempfile, time, urllib.error, urllib.request

program, system = os.path.abspath(sys.argv[1]), platform.system()
top = tempfile.mkdtemp()
home, games = os.path.join(top, "home"), os.path.join(top, "games")
os.mkdir(home), os.mkdir(games)


def run(*a, **k):
    print("$", *a, flush=True)
    return subprocess.run(a, check=True, text=True, **k)


if system == "Darwin":
    run("hdiutil", "create", "-size", "64m", "-fs", "MS-DOS FAT32", "-layout", "MBRSPUD", "-volname", "EJECTTEST", os.path.join(top, "stick.dmg"))
    run("hdiutil", "attach", os.path.join(top, "stick.dmg"))
    stick = "/Volumes/EJECTTEST"
    run("diskutil", "info", stick)
elif system == "Linux":
    run("modprobe", "scsi_debug", "removable=1", "dev_size_mb=64")
    time.sleep(2)
    disk = next("/dev/" + d for d in os.listdir("/sys/block") if d.startswith("sd") and "scsi_debug" in open(f"/sys/block/{d}/device/model").read())
    run("sfdisk", disk, input="type=c\n")
    time.sleep(2)
    run("mkfs.vfat", "-n", "EJECTTEST", disk + "1")
    time.sleep(2)
    said = run("udisksctl", "mount", "-b", disk + "1", stdout=subprocess.PIPE).stdout  # as desktops do: the folder goes with the stick
    print(said)
    stick = said.strip().split(" at ", 1)[1].rstrip(".")
else:
    vhd, script = os.path.join(top, "stick.vhd"), os.path.join(top, "make.txt")
    with open(script, "w") as f:
        f.write(f'create vdisk file="{vhd}" maximum=64\nselect vdisk file="{vhd}"\nattach vdisk\ncreate partition primary\nformat fs=fat32 label=EJECTTEST quick\nassign letter=V\n')
    run("diskpart", "/s", script)
    stick = "V:\\"

os.mkdir(os.path.join(stick, "WHDLoad"))
for d in (games, os.path.join(stick, "WHDLoad")):
    with open(os.path.join(d, "Zool_v1.0.lha"), "wb") as f:
        f.write(b"game" * 1000)
with open(os.path.join(home, "settings.json"), "w") as f:
    json.dump({"sources": [games], "stick": stick, "noUpdates": True}, f)


def start(which):
    global p, host, key
    p = subprocess.Popen([which], stdout=subprocess.PIPE, text=True, env={**os.environ, "STICKMANAGER_HOME": home, "STICKMANAGER_NOPAGE": "1"})
    host, key = p.stdout.readline().strip().removeprefix("http://").split("/?k=")
    for _ in range(60):
        if on_stick() == ["yes"]:
            break
        time.sleep(0.5)
    assert on_stick() == ["yes"], ask("games")


def ask(path, data=None):
    r = urllib.request.Request(f"http://{host}/api/{path}", None if data is None else json.dumps(data).encode(), {"X-Key": key})
    try:
        return json.load(urllib.request.build_opener(urllib.request.ProxyHandler({})).open(r, timeout=90))
    except urllib.error.HTTPError as e:
        return json.load(e)


def on_stick():
    return [g.get("stick", "") for g in ask("games") or []]


p = None
try:
    start(program if system == "Windows" else os.path.abspath(sys.argv[2]))
    if system == "Windows":  # here only the parts that need no stick
        assert not ask("state")["stick"]["canPrepare"] and "isn't a USB stick" in ask("prepare", {})["error"]
        run("go", "test", "-count=1", "-v", "-run", "Prepare|Format", ".", env={**os.environ, "STICKMANAGER_TESTDRIVE": stick})
    else:  # with the real package of Retro Games
        assert ask("state")["stick"]["canPrepare"], ask("state")
        answer = ask("prepare", {})
        now = ask("state")["stick"]
        print("prepared:", answer, now, sorted(os.listdir(stick)))
        assert now["version"] == answer and now["launcher"] and now["package"] and not now["canPrepare"]
        assert os.path.getsize(os.path.join(stick, "WHDLoad", "Zool_v1.0.lha")) == 4000
        p.kill()
        p.wait()
        start(program)
    can = ask("state")["stick"]["canEject"]
    if system == "Windows":
        answer = ask("eject", {})
        print(can, answer)
        assert not can and "isn't a USB stick" in answer["error"]
        run("go", "test", "-count=1", "-v", "-run", "TestRelease", ".", env={**os.environ, "STICKMANAGER_TESTDRIVE": stick})
    else:
        assert can, "the button doesn't show"
        with open(os.path.join(stick, "open.txt"), "w") as f:  # another program uses the stick
            f.write("x")
            f.flush()
            start = time.time()
            answer = ask("eject", {})
            print("in use:", answer, "after", round(time.time() - start, 1), "seconds")
            assert "still in use" in answer["error"] and os.path.ismount(stick)
        answer = ask("eject", {})
        print("free:", answer)
        assert answer is True and not os.path.ismount(stick)
        assert not ask("state")["stick"]["ok"] and on_stick() == [""], "the page would still show the stick"
        assert "isn't there" in ask("eject", {})["error"]
        if system == "Darwin":
            run("hdiutil", "attach", os.path.join(top, "stick.dmg"))
            for _ in range(20):
                if on_stick() == ["yes"]:
                    break
                time.sleep(0.5)
            assert on_stick() == ["yes"], ("the stick is back, but the program didn't notice", ask("state")["stick"], os.listdir(stick))
            for _ in range(5):  # a Mac looks through a new disk itself first
                answer = ask("eject", {})
                print("again:", answer)
                if answer is True or "still in use" not in answer["error"]:
                    break
                time.sleep(2)
            assert answer is True
            print("ok: put in again")
    print("ok: eject")
finally:
    if p:
        p.kill()

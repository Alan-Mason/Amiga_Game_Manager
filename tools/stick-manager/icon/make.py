# Draws the icon files from the two .svg files. Called by make.sh.
import os
import struct
from playwright.sync_api import sync_playwright

png = {}
with sync_playwright() as p:
    b = p.chromium.launch(executable_path=os.environ.get("CHROME"))
    for n in (16, 20, 24, 32, 40, 48, 64, 128, 256, 512, 1024):
        svg = open("icon-small.svg" if n <= 32 else "icon.svg").read().replace("<svg ", f'<svg width="{n}" height="{n}" style="display:block" ', 1)
        page = b.new_page(viewport={"width": n, "height": n})
        page.set_content('<body style="margin:0;background:transparent">' + svg)
        png[n] = page.screenshot(omit_background=True)
        page.close()
    b.close()
open("icon.png", "wb").write(png[256])

sizes = (16, 20, 24, 32, 40, 48, 64, 256)
head, at = struct.pack("<3H", 0, 1, len(sizes)), 6 + 16 * len(sizes)
for n in sizes:
    head += struct.pack("<4B2H2I", n % 256, n % 256, 0, 0, 1, 32, len(png[n]), at)
    at += len(png[n])
open("icon.ico", "wb").write(head + b"".join(png[n] for n in sizes))

parts = b""
for kind, n in ((b"icp4", 16), (b"icp5", 32), (b"ic11", 32), (b"ic12", 64), (b"ic07", 128), (b"ic13", 256), (b"ic08", 256), (b"ic14", 512), (b"ic09", 512), (b"ic10", 1024)):
    parts += kind + struct.pack(">I", len(png[n]) + 8) + png[n]
open("icon.icns", "wb").write(b"icns" + struct.pack(">I", len(parts) + 8) + parts)

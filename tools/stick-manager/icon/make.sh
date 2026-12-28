#!/bin/sh
# Only after a change to the logo. Needs Python with Playwright (CHROME=path for a browser of your own), and Go.
set -e
cd "$(dirname "$0")"
python3 make.py
cd ..
N="Amiga Game Manager Companion"
go run github.com/tc-hib/go-winres@v0.3.3 simply --arch amd64 --manifest gui --icon icon/icon.ico --product-name "$N" --file-description "$N" --original-filename "$N.exe"

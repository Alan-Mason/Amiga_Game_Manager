@echo off
title Get covers and details
if not exist "%~dp0AGM Data\Get covers and details.ps1" echo Keep this file at the top of the USB stick, next to the AGM Data folder.& pause & exit /b 1
powershell.exe -NoProfile -ExecutionPolicy Bypass -File "%~dp0AGM Data\Get covers and details.ps1"
echo.
pause

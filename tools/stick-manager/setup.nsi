; The Windows installer: for this user only, so Windows doesn't ask for an administrator.
; makensis -DV=0.8 setup.nsi, after build.sh made out/win
Unicode true
!include MUI2.nsh
!define N "Amiga Game Manager Companion"
!define REG "Software\Microsoft\Windows\CurrentVersion\Uninstall\${N}"
Name "${N}"
OutFile "out/${N} Setup ${V}.exe"
InstallDir "$LOCALAPPDATA\Programs\${N}"
InstallDirRegKey HKCU "${REG}" "InstallLocation"
RequestExecutionLevel user
SetCompressor /SOLID lzma
ManifestDPIAware true
BrandingText " "
VIProductVersion "${V}.0.0"
VIAddVersionKey ProductName "${N}"
VIAddVersionKey FileDescription "${N} Setup"
VIAddVersionKey FileVersion "${V}"
VIAddVersionKey ProductVersion "${V}"
VIAddVersionKey LegalCopyright "(C) 2026 Alan-Mason. GPL-3.0"

!define MUI_ICON "icon/icon.ico"
!define MUI_UNICON "icon/icon.ico"
!define MUI_WELCOMEFINISHPAGE_BITMAP "icon/setup.bmp"
!define MUI_ABORTWARNING
!define MUI_WELCOMEPAGE_TEXT "This installs ${N} ${V}, which copies Amiga games from your computer to the USB stick for Amiga Game Manager.$\r$\n$\r$\nChoose Next to continue."
!define MUI_COMPONENTSPAGE_NODESC
!define MUI_FINISHPAGE_RUN "$INSTDIR\${N}.exe"
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_COMPONENTS
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"

; Windows can't replace or delete a program that runs, but can rename it. In a browser it runs on for a minute after its page closes.
!macro moveAside
	Delete "$INSTDIR\old-*.exe"
	${If} ${FileExists} "$INSTDIR\${N}.exe"
		ClearErrors
		Delete "$INSTDIR\${N}.exe"
		${If} ${Errors}
			System::Call "kernel32::GetTickCount()i.r0"
			Rename "$INSTDIR\${N}.exe" "$INSTDIR\old-$0.exe"
		${EndIf}
	${EndIf}
!macroend

Section "${N}"
	SectionIn RO
	; until 0.8 it was called Game Launcher Stick Manager. Its uninstaller keeps the settings.
	ReadRegStr $1 HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\Game Launcher Stick Manager" "InstallLocation"
	${If} $1 != ""
	${AndIf} ${FileExists} "$1\Uninstall.exe"
		ExecWait '"$1\Uninstall.exe" /S _?=$1'
		Delete "$1\Uninstall.exe"
		RMDir "$1"
	${EndIf}
	RMDir "$LOCALAPPDATA\Programs\Game Launcher Stick Manager" ; an update to 0.9 could leave it, empty
	SetOutPath "$INSTDIR"
	!insertmacro moveAside
	File "out/win/${N}.exe"
	File "out/win/READ ME.txt"
	File "out/win/LICENSE.txt"
	WriteUninstaller "$INSTDIR\Uninstall.exe"
	CreateShortcut "$SMPROGRAMS\${N}.lnk" "$INSTDIR\${N}.exe"
	WriteRegStr HKCU "${REG}" "DisplayName" "${N}"
	WriteRegStr HKCU "${REG}" "DisplayVersion" "${V}"
	WriteRegStr HKCU "${REG}" "DisplayIcon" "$INSTDIR\${N}.exe"
	WriteRegStr HKCU "${REG}" "InstallLocation" "$INSTDIR"
	WriteRegStr HKCU "${REG}" "UninstallString" '"$INSTDIR\Uninstall.exe"'
	WriteRegStr HKCU "${REG}" "QuietUninstallString" '"$INSTDIR\Uninstall.exe" /S'
	WriteRegDWORD HKCU "${REG}" "NoModify" 1
	WriteRegDWORD HKCU "${REG}" "NoRepair" 1
	SectionGetSize 0 $0
	WriteRegDWORD HKCU "${REG}" "EstimatedSize" $0
SectionEnd

Section "Desktop shortcut"
	CreateShortcut "$DESKTOP\${N}.lnk" "$INSTDIR\${N}.exe"
SectionEnd

Section "Uninstall"
	!insertmacro moveAside
	${If} ${FileExists} "$INSTDIR\old-*.exe" ; still running: out of the way, so that the folder can go
		System::Call "kernel32::GetTickCount()i.r0"
		FindFirst $1 $2 "$INSTDIR\old-*.exe"
		${DoWhile} $2 != ""
			Rename "$INSTDIR\$2" "$TEMP\$0-$2"
			FindNext $1 $2
		${Loop}
		FindClose $1
	${EndIf}
	Delete "$INSTDIR\READ ME.txt"
	Delete "$INSTDIR\LICENSE.txt"
	Delete "$INSTDIR\Uninstall.exe"
	RMDir "$INSTDIR" ; only when empty
	Delete "$SMPROGRAMS\${N}.lnk"
	Delete "$DESKTOP\${N}.lnk"
	DeleteRegKey HKCU "${REG}"
	${If} ${FileExists} "$APPDATA\${N}\*.*"
		MessageBox MB_YESNO|MB_ICONQUESTION|MB_DEFBUTTON2 "Also remove your settings, the remembered list of games and the kept pictures?$\r$\n$\r$\nYour games and your USB stick are not touched." /SD IDNO IDNO keep
		; only what the program makes
		Delete "$APPDATA\${N}\settings.json"
		Delete "$APPDATA\${N}\games.json"
		Delete "$APPDATA\${N}\zips.json"
		Delete "$APPDATA\${N}\names.json"
		Delete "$APPDATA\${N}\details-1.json"
		Delete "$APPDATA\${N}\Metadata.zip"
		Delete "$APPDATA\${N}\*.new"
		Delete "$APPDATA\${N}\pictures\*.jpg"
		Delete "$APPDATA\${N}\pictures\*.new"
		RMDir "$APPDATA\${N}\pictures"
		RMDir /r "$APPDATA\${N}\window" ; made by WebView2, for the program's window
		RMDir "$APPDATA\${N}"
		keep:
	${EndIf}
SectionEnd

Unicode true
!include "MUI2.nsh"
!define KEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\QuietMove"
Name "Quiet Move"
OutFile "${OUTPUT}"
InstallDir "$LOCALAPPDATA\Programs\QuietMove"
RequestExecutionLevel user
SetCompressor /SOLID lzma
!define MUI_ICON "cmd/quietmove/icons/logo.ico"
!define MUI_UNICON "cmd/quietmove/icons/logo.ico"
!define MUI_ABORTWARNING
!define MUI_FINISHPAGE_RUN "$INSTDIR\QuietMove.exe"
!define MUI_WELCOMEPAGE_TEXT "Install Quiet Move ${VERSION} for your Windows account.$\r$\n$\r$\nSave your work before continuing. If Quiet Move is running, Setup will ask to close it."
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"

Section
  ; Never offer Ignore for a required file, even if the app restarts after the check.
  AllowSkipFiles off
  IfFileExists "$INSTDIR\QuietMove.exe" 0 install
  InitPluginsDir
  File "/oname=$PLUGINSDIR\Upgrade.exe" "${SOURCE}/Upgrade.exe"
  StrCpy $1 0
  IfSilent check
  StrCpy $1 $HWNDPARENT
check:
  ClearErrors
  ExecWait '"$PLUGINSDIR\Upgrade.exe" "$INSTDIR\QuietMove.exe" "$1"' $0
  IfErrors locked
  StrCmp $0 0 install
  StrCmp $0 2 cancel
locked:
  MessageBox MB_RETRYCANCEL|MB_ICONEXCLAMATION "Setup cannot replace Quiet Move yet. Close any open Quiet Move windows or choose Quit Quiet Move from its tray menu, then retry. If it is already closed, check write access to the installation folder." /SD IDCANCEL IDRETRY check
cancel:
  SetErrorLevel 2
  Quit
install:
  SetOutPath "$INSTDIR"
  File "${SOURCE}/QuietMove.exe"
  File "${SOURCE}/START-HERE.txt"
  File "${SOURCE}/NOTICES.txt"
  WriteUninstaller "$INSTDIR\Uninstall.exe"
  CreateShortcut "$SMPROGRAMS\Quiet Move.lnk" "$INSTDIR\QuietMove.exe"
  WriteRegStr HKCU "${KEY}" "DisplayName" "Quiet Move"
  WriteRegStr HKCU "${KEY}" "DisplayVersion" "${VERSION}"
  WriteRegStr HKCU "${KEY}" "DisplayIcon" "$INSTDIR\QuietMove.exe"
  WriteRegStr HKCU "${KEY}" "UninstallString" '"$INSTDIR\Uninstall.exe"'
  WriteRegDWORD HKCU "${KEY}" "NoModify" 1
  WriteRegDWORD HKCU "${KEY}" "NoRepair" 1
SectionEnd

Section "Uninstall"
  Delete "$INSTDIR\QuietMove.exe"
  IfFileExists "$INSTDIR\QuietMove.exe" 0 +3
    MessageBox MB_OK "Quit Quiet Move in the system tray first." /SD IDOK
    Abort
  Delete "$INSTDIR\NOTICES.txt"
  Delete "$INSTDIR\START-HERE.txt"
  Delete "$SMPROGRAMS\Quiet Move.lnk"
  DeleteRegKey HKCU "${KEY}"
  Delete "$INSTDIR\Uninstall.exe"
  RMDir "$INSTDIR"
SectionEnd

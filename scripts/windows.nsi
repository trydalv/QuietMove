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
!define MUI_WELCOMEPAGE_TEXT "Install Quiet Move ${VERSION} for your Windows account.$\r$\n$\r$\nIf Quiet Move is already running, quit it from the system tray before continuing."
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"

Section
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

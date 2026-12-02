Unicode true
SetCompressor /SOLID lzma
!include "MUI2.nsh"
!include "LogicLib.nsh"
!include "WinVer.nsh"
!include "x64.nsh"

!define APP "Call Counter"
!define EXE "CallCounter.exe"
!define EDITOR "Miguel Bigott"
!define UNINST "Software\Microsoft\Windows\CurrentVersion\Uninstall\${APP}"
!define INNO "Software\Microsoft\Windows\CurrentVersion\Uninstall\{4B797437-27B6-472E-95C3-CD55D96EBA50}_is1"
!define WEBVIEW "Software\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}"

!macro ActualizarIcono RUTA
  ; SHCNE_UPDATEITEM con SHCNF_PATHW para actualizar solo los recursos de Call Counter.
  System::Call 'shell32::SHChangeNotify(i 0x2000, i 0x5, w "${RUTA}", p 0)'
!macroend

Name "${APP}"
OutFile "..\dist\CallCounter-Setup-${VERSION}-windows-x64.exe"
InstallDir "$LOCALAPPDATA\Programs\${APP}"
RequestExecutionLevel user
ManifestDPIAware true
BrandingText "${APP} ${VERSION}"
VIProductVersion "${VERSION}.0"
VIAddVersionKey /LANG=1034 "ProductName" "${APP}"
VIAddVersionKey /LANG=1034 "FileDescription" "Instalador de ${APP}"
VIAddVersionKey /LANG=1034 "FileVersion" "${VERSION}"
VIAddVersionKey /LANG=1034 "ProductVersion" "${VERSION}"
VIAddVersionKey /LANG=1034 "LegalCopyright" "© 2026 ${EDITOR}"
VIAddVersionKey /LANG=1034 "CompanyName" "${EDITOR}"

!define MUI_ICON "app.ico"
!define MUI_UNICON "app.ico"
!define MUI_WELCOMEFINISHPAGE_BITMAP "lateral.bmp"
!define MUI_WELCOMEFINISHPAGE_BITMAP_STRETCH AspectFitHeight
!define MUI_ABORTWARNING

!define MUI_WELCOMEPAGE_TITLE "Instalar ${APP}"
!define MUI_WELCOMEPAGE_TEXT "Registra tus llamadas y consulta tus estadísticas en una aplicación de Windows.$\r$\n$\r$\nSi ya usas Call Counter, tus llamadas y tu tema se conservarán."
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_INSTFILES

!define MUI_FINISHPAGE_RUN
!define MUI_FINISHPAGE_RUN_TEXT "Abrir ${APP}"
!define MUI_FINISHPAGE_RUN_FUNCTION AbrirApp
!define MUI_FINISHPAGE_SHOWREADME
!define MUI_FINISHPAGE_SHOWREADME_TEXT "Crear acceso directo en el escritorio"
!define MUI_FINISHPAGE_SHOWREADME_FUNCTION CrearAccesoEscritorio
!insertmacro MUI_PAGE_FINISH

!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "Spanish"

Function .onInit
  ${IfNot} ${AtLeastWin10}
  ${OrIfNot} ${RunningX64}
    MessageBox MB_ICONSTOP "Call Counter requiere Windows 10 u 11 de 64 bits." /SD IDOK
    SetErrorLevel 1
    Quit
  ${EndIf}
  SetShellVarContext current
  SetRegView 64
FunctionEnd

Function un.onInit
  SetShellVarContext current
  SetRegView 64
FunctionEnd

Function AbrirApp
  SetOutPath "$INSTDIR"
  Exec '"$INSTDIR\${EXE}"'
FunctionEnd

Function CrearAccesoEscritorio
  CreateShortcut "$DESKTOP\${APP}.lnk" "$INSTDIR\${EXE}" "" "$INSTDIR\${EXE}" 0
  !insertmacro ActualizarIcono "$DESKTOP\${APP}.lnk"
FunctionEnd

Function VersionWebView
  SetRegView 32
  ReadRegStr $0 HKLM "${WEBVIEW}" "pv"
  ${If} $0 == ""
  ${OrIf} $0 == "0.0.0.0"
    ReadRegStr $0 HKCU "${WEBVIEW}" "pv"
  ${EndIf}
  SetRegView 64
FunctionEnd

Function AsegurarWebView
  Call VersionWebView
  ${If} $0 == ""
  ${OrIf} $0 == "0.0.0.0"
    DetailPrint "Instalando Microsoft Edge WebView2…"
    InitPluginsDir
    File /oname=$PLUGINSDIR\MicrosoftEdgeWebview2Setup.exe "..\dist\MicrosoftEdgeWebview2Setup.exe"
    ExecWait '"$PLUGINSDIR\MicrosoftEdgeWebview2Setup.exe" /silent /install' $1
    Call VersionWebView
    ${If} $0 == ""
    ${OrIf} $0 == "0.0.0.0"
      MessageBox MB_ICONSTOP "No se pudo instalar Microsoft Edge WebView2. Conéctate a Internet y vuelve a ejecutar el instalador." /SD IDOK
      SetErrorLevel 1
      Abort
    ${EndIf}
  ${EndIf}
FunctionEnd

!macro CerrarApp
  InitPluginsDir
  File /oname=$PLUGINSDIR\cerrar-app.ps1 "cerrar-app.ps1"
  System::Call 'kernel32::SetEnvironmentVariableW(w "CALL_COUNTER_UPGRADE_EXE", w "$INSTDIR\${EXE}") i.r0'
  System::Call 'kernel32::SetEnvironmentVariableW(w "CALL_COUNTER_UPGRADE_SCRIPT", w "$PLUGINSDIR\cerrar-app.ps1") i.r1'
  ${If} $0 != 0
  ${AndIf} $1 != 0
    ; NSIS es de 32 bits. Sysnative permite leer la ruta del proceso Go de 64 bits.
    nsExec::ExecToStack /TIMEOUT=15000 '"$WINDIR\Sysnative\WindowsPowerShell\v1.0\powershell.exe" -NoProfile -NonInteractive -Command "& ([scriptblock]::Create([IO.File]::ReadAllText($$env:CALL_COUNTER_UPGRADE_SCRIPT)))"'
    Pop $0
    Pop $1
  ${Else}
    StrCpy $0 "error"
  ${EndIf}
  ${If} $0 != "0"
    MessageBox MB_ICONSTOP "Cierra Call Counter y vuelve a ejecutar el asistente." /SD IDOK
    SetErrorLevel 1
    Abort
  ${EndIf}
!macroend

Section "Instalar"
  Call AsegurarWebView
  !insertmacro CerrarApp

  SetOutPath "$INSTDIR"
  ClearErrors
  File "..\dist\${EXE}"
  File "..\dist\LICENCIAS-TERCEROS.txt"
  WriteUninstaller "$INSTDIR\Desinstalar.exe"
  ${If} ${Errors}
    MessageBox MB_ICONSTOP "No se pudo actualizar Call Counter. Cierra la aplicación y vuelve a ejecutar el instalador." /SD IDOK
    SetErrorLevel 1
    Abort
  ${EndIf}
  CreateShortcut "$SMPROGRAMS\${APP}.lnk" "$INSTDIR\${EXE}" "" "$INSTDIR\${EXE}" 0
  !insertmacro ActualizarIcono "$INSTDIR\${EXE}"
  !insertmacro ActualizarIcono "$SMPROGRAMS\${APP}.lnk"
  ${If} ${Silent}
    Call CrearAccesoEscritorio
  ${ElseIf} ${FileExists} "$DESKTOP\${APP}.lnk"
    Call CrearAccesoEscritorio
  ${EndIf}

  CreateDirectory "$LOCALAPPDATA\${APP}"
  ${IfNot} ${FileExists} "$LOCALAPPDATA\${APP}\llamadas.json"
  ${AndIf} ${FileExists} "$EXEDIR\llamadas.json"
    CopyFiles /SILENT "$EXEDIR\llamadas.json" "$LOCALAPPDATA\${APP}"
  ${EndIf}
  ${IfNot} ${FileExists} "$LOCALAPPDATA\${APP}\llamadas.json.tema"
  ${AndIf} ${FileExists} "$EXEDIR\llamadas.json.tema"
    CopyFiles /SILENT "$EXEDIR\llamadas.json.tema" "$LOCALAPPDATA\${APP}"
  ${EndIf}

  WriteRegStr HKCU "${UNINST}" "DisplayName" "${APP}"
  WriteRegStr HKCU "${UNINST}" "DisplayVersion" "${VERSION}"
  WriteRegStr HKCU "${UNINST}" "Publisher" "${EDITOR}"
  WriteRegStr HKCU "${UNINST}" "DisplayIcon" "$INSTDIR\${EXE}"
  WriteRegStr HKCU "${UNINST}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKCU "${UNINST}" "UninstallString" '"$INSTDIR\Desinstalar.exe"'
  WriteRegStr HKCU "${UNINST}" "QuietUninstallString" '"$INSTDIR\Desinstalar.exe" /S'
  WriteRegStr HKCU "${UNINST}" "URLInfoAbout" "https://github.com/MiguelBigott/call-counter"
  WriteRegDWORD HKCU "${UNINST}" "NoModify" 1
  WriteRegDWORD HKCU "${UNINST}" "NoRepair" 1

  ; Retira el desinstalador de Inno solo si pertenece a esta misma instalación.
  ReadRegStr $0 HKCU "${INNO}" "InstallLocation"
  ${If} $0 == "$INSTDIR"
  ${OrIf} $0 == "$INSTDIR\"
    Delete "$INSTDIR\unins000.exe"
    Delete "$INSTDIR\unins000.dat"
    Delete "$INSTDIR\unins000.msg"
    Delete "$INSTDIR\CallCounter.ico"
    DeleteRegKey HKCU "${INNO}"
  ${EndIf}
SectionEnd

Section "Uninstall"
  !insertmacro CerrarApp
  Delete "$INSTDIR\${EXE}"
  Delete "$INSTDIR\LICENCIAS-TERCEROS.txt"
  Delete "$INSTDIR\Desinstalar.exe"
  RMDir "$INSTDIR"
  Delete "$DESKTOP\${APP}.lnk"
  Delete "$SMPROGRAMS\${APP}.lnk"
  DeleteRegKey HKCU "${UNINST}"
SectionEnd

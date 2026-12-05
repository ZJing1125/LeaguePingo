Unicode true
Name "LeaguePingo synthetic NSIS policy test"
OutFile "@BINARY@"
RequestExecutionLevel user
!addincludedir "@INCLUDE_DIR@"
!addplugindir /x86-unicode "@PLUGIN_DIR@"
!include LogicLib.nsh
!include FileFunc.nsh
!include "@STDUTILS@"
!include "@NSPROCESS@"
!define INSTALL_REGISTRY_KEY "@INSTALL_KEY@"
Var installMode
Var probeMode
!include "@POLICY@"
Function .onInit
  StrCpy $installMode "CurrentUser"
  SetShellVarContext current
  !insertmacro customInit
FunctionEnd
Section
  !insertmacro customCheckAppRunning
  SetOutPath $INSTDIR
  ClearErrors
  ${GetParameters} $R0
  ${GetOptions} $R0 "--probe-mode=" $probeMode
  ${If} $probeMode != "missing-copy"
    CopyFiles /SILENT "$EXEPATH" "$LOCALAPPDATA\${APP_INSTALLER_STORE_FILE}"
  ${EndIf}
  ${If} $probeMode == "corrupt"
    FileOpen $R0 "$LOCALAPPDATA\${APP_INSTALLER_STORE_FILE}" w
    FileWrite $R0 "tampered fixture"
    FileClose $R0
  ${ElseIf} $probeMode == "bad-owner"
    WriteINIStr "$LOCALAPPDATA\${LP_CACHE_DIR}\${LP_CACHE_OWNER}" Candidate AppId "fixture.invalid"
  ${ElseIf} $probeMode == "extra-file"
    FileOpen $R0 "$LOCALAPPDATA\${LP_CACHE_DIR}\keep.txt" w
    FileWrite $R0 "preserve cache note"
    FileClose $R0
  ${EndIf}
  !insertmacro customInstall
  FileOpen $R0 "$INSTDIR\completed.txt" w
  FileWrite $R0 "synthetic policy reached payload"
  FileClose $R0
SectionEnd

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
  ClearErrors
  ${GetParameters} $R0
  ${GetOptions} $R0 "--probe-mode=" $probeMode
  ${If} ${Errors}
    SetErrorLevel 34
    Quit
  ${EndIf}
  ${If} $probeMode != "normal"
  ${AndIf} $probeMode != "corrupt"
  ${AndIf} $probeMode != "badowner"
  ${AndIf} $probeMode != "missingcopy"
  ${AndIf} $probeMode != "extrafile"
  ${AndIf} $probeMode != "abandon"
  ${AndIf} $probeMode != "hold"
    SetErrorLevel 34
    Quit
  ${EndIf}
  !insertmacro customCheckAppRunning
  SetOutPath $INSTDIR
  ${If} $probeMode != "missingcopy"
    CopyFiles /SILENT "$EXEPATH" "$LOCALAPPDATA\${APP_INSTALLER_STORE_FILE}"
  ${EndIf}
  ${If} $probeMode == "corrupt"
    FileOpen $R0 "$LOCALAPPDATA\${APP_INSTALLER_STORE_FILE}" w
    FileWrite $R0 "tampered fixture"
    FileClose $R0
  ${ElseIf} $probeMode == "badowner"
    WriteINIStr "$LOCALAPPDATA\${LP_CACHE_DIR}\${LP_CACHE_OWNER}" Candidate AppId "fixture.invalid"
  ${ElseIf} $probeMode == "extrafile"
    FileOpen $R0 "$LOCALAPPDATA\${LP_CACHE_DIR}\keep.txt" w
    FileWrite $R0 "preserve cache note"
    FileClose $R0
  ${EndIf}
  ${If} $probeMode == "abandon"
    SetErrorLevel 35
    Quit
  ${EndIf}
  ${If} $probeMode == "hold"
    FileOpen $R0 "$INSTDIR\active.txt" w
    FileWrite $R0 "lease held by native installer"
    FileClose $R0
    StrCpy $R2 600
    candidate_wait_release:
      IfFileExists "$INSTDIR\release.txt" candidate_release
      Sleep 50
      IntOp $R2 $R2 - 1
      IntCmp $R2 0 candidate_release candidate_release candidate_wait_release
    candidate_release:
    SetErrorLevel 35
    Quit
  ${EndIf}
  !insertmacro customInstall
  FileOpen $R0 "$INSTDIR\completed.txt" w
  FileWrite $R0 "synthetic policy reached payload"
  FileClose $R0
SectionEnd

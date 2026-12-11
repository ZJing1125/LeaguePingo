; The candidate has no updater. Keep the upstream copy in a reserved namespace,
; verify its bytes, then remove only that copy and our ownership marker.
!define LP_CACHE_ROOT "@CACHE_ROOT@"
!define LP_CACHE_DIR "@CACHE_DIR@"
!define LP_CACHE_OWNER "@OWNER_FILE@"
!define LP_CACHE_LEASE "@LEASE_FILE@"
!ifdef APP_INSTALLER_STORE_FILE
  !undef APP_INSTALLER_STORE_FILE
!endif
!define APP_INSTALLER_STORE_FILE "${LP_CACHE_DIR}\installer.exe"

!ifndef BUILD_UNINSTALLER
Var candidateCacheHash
Var candidateCacheLease

!macro CandidateCachePaths
  !insertmacro CandidateNoLink "$LOCALAPPDATA"
  !insertmacro CandidateNoLink "$LOCALAPPDATA\${LP_CACHE_ROOT}"
  !insertmacro CandidateNoLink "$LOCALAPPDATA\${LP_CACHE_DIR}"
!macroend

!macro CandidateCacheBegin
  !insertmacro CandidateCachePaths
  ${StdUtils.HashFile} $candidateCacheHash "SHA2-256" "$EXEPATH"
  StrLen $0 $candidateCacheHash
  ${If} $0 != 64
    !insertmacro CandidateReject 33 "无法核验候选安装器，已停止安装。"
  ${EndIf}
  ClearErrors
  CreateDirectory "$LOCALAPPDATA\${LP_CACHE_ROOT}"
  ${If} ${Errors}
    !insertmacro CandidateReject 33 "无法准备候选安装缓存，已停止安装。"
  ${EndIf}
  !insertmacro CandidateCachePaths
  ; CreateDirectoryW refuses an existing leaf, including an empty directory.
  System::Call 'kernel32::CreateDirectoryW(w "$LOCALAPPDATA\${LP_CACHE_DIR}", p 0) i.r0'
  ${If} $0 == 0
    !insertmacro CandidateReject 33 "候选安装缓存已存在或不可用，已停止安装。"
  ${EndIf}
  ; Hold an exclusive file handle for the whole install, including failure
  ; paths. Windows releases the handle on process exit; the empty file stays
  ; as evidence. Explicit recovery must acquire the same file exclusively.
  System::Call 'kernel32::CreateFileW(w "$LOCALAPPDATA\${LP_CACHE_DIR}\${LP_CACHE_LEASE}", i 0xC0000000, i 0, p 0, i 1, i 0x80, p 0) p.r0'
  StrCpy $candidateCacheLease $0
  ${If} $candidateCacheLease == -1
    !insertmacro CandidateReject 33 "无法锁定候选安装缓存，已停止安装。"
  ${EndIf}
  ClearErrors
  WriteINIStr "$LOCALAPPDATA\${LP_CACHE_DIR}\${LP_CACHE_OWNER}" Candidate Protocol "@PROTOCOL@"
  WriteINIStr "$LOCALAPPDATA\${LP_CACHE_DIR}\${LP_CACHE_OWNER}" Candidate AppId "@APP_ID@"
  WriteINIStr "$LOCALAPPDATA\${LP_CACHE_DIR}\${LP_CACHE_OWNER}" Candidate Commit "@COMMIT@"
  WriteINIStr "$LOCALAPPDATA\${LP_CACHE_DIR}\${LP_CACHE_OWNER}" Candidate InstallerHash "$candidateCacheHash"
  ${If} ${Errors}
    !insertmacro CandidateReject 33 "无法记录候选安装缓存归属，已停止安装。"
  ${EndIf}
!macroend

!macro CandidateCacheFinish
  !insertmacro CandidateCachePaths
  !insertmacro CandidateNoLink "$LOCALAPPDATA\${LP_CACHE_DIR}\${LP_CACHE_OWNER}"
  !insertmacro CandidateNoLink "$LOCALAPPDATA\${LP_CACHE_DIR}\${LP_CACHE_LEASE}"
  !insertmacro CandidateNoLink "$LOCALAPPDATA\${APP_INSTALLER_STORE_FILE}"
  ReadINIStr $R0 "$LOCALAPPDATA\${LP_CACHE_DIR}\${LP_CACHE_OWNER}" Candidate AppId
  ReadINIStr $R1 "$LOCALAPPDATA\${LP_CACHE_DIR}\${LP_CACHE_OWNER}" Candidate Commit
  ReadINIStr $R2 "$LOCALAPPDATA\${LP_CACHE_DIR}\${LP_CACHE_OWNER}" Candidate InstallerHash
  ReadINIStr $R3 "$LOCALAPPDATA\${LP_CACHE_DIR}\${LP_CACHE_OWNER}" Candidate Protocol
  ${If} $R0 != "@APP_ID@"
  ${OrIf} $R1 != "@COMMIT@"
  ${OrIf} $R2 != $candidateCacheHash
  ${OrIf} $R3 != "@PROTOCOL@"
    !insertmacro CandidateReject 33 "候选安装缓存归属不一致，已保留缓存并停止。"
  ${EndIf}
  ${StdUtils.HashFile} $R0 "SHA2-256" "$LOCALAPPDATA\${APP_INSTALLER_STORE_FILE}"
  ${If} $R0 != $candidateCacheHash
    !insertmacro CandidateReject 33 "候选安装缓存内容不一致，已保留缓存并停止。"
  ${EndIf}
  ClearErrors
  Delete "$LOCALAPPDATA\${APP_INSTALLER_STORE_FILE}"
  ${If} ${Errors}
    !insertmacro CandidateReject 33 "无法清除已核验的安装副本，已停止安装。"
  ${EndIf}
  ClearErrors
  Delete "$LOCALAPPDATA\${LP_CACHE_DIR}\${LP_CACHE_OWNER}"
  ${If} ${Errors}
    !insertmacro CandidateReject 33 "无法清除安装缓存标记，已停止安装。"
  ${EndIf}
  System::Call 'kernel32::CloseHandle(p $candidateCacheLease) i.r0'
  StrCpy $candidateCacheLease 0
  ${If} $0 == 0
    !insertmacro CandidateReject 33 "无法释放安装缓存锁，已停止安装。"
  ${EndIf}
  ClearErrors
  Delete "$LOCALAPPDATA\${LP_CACHE_DIR}\${LP_CACHE_LEASE}"
  ${If} ${Errors}
    !insertmacro CandidateReject 33 "无法清除安装缓存锁文件，已停止安装。"
  ${EndIf}
  ; Unknown files and sibling commits are preserved. Never recurse.
  RMDir "$LOCALAPPDATA\${LP_CACHE_DIR}"
  RMDir "$LOCALAPPDATA\${LP_CACHE_ROOT}"
  ClearErrors
!macroend
!endif

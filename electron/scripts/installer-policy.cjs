const fs=require('node:fs');
const path=require('node:path');
const {safeName,fingerprint}=require('./package-files.cjs');
const {cachePolicy,cacheProtocol}=require('./installer-cache.cjs');
const appId='top.lolpingo.candidate';
const guid='5b9e2aba-d1b9-42a6-898d-a13495f864d7';
const uninstaller='Uninstall LeaguePingoCandidate.exe';
const marker='.leaguepingo-candidate.ini';
const installReceiptName='.leaguepingo-install-receipt.json';
const installReceiptKind='electron-candidate-install';
function buildInstallReceipt(receipt) {
  if(!/^[a-f0-9]{40}$/.test(receipt.commit))throw new Error('Invalid installer commit');
  if(!receipt.version || typeof receipt.version!=='string')throw new Error('Invalid installer version');
  return {
    schemaVersion:1,
    kind:installReceiptKind,
    appId,
    version:receipt.version,
    commit:receipt.commit,
    files:receipt.files.map(f=>({name:safeName(f.name),bytes:f.bytes,sha256:f.sha256})),
    auxiliary:[marker,uninstaller,'uninstallerIcon.ico',installReceiptName],
  };
}
function nsisName(name) {
  safeName(name);
  if(!/^[A-Za-z0-9_. /@+-]+$/.test(name))throw new Error('Unsupported NSIS file name');
  return name.replaceAll('/','\\');
}
function policy(receipt,installReceiptFile) {
  if(!/^[a-f0-9]{40}$/.test(receipt.commit))throw new Error('Invalid installer commit');
  const names=receipt.files.map(f=>f.name);
  if(new Set(names).size!==names.length)throw new Error('Duplicate installer files');
  names.forEach(nsisName);
  const directories=new Set();
  for(const name of names) {
    let dir=path.posix.dirname(name);
    while(dir!=='.') {directories.add(dir);dir=path.posix.dirname(dir);}
  }
  const ordered=[...names].sort((a,b)=>Number(!a.endsWith('.exe'))-Number(!b.endsWith('.exe')) || a.localeCompare(b));
  const remove=ordered.map(name=>`  \${If} \${FileExists} "$INSTDIR\\${nsisName(name)}"
    ClearErrors
    Delete "$INSTDIR\\${nsisName(name)}"
    \${If} \${Errors}
      SetErrorLevel 33
      Quit
    \${EndIf}
  \${EndIf}`).join('\n');
  const rmdir=[...directories].sort((a,b)=>b.split('/').length-a.split('/').length || b.localeCompare(a))
    .map(name=>`  RMDir "$INSTDIR\\${nsisName(name)}"`).join('\n');
  const links=['',...directories,...names,installReceiptName].map(name=>`  !insertmacro CandidateNoLink "$INSTDIR${name?'\\'+nsisName(name):''}"`).join('\n');
  const auxiliary=[uninstaller,'uninstallerIcon.ico',marker,installReceiptName].map(name=>`  ClearErrors
  Delete "$INSTDIR\\${name}"
  \${If} \${Errors}
    SetErrorLevel 33
    Quit
  \${EndIf}`).join('\n');
  const installReceiptStep=installReceiptFile?`\n  SetOutPath "$INSTDIR"\n  File "/oname=${installReceiptName}" "${installReceiptFile.replaceAll('/','\\')}"`:'';
  return `; Generated from the audited candidate. No recursive deletion or process kill.
${cachePolicy(receipt.commit,appId)}
!macro CandidateReject Code Text
  IfSilent +2
    MessageBox MB_OK|MB_ICONEXCLAMATION "\${Text}"
  SetErrorLevel \${Code}
  Quit
!macroend

!macro CandidateNoLink FilePath
  System::Call 'kernel32::GetFileAttributesW(w "\${FilePath}") i.r0'
  \${If} $0 != -1
    IntOp $0 $0 & 0x400
    \${If} $0 != 0
      !insertmacro CandidateReject 33 "安装目录含重解析点，已停止操作。"
    \${EndIf}
  \${EndIf}
!macroend

!macro CandidateIdentity
${links}
  ReadINIStr $R0 "$INSTDIR\\${marker}" Candidate AppId
  ReadINIStr $R1 "$INSTDIR\\${marker}" Candidate Commit
  \${If} $R0 != "${appId}"
  \${OrIf} $R1 != "${receipt.commit}"
    !insertmacro CandidateReject 33 "无法确认候选安装目录，已停止卸载。"
  \${EndIf}
!macroend

!macro customInit
  \${If} $installMode != "CurrentUser"
    !insertmacro CandidateReject 33 "候选助手仅支持当前用户安装。"
  \${EndIf}
!macroend

!macro customUnInit
  \${If} $installMode != "CurrentUser"
    !insertmacro CandidateReject 33 "候选助手仅支持当前用户卸载。"
  \${EndIf}
  ClearErrors
  \${GetParameters} $R0
  \${GetOptions} $R0 "--delete-app-data" $R1
  \${IfNot} \${Errors}
    !insertmacro CandidateReject 33 "卸载将保留本地配置，请移除清除配置参数。"
  \${EndIf}
  !insertmacro CandidateIdentity
!macroend

!macro customCheckAppRunning
  \${nsProcess::FindProcess} "LeaguePingoCandidate.exe" $R0
  \${If} $R0 == 0
    !insertmacro CandidateReject 32 "请先退出正在运行的候选助手，再重试。"
  \${ElseIf} $R0 != 603
    !insertmacro CandidateReject 33 "无法确认程序运行状态，已停止操作。"
  \${EndIf}
  \${nsProcess::FindProcess} "leaguepingo-core.exe" $R0
  \${If} $R0 == 0
    !insertmacro CandidateReject 32 "请先退出正在运行的候选助手，再重试。"
  \${ElseIf} $R0 != 603
    !insertmacro CandidateReject 33 "无法确认核心运行状态，已停止操作。"
  \${EndIf}
  !ifdef BUILD_UNINSTALLER
    !insertmacro CandidateIdentity
  !else
    !insertmacro CandidateNoLink "$INSTDIR"
    ReadRegStr $R0 HKCU "\${INSTALL_REGISTRY_KEY}" InstallLocation
    \${If} $R0 != ""
      !insertmacro CandidateReject 33 "已有候选安装，请先从系统设置卸载后重试。"
    \${EndIf}
    \${If} \${FileExists} "$SMPROGRAMS\\LeaguePingo Candidate.lnk"
      !insertmacro CandidateReject 33 "候选快捷方式已存在，已停止安装。"
    \${EndIf}
    ClearErrors
    FindFirst $R0 $R1 "$INSTDIR\\*.*"
    IfErrors candidate_enumeration_failed
    candidate_files_loop:
      \${If} $R1 == ""
        Goto candidate_empty
      \${EndIf}
      \${If} $R1 != "."
      \${AndIf} $R1 != ".."
        FindClose $R0
        !insertmacro CandidateReject 33 "请选择空目录，已有文件不会被覆盖。"
      \${EndIf}
      ClearErrors
      FindNext $R0 $R1
      IfErrors candidate_empty
      Goto candidate_files_loop
    candidate_empty:
    FindClose $R0
    Goto candidate_no_handle
    candidate_enumeration_failed:
      IfFileExists "$INSTDIR\\." 0 candidate_no_handle
      !insertmacro CandidateReject 33 "无法读取目标目录，已停止安装。"
    candidate_no_handle:
    !insertmacro CandidateCacheBegin
  !endif
  ClearErrors
!macroend

!macro customInstall
  ClearErrors
  WriteINIStr "$INSTDIR\\${marker}" Candidate AppId "${appId}"
  WriteINIStr "$INSTDIR\\${marker}" Candidate Commit "${receipt.commit}"${installReceiptStep}
  \${If} \${Errors}
    !insertmacro CandidateReject 33 "无法记录安装目录归属，已停止安装。"
  \${EndIf}
  !insertmacro CandidateCacheFinish
!macroend

!macro customRemoveFiles
  SetOutPath $TEMP
${remove}
${auxiliary}
${rmdir}
  RMDir "$INSTDIR"
!macroend
`;
}
function installerConfig(root,output,include) {
  const icon=path.join(root,'build/windows/icon.ico');
  return {appId,productName:'LeaguePingo Candidate',executableName:'LeaguePingoCandidate',
    asar:true,npmRebuild:false,publish:null,toolsets:{nsis:'1.2.1'},directories:{output},
    artifactName:'leaguepingo-candidate-setup.exe',
    win:{signAndEditExecutable:false,signExecutable:false},
    nsis:{guid,oneClick:true,perMachine:false,allowElevation:false,runAfterFinish:false,
      createDesktopShortcut:false,createStartMenuShortcut:true,shortcutName:'LeaguePingo Candidate',
      deleteAppDataOnUninstall:false,packElevateHelper:false,differentialPackage:true,useZip:false,
      installerIcon:icon,uninstallerIcon:icon,include},
  };
}
function auditInstaller(candidate,receipt) {
  const file=path.join(candidate,'installer/INSTALLER.json');
  const value=JSON.parse(fs.readFileSync(file));
  if(value.cacheProtocol!==cacheProtocol)throw new Error('Invalid installer cache protocol');
  if(value.schemaVersion!==2 || value.differentialPackage!==true || value.kind!=='electron-nsis-candidate' || value.commit!==receipt.commit || value.version!==receipt.version || value.guid!==guid || value.perUser!==true || value.forceClose!==false || value.supportsUpgrade!==false || value.automaticUpdate!==false || value.installerCache!=='verified-copy-removed' || value.signed!==false || value.defaultDelivery!==false || value.realClientAcceptance!=='pending')throw new Error('Invalid candidate installer receipt');
  if(value.sourceReceiptSha256!==fingerprint(path.join(candidate,'CANDIDATE.json')).sha256 || value.nsisArchiveSha256!==require('./nsis-tools.cjs').archiveHash || value.compressorArchiveSha256!==require('./nsis-tools.cjs').compressorHash || value.file?.name!=='leaguepingo-candidate-setup.exe')throw new Error('Installer input identity mismatch');
  const info=fingerprint(path.join(candidate,'installer',value.file.name));
  if(info.sha256!==value.file.sha256 || info.bytes!==value.file.bytes)throw new Error('Installer integrity failed');
  if(value.blockmap?.name!==value.file.name+'.blockmap')throw new Error('Invalid installer blockmap name');
  const map=fingerprint(path.join(candidate,'installer',value.blockmap.name));
  if(map.bytes<1 || map.bytes>4194304 || map.bytes!==value.blockmap.bytes || map.sha256!==value.blockmap.sha256)throw new Error('Installer blockmap integrity failed');
  require('./blockmap.cjs').verifyBlockmap(path.join(candidate,'installer',value.file.name),path.join(candidate,'installer',value.blockmap.name));
  return value;
}
module.exports={appId,guid,marker,installReceiptName,uninstaller,nsisName,buildInstallReceipt,policy,installerConfig,auditInstaller};

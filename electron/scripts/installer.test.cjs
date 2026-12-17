const test=require('node:test');
const assert=require('node:assert/strict');
const fs=require('node:fs');
const path=require('node:path');
const os=require('node:os');
const {spawnSync}=require('node:child_process');
const tar=require('tar');
const {sha256,fingerprint}=require('./package-files.cjs');
const {policy,installerConfig,auditInstaller,nsisName,guid,installReceiptName,buildInstallReceipt}=require('./installer-policy.cjs');
const {archiveHash,compressorHash,selected,extractTools,readTools,selectedCompressor,extractCompressor,readCompressor}=require('./nsis-tools.cjs');
function temporary(t) {
  const dir=fs.mkdtempSync(path.join(os.tmpdir(),'leaguepingo-installer-'));
  t.after(()=>fs.rmSync(dir,{recursive:true,force:true}));return dir;
}
function write(root,name,value='fixture') {
  const file=path.join(root,name);fs.mkdirSync(path.dirname(file),{recursive:true});fs.writeFileSync(file,value);return file;
}
const source={commit:'c'.repeat(40),version:'0.2.0-dev',files:[{name:'LeaguePingoCandidate.exe'},{name:'resources/leaguepingo-core.exe'},{name:'resources/app.asar'}]};
test('candidate NSIS uses audited prepackaged inputs without signing, elevation or default switching',t=>{
  const root=temporary(t),config=installerConfig(root,'output','policy');
  assert.equal(config.nsis.differentialPackage,true);assert.equal(config.nsis.guid,guid);assert.equal(config.nsis.oneClick,true);assert.equal(config.nsis.useZip,false);
  for(const flag of ['perMachine','allowElevation','runAfterFinish','createDesktopShortcut','deleteAppDataOnUninstall','packElevateHelper'])assert.equal(config.nsis[flag],false,flag);
  assert.equal(config.win.signExecutable,false);assert.equal(config.win.signAndEditExecutable,false);
  const entry=fs.readFileSync(path.join(__dirname,'installer.cjs'),'utf8');
  assert.match(entry,/prepackaged:path.join\(candidate,'win-unpacked'\)/);
  assert.match(entry,/publish:'never'/);assert.match(entry,/readTools\(\)/);
  assert.ok(!/fetch\(|https:\/\//.test(entry),'Product command cannot implicitly download tools');
});
test('generated removal policy contains exact managed paths and rejects overwrite, process kill and links',()=>{
  const value=policy(source);
  for(const file of source.files)assert.ok(value.includes('Delete "$INSTDIR\\'+nsisName(file.name)+'"'));
  assert.ok(value.includes('CandidateReject 32'));assert.ok(value.includes('InstallLocation'));
  assert.ok(value.includes('--delete-app-data'));assert.ok(value.includes('GetFileAttributesW'));
  assert.match(value,/FindFirst \$R0 \$R1[^\n]+\n    IfErrors candidate_enumeration_failed/);
  assert.match(value,/FindNext \$R0 \$R1\n      IfErrors candidate_empty/);
  assert.ok(value.includes('CandidateIdentity'));assert.ok(value.includes(source.commit));
  assert.ok(value.includes('Delete "$INSTDIR\\'+installReceiptName+'"'));
  const withReceipt=policy(source,'C:/tmp/.leaguepingo-install-receipt.json');
  assert.ok(withReceipt.includes('File "/oname=.leaguepingo-install-receipt.json" "C:\\tmp\\.leaguepingo-install-receipt.json"'));
  const built=buildInstallReceipt({...source,files:source.files.map(f=>({...f,bytes:10,sha256:'a'.repeat(64)}))});
  assert.equal(built.schemaVersion,1);
  assert.equal(built.kind,'electron-candidate-install');
  assert.equal(built.commit,source.commit);
  assert.ok(built.auxiliary.includes(installReceiptName));
  assert.ok(!/RMDir \/r|taskkill|Stop-Process|KillProcess|FindProcDLL/.test(value));
  assert.equal(nsisName('resources/app.asar'),'resources\\app.asar');
  for(const name of ['../outside','/absolute','C:/outside','a/../b','a\\b','a$var','a"b','*.*','a\nb'])
    assert.throws(()=>policy({...source,files:[{name}]}),undefined,name);
  assert.throws(()=>policy({...source,commit:'bad'}),/commit/);
  assert.throws(()=>policy({...source,files:[source.files[0],source.files[0]]}),/Duplicate/);
  const template=fs.readFileSync(require.resolve('app-builder-lib/templates/nsis/include/allowOnlyOneInstallerInstance.nsh'),'utf8');
  assert.match(template,/!ifmacrodef customCheckAppRunning[\s\S]*!insertmacro customCheckAppRunning/);
  const uninstall=fs.readFileSync(require.resolve('app-builder-lib/templates/nsis/uninstaller.nsh'),'utf8');
  assert.match(uninstall,/!ifmacrodef customRemoveFiles[\s\S]*!insertmacro customRemoveFiles/);
});
test('installer audit binds bytes, source receipt, source commit, compiler and pending acceptance',async t=>{
  const root=temporary(t);write(root,'CANDIDATE.json',JSON.stringify(source));
  const setup=write(root,'installer/leaguepingo-candidate-setup.exe','synthetic PE bytes');
  await require('app-builder-lib/out/targets/blockmap/blockmap').buildBlockMap(setup,'gzip',setup+'.blockmap');
  const receipt={schemaVersion:2,differentialPackage:true,kind:'electron-nsis-candidate',commit:source.commit,version:source.version,guid,
    sourceReceiptSha256:fingerprint(path.join(root,'CANDIDATE.json')).sha256,nsisArchiveSha256:archiveHash,compressorArchiveSha256:compressorHash,
    perUser:true,forceClose:false,supportsUpgrade:false,automaticUpdate:false,installerCache:'verified-copy-removed',cacheProtocol:2,signed:false,defaultDelivery:false,
    realClientAcceptance:'pending',file:{name:'leaguepingo-candidate-setup.exe',...fingerprint(setup)},blockmap:{name:'leaguepingo-candidate-setup.exe.blockmap',...fingerprint(setup+'.blockmap')}};
  function save(value){write(root,'installer/INSTALLER.json',JSON.stringify(value));}
  save(receipt);assert.deepEqual(auditInstaller(root,source),receipt);
  save({...receipt,cacheProtocol:1});assert.throws(()=>auditInstaller(root,source),/cache protocol/);
  for(const change of [{schemaVersion:1},{differentialPackage:false},{blockmap:{...receipt.blockmap,name:'../map'}},{commit:'d'.repeat(40)},{supportsUpgrade:true},{signed:true},{defaultDelivery:true},{forceClose:true},{automaticUpdate:true},{installerCache:'retain'},{realClientAcceptance:'passed'},{nsisArchiveSha256:'x'},{compressorArchiveSha256:'x'},{sourceReceiptSha256:'x'},{file:{...receipt.file,name:'../other.exe'}}]) {
    save({...receipt,...change});assert.throws(()=>auditInstaller(root,source));
  }
  save(receipt);fs.appendFileSync(setup,'tampered');assert.throws(()=>auditInstaller(root,source),/integrity/);
});
test('tool archive verifies bytes before extraction and permits only required Windows regular entries',async t=>{
  const root=temporary(t),output=path.join(root,'tools'),bytes=Buffer.from('not trusted');
  await assert.rejects(extractTools(bytes,output),/integrity/);assert.equal(fs.existsSync(output),false);
  assert.equal(selected('nsis-bundle/windows/makensis.exe',{type:'File'}),true);
  assert.equal(selected('nsis-bundle/linux/makensis',{type:'File'}),false);
  for(const name of ['../escape','/absolute','C:/escape','nsis-bundle/windows/../../escape','nsis-bundle\\windows\\x'])assert.throws(()=>selected(name,{type:'File'}),/path/);
  assert.throws(()=>selected('nsis-bundle/windows/x',{type:'SymbolicLink'}),/link/);
  const tree=path.join(root,'input');write(tree,'nsis-bundle/makensis.cmd');write(tree,'nsis-bundle/windows/makensis.exe');write(tree,'nsis-bundle/linux/not-needed');
  const file=path.join(root,'test.tar.gz');await tar.c({file,cwd:tree,gzip:true},['nsis-bundle']);
  const archive=fs.readFileSync(file);await extractTools(archive,output,sha256(archive));
  assert.ok(fs.existsSync(path.join(output,'nsis-bundle/windows/makensis.exe')));
  assert.equal(fs.existsSync(path.join(output,'nsis-bundle/linux')),false);
  assert.throws(()=>readTools(output),/receipt/,'Synthetic archive is not accepted as the pinned compiler');
});
test('pinned cache refuses modified, missing or redirected compiler and plugin files',t=>{
  const root=temporary(t),names=['makensis.cmd','windows/makensis.exe','windows/Bin/makensis.exe','windows/Plugins/x86-unicode/nsProcess.dll','windows/Plugins/x86-unicode/StdUtils.dll','windows/Plugins/x86-unicode/nsisunz.dll'];
  const files=names.map(name=>({name,...fingerprint(write(root,'nsis-bundle/'+name))})).sort((a,b)=>a.name<b.name?-1:1);
  write(root,'TOOLS.json',JSON.stringify({schemaVersion:1,archiveHash,files}));
  assert.equal(readTools(root),path.join(root,'nsis-bundle'));
  fs.appendFileSync(path.join(root,'nsis-bundle/windows/makensis.exe'),'tamper');assert.throws(()=>readTools(root),/changed/);
  write(root,'nsis-bundle/windows/makensis.exe');fs.unlinkSync(path.join(root,'nsis-bundle/makensis.cmd'));assert.throws(()=>readTools(root),/changed/);
  write(root,'nsis-bundle/makensis.cmd');fs.symlinkSync(path.join(root,'nsis-bundle/windows'),path.join(root,'nsis-bundle/redirect'),'junction');
  assert.throws(()=>readTools(root),/link/);
});
test('unsupported installer commands refuse before writing or downloading',{skip:process.platform==='win32'},()=>{
  for(const name of ['installer.cjs','nsis-tools.cjs','installer-smoke.cjs','nsis-probe.cjs','download-probe.cjs']) {
    const result=spawnSync(process.execPath,[path.join(__dirname,name)],{encoding:'utf8'});
    assert.equal(result.status,1,name);assert.match(result.stderr,/Windows amd64/);
  }
});

test('compressor prerequisite checks archive before writing and rejects modified cached binaries',async t=>{
  const root=temporary(t),target=path.join(root,'compressor');
  await assert.rejects(extractCompressor(Buffer.from('bad'),target),/integrity/);
  assert.equal(fs.existsSync(target),false);
  assert.equal(selectedCompressor('7zip/bin/7za.exe',{type:'File'}),true);
  assert.equal(selectedCompressor('7zip/bin/7za.ps1',{type:'File'}),false);
  assert.throws(()=>selectedCompressor('../x',{type:'File'}),/path/);
  assert.throws(()=>selectedCompressor('7zip/bin/7za.exe',{type:'Link'}),/link/);
  const binary=write(target,'7zip/bin/7za.exe');
  write(target,'TOOLS.json',JSON.stringify({schemaVersion:1,archiveHash:compressorHash,files:[{name:'bin/7za.exe',...fingerprint(binary)}]}));
  assert.equal(readCompressor(target),binary);
  fs.appendFileSync(binary,'changed');assert.throws(()=>readCompressor(target),/integrity/);
});

test('installer cache namespace is bound to exact commit and rejects unsafe identities',()=>{
  const {cacheDirectory,cacheRelative,cacheRoot,legacyCacheRoot,cachePolicy}=require('./installer-cache.cjs');
  assert.equal(cacheRelative(source.commit),cacheDirectory(source.commit)+'/installer.exe');
  assert.ok(cacheDirectory(source.commit).startsWith(cacheRoot+'/'));
  assert.notEqual(cacheRoot,legacyCacheRoot);
  for(const commit of ['../x','a'.repeat(39),'A'.repeat(40),'$INSTDIR'])assert.throws(()=>cacheDirectory(commit),/commit/);
  for(const identity of ['a"b','a$b','a\nb'])assert.throws(()=>cachePolicy(source.commit,identity),/identity/);
  const text=policy(source);
  assert.ok(!/@(?:CACHE|OWNER|LEASE|PROTOCOL|COMMIT|APP_ID)/.test(text));
  assert.ok(!text.includes(legacyCacheRoot),'Legacy updater cache must not be rewritten or deleted');
  assert.match(text,/CreateDirectoryW/);assert.match(text,/StdUtils.HashFile/);
  assert.match(text,/!undef APP_INSTALLER_STORE_FILE/);assert.ok(!/RMDir \/r/.test(text));
});
test('locked upstream cache-copy hook still uses the overridden destination',()=>{
  const template=fs.readFileSync(require.resolve('app-builder-lib/templates/nsis/include/installer.nsh'),'utf8');
  assert.ok(template.includes('!insertmacro copyFile "$EXEPATH" "$LOCALAPPDATA\\${APP_INSTALLER_STORE_FILE}"'));
  const policyText=policy(source);
  assert.match(policyText,/candidate_no_handle:\n    !insertmacro CandidateCacheBegin/);
  assert.match(policyText,/!macro customInstall[\s\S]*!insertmacro CandidateCacheFinish/);
});
test('explicit cache recovery requires one full commit and an apply flag only for clean',()=>{
  const {argumentsFor,manage}=require('./cache-maintenance.cjs');
  assert.deepEqual(argumentsFor(['inspect',source.commit]),{commit:source.commit,apply:false});
  assert.deepEqual(argumentsFor(['clean',source.commit,'--apply']),{commit:source.commit,apply:true});
  for(const args of [[],['clean',source.commit],['inspect',source.commit,'--apply'],['clean',source.commit,'--force'],['inspect','../x'],['inspect','A'.repeat(40)],['inspect',source.commit,'--root','elsewhere'],['clean',source.commit,'--apply','--all']])assert.throws(()=>argumentsFor(args));
  assert.throws(()=>manage({commit:source.commit,apply:'yes'}),/action/);
  if(process.platform!=='win32')assert.throws(()=>manage({commit:source.commit}),/Windows amd64/);
});

test('NSIS download probe refuses flags before opening a workspace',()=>{
  const result=spawnSync(process.execPath,[path.join(__dirname,'download-probe.cjs'),'--force'],{encoding:'utf8'});
  assert.equal(result.status,1);assert.match(result.stderr,/no flags/);
});

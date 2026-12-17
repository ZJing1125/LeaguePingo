// Windows-only isolated installer acceptance. Never discovers a game or runs
// hooks, elevates, kills a user app, or removes installed files to fake success.
const assert=require('node:assert/strict');
const fs=require('node:fs');
const path=require('node:path');
const os=require('node:os');
const {execFileSync}=require('node:child_process');
const {auditCandidate,auditInstalled,fingerprint}=require('./package-files.cjs');
const {guid,marker,installReceiptName,buildInstallReceipt,uninstaller,auditInstaller}=require('./installer-policy.cjs');
const {run}=require('./smoke.cjs');
const {withLock,seal}=require('./candidate-workspace.cjs');
const {sweep}=require('./candidate-retention.cjs');
const {cacheRoot,legacyCacheRoot,cacheDirectory}=require('./installer-cache.cjs');
const root=path.resolve(__dirname,'../..');
const installKey=`Software\\${guid}`;
const uninstallKey=`Software\\Microsoft\\Windows\\CurrentVersion\\Uninstall\\${guid}`;
function registryExists(key) {
  return execFileSync('powershell.exe',['-NoProfile','-NonInteractive','-Command',
    'if(Test-Path -LiteralPath ("Registry::HKEY_CURRENT_USER\\"+$env:LP_TEST_REGISTRY_KEY)){"yes"}else{"no"}'],
    {encoding:'utf8',env:{...process.env,LP_TEST_REGISTRY_KEY:key}}).trim()==='yes';
}
function runFile(file,args,label) {
  console.log("Native installer check:",label);
  const result=execFileSync('powershell.exe',['-NoProfile','-NonInteractive','-Command',fs.readFileSync(path.join(__dirname,'installer-process.ps1'),'utf8')],
    {encoding:'utf8',timeout:75000,env:{...process.env,LP_TEST_INSTALLER:file,LP_TEST_INSTALL_ARGS:args,LP_TEST_INSTALL_PHASE:label}});
  const code=Number(result.trim());
  assert.ok(Number.isInteger(code) && result.trim()!=='','Missing native installer exit code');
  return code;
}
function preserved(file,before) {assert.deepEqual(fingerprint(file),before,`Changed preserved file: ${path.basename(file)}`);}
async function main() {
  if(process.platform!=='win32' || process.arch!=='x64' || process.argv.length!==2)throw new Error('Installer smoke requires Windows amd64; no flags');
  await withLock(root,async token=>{
  const commit=execFileSync('git',['rev-parse','HEAD'],{cwd:root,encoding:'utf8'}).trim();
  const candidate=path.join(root,'artifacts/electron-candidate',commit);
  const receipt=auditCandidate(candidate,JSON.parse(fs.readFileSync(path.join(candidate,'CANDIDATE.json'))));
  auditInstaller(candidate,receipt);
  const setup=path.join(candidate,'installer/leaguepingo-candidate-setup.exe');
  const shortcut=path.join(process.env.APPDATA,'Microsoft/Windows/Start Menu/Programs/LeaguePingo Candidate.lnk');
  assert.equal(registryExists(installKey),false,'Existing candidate installation; not ours to test');
  assert.equal(registryExists(uninstallKey),false,'Existing candidate uninstall entry');
  assert.equal(fs.existsSync(shortcut),false,'Existing candidate shortcut');
  const local=execFileSync('powershell.exe',['-NoProfile','-NonInteractive','-Command',"[Environment]::GetFolderPath('LocalApplicationData')"],{encoding:'utf8'}).trim();
  assert.ok(path.isAbsolute(local));
  const cacheBase=path.join(local,cacheRoot),cacheLeaf=path.join(local,cacheDirectory(commit));
  const legacyCache=path.join(local,legacyCacheRoot);
  for(const folder of [cacheBase,legacyCache])assert.equal(fs.lstatSync(folder,{throwIfNoEntry:false}),undefined,'Existing installer cache; not ours to test');
  const owned=fs.mkdtempSync(path.join(os.tmpdir(),'LeaguePingo Candidate Test '));
  const target=path.join(owned,'installed candidate'),legacy=path.join(owned,'existing Wails');
  const userData=path.join(owned,'isolated user data'),copied=path.join(owned,'uninstall-test.exe');
  let success=false;
  try {
    fs.mkdirSync(cacheBase);fs.mkdirSync(legacyCache);
    const cacheNote=path.join(cacheBase,'keep.txt'),oldCache=path.join(legacyCache,'installer.exe');
    fs.writeFileSync(cacheNote,'Preserve unrelated cache note');fs.writeFileSync(oldCache,'Unknown legacy cache; never execute');
    const cacheNoteHash=fingerprint(cacheNote),oldCacheHash=fingerprint(oldCache);
    fs.mkdirSync(legacy);
    const legacyExe=path.join(legacy,'LeaguePingo.exe'),legacyConfig=path.join(legacy,'settings.json');
    fs.writeFileSync(legacyExe,'Synthetic old Wails program; never execute');
    fs.writeFileSync(legacyConfig,'{"synthetic":"legacy settings"}');
    const oldExe=fingerprint(legacyExe),oldConfig=fingerprint(legacyConfig);
    assert.equal(runFile(setup,`/S /D=${legacy}`,'reject nonempty old-program directory'),33,'Nonempty legacy directory must be refused');
    preserved(legacyExe,oldExe);preserved(legacyConfig,oldConfig);
    assert.equal(registryExists(installKey),false);
    fs.mkdirSync(cacheLeaf);const unknownCache=path.join(cacheLeaf,'installer.exe');
    fs.writeFileSync(unknownCache,'Unknown candidate cache');const unknownCacheHash=fingerprint(unknownCache);
    assert.equal(runFile(setup,`/S /D=${target}`,'reject existing installer cache'),33);
    preserved(unknownCache,unknownCacheHash);assert.equal(registryExists(installKey),false);
    fs.unlinkSync(unknownCache);fs.rmdirSync(cacheLeaf); // Only our asserted synthetic fixture.
    const cacheOutside=path.join(owned,'cache outside');fs.mkdirSync(cacheOutside);
    const cacheSentinel=path.join(cacheOutside,'installer.exe');fs.writeFileSync(cacheSentinel,'Preserve linked cache');
    const cacheSentinelHash=fingerprint(cacheSentinel);fs.symlinkSync(cacheOutside,cacheLeaf,'junction');
    assert.equal(runFile(setup,`/S /D=${target}`,'reject linked installer cache'),33);
    preserved(cacheSentinel,cacheSentinelHash);assert.equal(registryExists(installKey),false);fs.unlinkSync(cacheLeaf);
    assert.equal(runFile(setup,`/S /D=${target}`,'fresh empty-directory installation'),0);
    assert.equal(fs.existsSync(cacheLeaf),false,'Successful install must remove its verified cached copy');
    preserved(cacheNote,cacheNoteHash);preserved(oldCache,oldCacheHash);preserved(cacheSentinel,cacheSentinelHash);
    auditInstalled(target,receipt);
    assert.deepEqual(JSON.parse(fs.readFileSync(path.join(target,installReceiptName),'utf8')),buildInstallReceipt(receipt));
    assert.ok(fs.existsSync(path.join(target,uninstaller)));
    assert.ok(fs.existsSync(shortcut));
    assert.equal(registryExists(installKey),true);assert.equal(registryExists(uninstallKey),true);
    fs.copyFileSync(path.join(target,uninstaller),copied,fs.constants.COPYFILE_EXCL);
    const config=path.join(userData,'desktop/core/settings.json');
    fs.mkdirSync(path.dirname(config),{recursive:true});
    fs.writeFileSync(config,JSON.stringify({schema:1,autoAnalysisBrief:false}));
    await run({installed:target,receipt,directory:userData,whileRunning:async main=>{
      assert.equal(runFile(setup,`/S /D=${path.join(owned,'other empty target')}`,'reject install while running'),32,'Running candidate must not be stopped');
      assert.equal(runFile(copied,`/S _?=${target}`,'reject uninstall while running'),32,'Running uninstall must be refused');
      auditInstalled(target,receipt);
      const response=await main.evaluate(()=>window.leaguepingo.call('Info',[],crypto.randomUUID()));
      assert.equal(response.ok,true,'Original installed app must remain responsive');
    }});
    const saved=fingerprint(config);
    assert.equal(runFile(setup,`/S /D=${target}`,'reject existing candidate upgrade'),33,'Existing candidate must not be upgraded');
    assert.equal(runFile(copied,`/S --delete-app-data _?=${target}`,'reject config deletion'),33,'Config removal flag must be refused');
    auditInstalled(target,receipt);preserved(config,saved);
    // A swapped resource directory must not redirect uninstall outside its tree.
    const linked=path.join(owned,'linked installation');fs.mkdirSync(linked);
    const external=path.join(owned,'junction external');fs.mkdirSync(external);
    const sentinel=path.join(external,'leaguepingo-core.exe');fs.writeFileSync(sentinel,'do not delete');
    const sentinelHash=fingerprint(sentinel);
    fs.copyFileSync(path.join(target,marker),path.join(linked,marker));
    fs.symlinkSync(external,path.join(linked,'resources'),'junction');
    assert.equal(runFile(copied,`/S _?=${linked}`,'reject linked resource directory'),33,'Uninstall must refuse a reparse point');
    preserved(sentinel,sentinelHash);
    auditInstalled(target,receipt);
    const extra=path.join(target,'user-notes.txt'),nested=path.join(target,'resources/user-note.txt');
    fs.writeFileSync(extra,'Keep my notes');fs.writeFileSync(nested,'Keep nested notes');
    const extraHash=fingerprint(extra),nestedHash=fingerprint(nested);
    assert.equal(runFile(copied,`/S _?=${target}`,'exact managed uninstall'),0,'Native uninstaller must remove managed files itself');
    // Check before any test cleanup. Never delete an installation to pass these.
    for(const name of [...receipt.files.map(f=>f.name),uninstaller,'uninstallerIcon.ico',marker])
      assert.equal(fs.existsSync(path.join(target,name)),false,`Managed file remains: ${name}`);
    preserved(extra,extraHash);preserved(nested,nestedHash);preserved(config,saved);
    preserved(legacyExe,oldExe);preserved(legacyConfig,oldConfig);preserved(sentinel,sentinelHash);
    assert.equal(registryExists(installKey),false);assert.equal(registryExists(uninstallKey),false);
    assert.equal(fs.existsSync(shortcut),false);
    assert.equal(fs.existsSync(cacheLeaf),false);preserved(cacheNote,cacheNoteHash);preserved(oldCache,oldCacheHash);
    // Uninstall assertions above must pass before we clean test-owned siblings.
    fs.unlinkSync(cacheNote);fs.rmdirSync(cacheBase);fs.unlinkSync(oldCache);fs.rmdirSync(legacyCache);
    success=true;
    console.log('PASS: candidate NSIS install, installed native startup, running/legacy/reinstall/reparse guards, verified installer-cache removal, exact uninstall and configuration/unknown-file preservation (offline).');
  } finally {
    if(success)fs.rmSync(owned,{recursive:true,force:true,maxRetries:5,retryDelay:100});
    else {
      console.error('Installer file-state diagnostics:',JSON.stringify({
        managedPresent:receipt.files.filter(file=>fs.existsSync(path.join(target,file.name))).length,
        managedExpected:receipt.files.length,marker:fs.existsSync(path.join(target,marker)),
        uninstaller:fs.existsSync(path.join(target,uninstaller)),cacheLeaf:fs.existsSync(cacheLeaf),
      }));
      console.error('Installer test failed; isolated installation evidence retained:',owned);
    }
  }
  seal(token,commit);
  console.log('PASS: successful native installer workspace sealed; no game acceptance or publishing.');
  const retained=sweep(token);
  console.log('PASS: managed candidate retention; removed='+retained.results.filter(r=>r.state==='removed').length+', preserved='+retained.results.filter(r=>r.state==='preserved').length+', unknown='+retained.before.unknown);
  });
}
if(require.main===module)main().catch(require('./package.cjs').fail);

// Synthetic native policy regression, not a product or candidate build.
const fs=require('node:fs');
const path=require('node:path');
const os=require('node:os');
const assert=require('node:assert/strict');
const {execFileSync}=require('node:child_process');
const {readTools}=require('./nsis-tools.cjs');
const {policy,guid}=require('./installer-policy.cjs');
const {cacheRoot,legacyCacheRoot,cacheDirectory,ownerFile,leaseFile}=require('./installer-cache.cjs');
const {manage}=require('./cache-maintenance.cjs');
const {verifyRecovery}=require('./cache-probe.cjs');
const {fingerprint}=require('./package-files.cjs');
async function main() {
  if(process.platform!=='win32' || process.arch!=='x64' || process.argv.length!==2)throw new Error('NSIS policy probe requires Windows amd64; no flags');
  const tools=readTools(),directory=fs.mkdtempSync(path.join(os.tmpdir(),'LP NSIS Policy '));
  const local=execFileSync('powershell.exe',['-NoProfile','-NonInteractive','-Command',"[Environment]::GetFolderPath('LocalApplicationData')"],{encoding:'utf8'}).trim();
  assert.ok(path.isAbsolute(local));
  const cacheBase=path.join(local,cacheRoot),leaf=path.join(local,cacheDirectory('0'.repeat(40)));
  assert.equal(fs.lstatSync(cacheBase,{throwIfNoEntry:false}),undefined,'Existing cache namespace; not ours to test');
  const legacyCache=path.join(local,legacyCacheRoot);
  assert.equal(fs.lstatSync(legacyCache,{throwIfNoEntry:false}),undefined,'Existing legacy cache; not ours to test');
  const target=path.join(directory,'empty target'),old=path.join(directory,'old target');
  fs.mkdirSync(target);fs.mkdirSync(old);fs.writeFileSync(path.join(old,'existing.txt'),'preserve');
  const include=path.join(directory,'policy.nsh'),source=path.join(directory,'probe.nsi'),binary=path.join(directory,'probe.exe');
  fs.writeFileSync(include,'\ufeff'+policy({commit:'0'.repeat(40),files:[{name:'LeaguePingoCandidate.exe'},{name:'resources/app.asar'}]}));
  const win=path.join(tools,'windows'),nsis=path.join(__dirname,'../node_modules/app-builder-lib/templates/nsis/include');
  const values={BINARY:binary,INCLUDE_DIR:path.join(win,'Include'),PLUGIN_DIR:path.join(win,'Plugins/x86-unicode'),
    STDUTILS:path.join(nsis,'StdUtils.nsh'),NSPROCESS:path.join(nsis,'nsProcess.nsh'),POLICY:include,INSTALL_KEY:'Software\\'+guid};
  let script=fs.readFileSync(path.join(__dirname,'nsis-probe.nsi'),'utf8');
  for(const [key,value]of Object.entries(values)) {
    if(/[$"\r\n]/.test(value))throw new Error('Unsafe synthetic NSIS path');
    script=script.replaceAll('@'+key+'@',value);
  }
  fs.writeFileSync(source,'\ufeff'+script);
  execFileSync(path.join(win,'Bin/makensis.exe'),['-V2',source],{stdio:'inherit',env:{...process.env,NSISDIR:win}});
  function run(folder,label,mode='normal') {
    console.log('Native policy probe:',label);
    const value=execFileSync('powershell.exe',['-NoProfile','-NonInteractive','-Command',fs.readFileSync(path.join(__dirname,'installer-process.ps1'),'utf8')],
      {encoding:'utf8',timeout:75000,env:{...process.env,LP_TEST_INSTALLER:binary,LP_TEST_INSTALL_ARGS:`/S --probe-mode=${mode} /D=${folder}`,LP_TEST_INSTALL_PHASE:label}});
    assert.ok(value.trim()!=='');return Number(value.trim());
  }
  // Every deletion below concerns a synthetic file this harness created, after
  // native behavior is asserted. Never use it to make the native checks pass.
  function clearLeaf(names) {
    assert.deepEqual(fs.readdirSync(leaf).sort(),[...names].sort());
    for(const name of names)fs.unlinkSync(path.join(leaf,name));
    fs.rmdirSync(leaf);
  }
  assert.equal(run(old,'policy rejects existing file'),33);
  assert.equal(fs.readFileSync(path.join(old,'existing.txt'),'utf8'),'preserve');
  const external=path.join(directory,'outside cache');fs.mkdirSync(external);
  fs.writeFileSync(path.join(external,'keep.txt'),'preserve outside');
  const outside=fingerprint(path.join(external,'keep.txt'));
  fs.symlinkSync(external,cacheBase,'junction');
  assert.equal(run(target,'policy rejects linked cache parent'),33);
  assert.equal(manage({commit:'0'.repeat(40)}).reason,'reparse-point');
  assert.deepEqual(fingerprint(path.join(external,'keep.txt')),outside);
  fs.unlinkSync(cacheBase);fs.mkdirSync(cacheBase);
  const sibling=path.join(cacheBase,'keep.txt');fs.writeFileSync(sibling,'preserve sibling');const siblingHash=fingerprint(sibling);
  fs.mkdirSync(leaf);fs.writeFileSync(path.join(leaf,'installer.exe'),'unknown prior cache');
  const unknown=fingerprint(path.join(leaf,'installer.exe'));
  assert.equal(run(target,'policy preserves existing cache leaf'),33);
  assert.deepEqual(fingerprint(path.join(leaf,'installer.exe')),unknown);clearLeaf(['installer.exe']);
  fs.symlinkSync(external,leaf,'junction');
  assert.equal(run(target,'policy rejects linked cache leaf'),33);
  assert.equal(manage({commit:'0'.repeat(40)}).reason,'reparse-point');
  assert.deepEqual(fingerprint(path.join(external,'keep.txt')),outside);fs.unlinkSync(leaf);
  for(const [folder,label]of [[target,'empty directory'],[path.join(directory,'missing target'),'missing directory']]) {
    assert.equal(run(folder,'policy allows '+label),0);
    assert.equal(fs.readFileSync(path.join(folder,'completed.txt'),'utf8'),'synthetic policy reached payload');
    assert.equal(fs.existsSync(leaf),false,'Verified installer copy must not remain');
    assert.deepEqual(fingerprint(sibling),siblingHash);
  }
  for(const mode of ['corrupt','badowner','missingcopy']) {
    const folder=path.join(directory,'failure '+mode);
    assert.equal(run(folder,'policy retains failed cache: '+mode,mode),33);
    assert.equal(fs.existsSync(path.join(folder,'completed.txt')),false);
    if(mode==='corrupt')assert.equal(fs.readFileSync(path.join(leaf,'installer.exe'),'utf8'),'tampered fixture');
    if(mode==='badowner')assert.deepEqual(fingerprint(path.join(leaf,'installer.exe')),fingerprint(binary));
    clearLeaf(mode==='missingcopy'?[ownerFile,leaseFile]:[ownerFile,leaseFile,'installer.exe']);
  }
  assert.equal(run(path.join(directory,'extra file'),'policy preserves extra cache files','extrafile'),0);
  assert.deepEqual(fs.readdirSync(leaf),['keep.txt']);
  assert.equal(fs.readFileSync(path.join(leaf,'keep.txt'),'utf8'),'preserve cache note');clearLeaf(['keep.txt']);
  await verifyRecovery({run,leaf,directory,binary,clearLeaf,legacyCache});
  assert.deepEqual(fingerprint(sibling),siblingHash);fs.unlinkSync(sibling);fs.rmdirSync(cacheBase);
  assert.deepEqual(fingerprint(path.join(external,'keep.txt')),outside);
  fs.rmSync(directory,{recursive:true,force:true});
  console.log('PASS: 10 native policy/cache scenarios; unknown, changed and redirected files preserved (synthetic payload only).');
}
if(require.main===module)main().catch(require('./package.cjs').fail);

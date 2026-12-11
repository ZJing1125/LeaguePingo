// Native test only; called by the existing isolated NSIS probe after preflight.
const fs=require('node:fs');
const path=require('node:path');
const assert=require('node:assert/strict');
const {spawn}=require('node:child_process');
const {manage}=require('./cache-maintenance.cjs');
const {ownerFile,leaseFile}=require('./installer-cache.cjs');
const {fingerprint}=require('./package-files.cjs');
const commit='0'.repeat(40);
const hashes=leaf=>Object.fromEntries(fs.readdirSync(leaf).map(name=>[name,name===leaseFile?{bytes:fs.statSync(path.join(leaf,name)).size}:fingerprint(path.join(leaf,name))]));
async function waitFor(predicate,timeout=10000) {
  const until=Date.now()+timeout;
  while(!predicate()) {if(Date.now()>=until)throw new Error('Native cache handshake timed out');await new Promise(resolve=>setTimeout(resolve,50));}
}
async function verifyRecovery({run,leaf,directory,binary,clearLeaf,legacyCache}) {
  fs.mkdirSync(legacyCache);const old=path.join(legacyCache,'installer.exe');fs.writeFileSync(old,'Legacy cache; preserve');const oldHash=fingerprint(old);
  assert.equal(run(path.join(directory,'abandoned'),'failed native installer leaves verified copy','abandon'),35);
  let before=hashes(leaf);
  assert.deepEqual(manage({commit}),{commit,state:'ready',reason:'verified',copiedInstaller:true});
  assert.deepEqual(hashes(leaf),before,'Inspect must not change cache bytes');
  assert.equal(manage({commit,apply:true}).state,'removed');
  assert.equal(fs.existsSync(leaf),false,'Maintenance itself must remove verified cache');
  assert.equal(manage({commit,apply:true}).state,'absent','Recovery is idempotent');
  assert.equal(run(path.join(directory,'failed before copy'),'failure before cached copy','missingcopy'),33);
  assert.equal(manage({commit}).copiedInstaller,false);
  assert.equal(manage({commit,apply:true}).state,'removed');assert.equal(fs.existsSync(leaf),false);
  for(const [mode,mutation,reason]of [
    ['corrupt','none','changed-copy'],['badowner','none','invalid-owner'],
    ['abandon','legacy','legacy-protocol'],['abandon','missing','unproven-ownership'],
    ['abandon','extra','unexpected-files'],['abandon','commit','invalid-owner'],['abandon','link','reparse-point'],
    ['abandon','oldmarker','unproven-ownership'],
  ]) {
    assert.equal(run(path.join(directory,'recover '+mutation+' '+mode),'recovery refusal: '+mutation+' '+mode,mode),mode==='abandon'?35:33);
    const owner=path.join(leaf,ownerFile),lease=path.join(leaf,leaseFile);
    if(['legacy','commit'].includes(mutation)) {
      const bytes=fs.readFileSync(owner),text=bytes[0]===255 && bytes[1]===254?bytes.subarray(2).toString('utf16le'):bytes.toString('utf8');
      const changed=mutation==='legacy'?text.replace(/Protocol=2/,'Protocol=1'):text.replace(commit,'1'.repeat(40));
      assert.notEqual(changed,text,'Fixture must actually change native owner');fs.writeFileSync(owner,changed);
    }
    if(mutation==='missing')fs.unlinkSync(owner);
    if(mutation==='oldmarker') {
      fs.unlinkSync(lease);const bytes=fs.readFileSync(owner);
      const text=bytes[0]===255 && bytes[1]===254?bytes.subarray(2).toString('utf16le'):bytes.toString('utf8');
      fs.writeFileSync(owner,text.replace(/^Protocol=2\r?\n/m,''));
    }
    if(mutation==='extra')fs.writeFileSync(path.join(leaf,'settings.json'),'Unknown configuration; preserve');
    let external;
    if(mutation==='link') {
      fs.unlinkSync(lease);external=path.join(directory,'linked lease outside');fs.mkdirSync(external);fs.writeFileSync(path.join(external,'keep.txt'),'preserve');
      fs.symlinkSync(external,lease,'junction');
    }
    const regular=fs.readdirSync(leaf).filter(name=>name!==leaseFile || mutation!=='link');
    before=Object.fromEntries(regular.map(name=>[name,fingerprint(path.join(leaf,name))]));
    for(const apply of [false,true]) {
      const result=manage({commit,apply});assert.equal(result.state,'preserved');assert.equal(result.reason,reason);
      assert.deepEqual(Object.fromEntries(regular.map(name=>[name,fingerprint(path.join(leaf,name))])),before);
      assert.deepEqual(fs.readdirSync(leaf).sort(),[...regular,...(mutation==='link'?[leaseFile]:[])].sort());
    }
    if(external)assert.equal(fs.readFileSync(path.join(external,'keep.txt'),'utf8'),'preserve');
    // Only now discard the already-asserted test-owned refusal fixture.
    clearLeaf(fs.readdirSync(leaf));
  }
  const folder=path.join(directory,'active native installer');
  const child=spawn(binary,['/S','--probe-mode=hold',`/D=${folder}`],{stdio:'ignore',windowsVerbatimArguments:true});
  const exited=new Promise((resolve,reject)=>{child.once('error',reject);child.once('exit',resolve);});
  try {
    await waitFor(()=>fs.existsSync(path.join(folder,'active.txt')));
    before=hashes(leaf);
    for(const apply of [false,true])assert.equal(manage({commit,apply}).reason,'busy-or-inaccessible','Active native lease must prevent recovery');
    assert.deepEqual(hashes(leaf),before);
    fs.writeFileSync(path.join(folder,'release.txt'),'release test-owned installer');
    await waitFor(()=>child.exitCode!==null);assert.equal(await exited,35);
    assert.equal(manage({commit,apply:true}).state,'removed');assert.equal(fs.existsSync(leaf),false);
  } finally {
    if(child.exitCode===null) {child.kill();await exited;} // Only this harness-owned child.
  }
  assert.deepEqual(fingerprint(old),oldHash);fs.unlinkSync(old);fs.rmdirSync(legacyCache);
  console.log('PASS: 11 native cache recovery scenarios; active install, changed/unknown/legacy data preserved; verified recovery and idempotence.');
}
module.exports={verifyRecovery};

// Build-time only. Inspect actual PE resources, never an Electron renderer.
const fs=require('node:fs');
const path=require('node:path');
const assert=require('node:assert/strict');
const {createHash}=require('node:crypto');
const {execFileSync}=require('node:child_process');
const {NtExecutable,NtExecutableResource,Resource}=require('resedit');
const root=path.resolve(__dirname,'../..');
const digest=bytes=>({bytes:bytes.length,sha256:createHash('sha256').update(bytes).digest('hex')});
function branding(version,source=root) {
  const match=/^(\d+)\.(\d+)\.(\d+)(?:-[0-9A-Za-z.-]+)?$/.exec(version);
  if(!match || match.slice(1).some(n=>Number(n)>65535))throw new Error('Invalid Windows branding version');
  const brand=JSON.parse(fs.readFileSync(path.join(source,'build/brand.json')));
  const info=JSON.parse(fs.readFileSync(path.join(source,'build/windows/info.json'))).info['0000'];
  const icon=fs.readFileSync(path.join(source,'build/windows/icon.ico'));
  assert.deepEqual(digest(icon),{bytes:brand.files['build/windows/icon.ico'].bytes,sha256:brand.files['build/windows/icon.ico'].sha256},'Brand icon integrity failed');
  const numeric=match.slice(1).map(Number).join('.')+'.0';
  return {design:brand.design,icon:digest(icon),sizes:brand.sizes,numericVersion:numeric,
    strings:{ProductName:'LeaguePingo Candidate',FileDescription:'LeaguePingo Candidate',
      CompanyName:info.CompanyName,LegalCopyright:info.LegalCopyright,
      InternalName:'LeaguePingoCandidate',OriginalFilename:'',FileVersion:version,ProductVersion:numeric}};
}
function iconFrames(icon) {
  if(icon.readUInt16LE(0)!==0 || icon.readUInt16LE(2)!==1)throw new Error('Invalid ICO');
  return Array.from({length:icon.readUInt16LE(4)},(_,i)=>{
    const p=6+i*16,size=icon.readUInt32LE(p+8),offset=icon.readUInt32LE(p+12);
    if(offset+size>icon.length)throw new Error('Invalid ICO frame');
    return {width:icon[p]||256,height:icon[p+1]||256,...digest(icon.subarray(offset,offset+size))};
  });
}
function auditBrand(file,expected,version=expected?.strings?.FileVersion) {
  assert.deepEqual(expected,branding(version),'Brand receipt differs from approved inputs');
  // Default parsing rejects a certificate table: do not retain an invalid
  // upstream signature or claim this unsigned candidate has been signed.
  const exe=NtExecutable.from(fs.readFileSync(file));
  if(exe.is32bit())throw new Error('Branding requires amd64 PE');
  const resources=NtExecutableResource.from(exe).entries;
  const versions=Resource.VersionInfo.fromEntries(resources);
  assert.equal(versions.length,1,'Expected one version resource');
  const langs=versions[0].getAllLanguagesForStringValues();
  assert.equal(langs.length,1,'Expected one version language');
  const strings=versions[0].getStringValues(langs[0]);
  for(const [key,value] of Object.entries(expected.strings))assert.equal(strings[key],value,'PE version field '+key);
  const [a,b,c,d]=expected.numericVersion.split('.').map(Number);
  const fixed=versions[0].fixedInfo;
  assert.deepEqual([fixed.fileVersionMS,fixed.fileVersionLS,fixed.productVersionMS,fixed.productVersionLS],
    [(a*65536+b)>>>0,(c*65536+d)>>>0,(a*65536+b)>>>0,(c*65536+d)>>>0],'Fixed PE versions');
  const groups=Resource.IconGroupEntry.fromEntries(resources);
  const group=groups.find(g=>g.id===1);
  assert.ok(group,'Missing primary icon group');
  const frames=group.icons.map(i=>{
    const entry=resources.find(e=>e.type===3 && e.id===i.iconID && e.lang===group.lang);
    assert.ok(entry,'Missing icon image');
    return {width:i.width||256,height:i.height||256,...digest(Buffer.from(entry.bin))};
  });
  assert.deepEqual(frames,iconFrames(fs.readFileSync(path.join(root,'build/windows/icon.ico'))),'PE icon frames differ from approved ICO');
  assert.deepEqual(frames.map(i=>i.width).sort((a,b)=>a-b),expected.sizes,'PE icon sizes');
  const manifests=resources.filter(e=>e.type===24 && e.id===1);
  assert.equal(manifests.length,1,'Missing PE manifest');
  const xml=Buffer.from(manifests[0].bin).toString('utf8');
  assert.match(xml,/<requestedExecutionLevel\b[^>]*\blevel=["']asInvoker["']/i,'Candidate must not request elevation');
  return expected;
}
function auditNativeBrand(file,expected) {
  if(process.platform!=='win32')throw new Error('Native branding verification requires Windows');
  execFileSync('powershell.exe',['-NoProfile','-NonInteractive','-Command',fs.readFileSync(path.join(__dirname,'branding-native.ps1'),'utf8')],
    {stdio:'inherit',timeout:30000,env:{...process.env,LP_BRAND_FILE:file,LP_BRAND_EXPECTED:JSON.stringify(expected)}});
}
module.exports={branding,iconFrames,auditBrand,auditNativeBrand};

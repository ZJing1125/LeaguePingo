const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const os = require('node:os');
const { spawnSync } = require('node:child_process');
const asar = require('@electron/asar');
const {NtExecutable,NtExecutableResource,Resource}=require('resedit');
const {branding,auditBrand}=require('./branding.cjs');
const {editWindowsResources}=require('app-builder-lib/out/util/resEdit');
const {hostFiles,files,fingerprint,stageApplication,removeRuntimeBootstrap,auditCandidate,auditInstalled} = require('./package-files.cjs');

function temporary(t) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(),'leaguepingo-package-'));
  t.after(()=>fs.rmSync(dir,{recursive:true,force:true}));
  return dir;
}
function write(root,name,value='fixture') {
  fs.mkdirSync(path.dirname(path.join(root,name)),{recursive:true});
  fs.writeFileSync(path.join(root,name),value);
}
function source(root) {
  write(root,'LICENSE','MIT fixture');
  write(root,'electron/package.json',JSON.stringify({dependencies:{ws:'8.23.1'}}));
  for (const file of [...hostFiles,'secret.test.js','smokeEntry.js']) write(root,'electron/dist/'+file);
  for (const file of ['index.html','hud.html','brand/icon-32.png','assets/main.js','assets/main.css']) write(root,'frontend/dist-electron/'+file);
  write(root,'electron/node_modules/ws/package.json',JSON.stringify({name:'ws',version:'8.23.1',main:'index.js',scripts:{test:'private'},keywords:['tooling'],bugs:'https://example.invalid',devDependencies:{unused:'1'}}));
  write(root,'electron/node_modules/ws/index.js');
  write(root,'collab/README.md','not for distribution');
  write(root,'AGENTS.local.md','private');
}
async function fixture(t,mutate=()=>{}) {
  const root = temporary(t);source(root);
  const stage=path.join(root,'app');
  const application=stageApplication(root,stage,'0.2.0-dev');
  mutate(stage);
  const output=path.join(root,'candidate');
  const unpacked=path.join(output,'win-unpacked');
  const executable=path.join(unpacked,'LeaguePingoCandidate.exe');
  const brand=branding('0.2.0-dev');
  const pe=NtExecutable.createEmpty(false,false),resource=NtExecutableResource.from(pe);
  Resource.VersionInfo.create({lang:1033,fixedInfo:{},strings:[{lang:1033,codepage:1200,values:{FileVersion:'45.5.0',ProductName:'Electron'}}]}).outputToResourceEntries(resource.entries);
  const manifest=Buffer.from('<assembly><requestedExecutionLevel level="asInvoker" uiAccess="false"/></assembly>');
  resource.entries.push({type:24,id:1,lang:1033,codepage:0,bin:manifest.buffer.slice(manifest.byteOffset,manifest.byteOffset+manifest.byteLength)});
  resource.outputResource(pe);write(unpacked,'LeaguePingoCandidate.exe',Buffer.from(pe.generate()));
  await editWindowsResources({file:executable,versionStrings:brand.strings,fileVersion:brand.strings.FileVersion,
    productVersion:brand.strings.ProductVersion,iconPath:path.resolve(__dirname,'../../build/windows/icon.ico'),requestedExecutionLevel:'asInvoker'});
  write(unpacked,'resources/leaguepingo-core.exe');
  await asar.createPackage(stage,path.join(unpacked,'resources/app.asar'));
  const receipt={schemaVersion:1,kind:'electron-directory-candidate',platform:'windows-amd64',commit:'b'.repeat(40),version:'0.2.0-dev',realClientAcceptance:'pending',defaultDelivery:false,branding:brand,application,
    files:files(unpacked).map(name=>({name,...fingerprint(path.join(unpacked,name))})),
  };
  return {root,stage,output,unpacked,receipt};
}
test('staging selects production host, both entries and only the runtime dependency',t=>{
  const root=temporary(t);source(root);
  const stage=path.join(root,'app');
  const names=stageApplication(root,stage,'0.2.0-dev').map(f=>f.name);
  assert.ok(names.includes('frontend/hud.html'));
  assert.ok(names.includes('node_modules/ws/index.js'));
  assert.ok(!names.some(n=>/collab|test|smokeEntry|AGENTS/.test(n)));
  const ws=JSON.parse(fs.readFileSync(path.join(stage,'node_modules/ws/package.json')));
  assert.equal(ws.scripts,undefined);assert.equal(ws.devDependencies,undefined);
  assert.throws(()=>stageApplication(root,stage,'0.2.0-dev'),/EEXIST/);
});

test('actual PE contains approved ten-frame icon, strings, fixed versions and asInvoker manifest',async t=>{
  const f=await fixture(t);
  assert.equal(auditBrand(path.join(f.unpacked,'LeaguePingoCandidate.exe'),f.receipt.branding),f.receipt.branding);
  assert.deepEqual(f.receipt.branding.sizes,[16,20,24,32,40,48,64,96,128,256]);
  assert.equal(f.receipt.branding.strings.CompanyName,'LeaguePingo');
  assert.equal(f.receipt.branding.strings.FileVersion,'0.2.0-dev');
  assert.equal(f.receipt.branding.numericVersion,'0.2.0.0');
  assert.throws(()=>branding('1.2.65536-dev'),/Invalid/);
  assert.throws(()=>branding('1.2.x'),/Invalid/);
});
test('changed PE metadata, icon, elevation or branding receipt fails even after file hashes are rewritten',async t=>{
  for(const field of ['version','fixed','icon','manifest','receipt','certificate']) {
    const f=await fixture(t),file=path.join(f.unpacked,'LeaguePingoCandidate.exe');
    const pe=NtExecutable.from(fs.readFileSync(file)),resource=NtExecutableResource.from(pe);
    if(field==='version') {
      const vi=Resource.VersionInfo.fromEntries(resource.entries)[0];
      vi.setStringValue(vi.getAllLanguagesForStringValues()[0],'ProductName','Electron');vi.outputToResourceEntries(resource.entries);
    } else if(field==='fixed') {
      const vi=Resource.VersionInfo.fromEntries(resource.entries)[0];vi.fixedInfo.productVersionLS+=1;vi.outputToResourceEntries(resource.entries);
    } else if(field==='icon') {
      const icon=resource.entries.find(e=>e.type===3);
      new Uint8Array(icon.bin)[32]^=1;
    } else if(field==='manifest') {
      const entry=resource.entries.find(e=>e.type===24),bytes=Buffer.from('<requestedExecutionLevel level="requireAdministrator"/>');
      entry.bin=bytes.buffer.slice(bytes.byteOffset,bytes.byteOffset+bytes.byteLength);
    } else if(field==='receipt') f.receipt.branding.strings.ProductName='Electron';
    resource.outputResource(pe);const bytes=Buffer.from(pe.generate());
    if(field==='certificate')bytes.writeUInt32LE(8,pe.dosHeader.newHeaderAddress+pe.newHeader.getDataDirectoryOffset()+4*8+4);
    fs.writeFileSync(file,bytes);
    f.receipt.files=f.receipt.files.map(f=>f.name==='LeaguePingoCandidate.exe'?{name:f.name,...fingerprint(file)}:f);
    assert.throws(()=>auditCandidate(f.output,f.receipt),/PE|Brand|icon|elevation|signed/i,field);
  }
});
test('unsafe resources and symlinks are rejected before staging',t=>{
  const root=temporary(t);source(root);
  write(root,'frontend/dist-electron/collab/secret.txt');
  assert.throws(()=>stageApplication(root,path.join(root,'app'),'0.2.0-dev'),/private/);
  const tree=path.join(root,'link-test');fs.mkdirSync(tree);
  // Junctions on Windows do not require developer-mode symlink privileges.
  fs.symlinkSync(path.join(root,'electron'),path.join(tree,'redirect'),'junction');
  assert.throws(()=>files(tree),/symlink/);
});
test('actual ASAR and external core audit matches exact source hashes',async t=>{
  const f=await fixture(t);
  // Test the pinned builder's real normalization, not a duplicate implementation.
  const transform=require('app-builder-lib/out/fileTransformer').createTransformer(f.stage,{},undefined,null);
  for(const name of ['package.json','node_modules/ws/package.json']) assert.equal(await transform(path.join(f.stage,name)),null);
  assert.equal(auditCandidate(f.output,f.receipt),f.receipt);
  fs.appendFileSync(path.join(f.unpacked,'resources/leaguepingo-core.exe'),'changed');
  assert.throws(()=>auditCandidate(f.output,f.receipt),/hash/);
});
test('only the copied and unchanged Electron bootstrap can be removed',t=>{
  const root=temporary(t),runtime=path.join(root,'runtime'),output=path.join(root,'candidate');
  write(runtime,'resources/default_app.asar','upstream');write(output,'resources/default_app.asar','modified');
  write(output,'resources/unknown.txt');
  assert.throws(()=>removeRuntimeBootstrap(runtime,output),/Unexpected/);
  assert.ok(fs.existsSync(path.join(output,'resources/default_app.asar')));
  write(output,'resources/default_app.asar','upstream');removeRuntimeBootstrap(runtime,output);
  assert.ok(!fs.existsSync(path.join(output,'resources/default_app.asar')));
  assert.ok(fs.existsSync(path.join(output,'resources/unknown.txt')));
  assert.ok(fs.existsSync(path.join(runtime,'resources/default_app.asar')));
});
test('final audit failures remain nonzero despite an earlier dependency exit hook',()=>{
  const script=`process.on('exit',()=>{process.exitCode=0});require(${JSON.stringify(path.join(__dirname,'package.cjs'))}).fail(new Error('synthetic final audit failure'));`;
  const result=spawnSync(process.execPath,['-e',script],{encoding:'utf8'});
  assert.equal(result.status,1);assert.match(result.stderr,/synthetic final audit failure/);
});
test('additional files, missing core and optimistic acceptance cannot be hidden in receipt',async t=>{
  const f=await fixture(t);
  write(f.unpacked,'extra.txt');
  assert.throws(()=>auditCandidate(f.output,f.receipt),/differ/);
  fs.unlinkSync(path.join(f.unpacked,'extra.txt'));
  assert.throws(()=>auditCandidate(f.output,{...f.receipt,defaultDelivery:true}),/receipt/);
  assert.throws(()=>auditCandidate(f.output,{...f.receipt,realClientAcceptance:'passed'}),/receipt/);
  assert.throws(()=>auditCandidate(f.output,{...f.receipt,files:f.receipt.files.filter(f=>!f.name.endsWith('core.exe'))}),/differ/);
});
test('ASAR source changes and injected private/development files fail closed',async t=>{
  for (const name of ['collab/README.md','preload.test.js','settings.json','extra.js']) {
    const f=await fixture(t,stage=>write(stage,name));
    assert.throws(()=>auditCandidate(f.output,f.receipt),/private|Unexpected/);
  }
  const f=await fixture(t,stage=>fs.appendFileSync(path.join(stage,'preload.js'),'changed'));
  assert.throws(()=>auditCandidate(f.output,f.receipt),/differs from source/);
});
test('builder packing configuration and default CI delivery remain independent',()=>{
  const root=path.resolve(__dirname,'../..');
  const config=fs.readFileSync(path.join(__dirname,'package.cjs'),'utf8');
  assert.match(config,/createTarget\(\['dir'\],Arch.x64\)/);
  assert.match(config,/extraResources:\[\{from:core,to:'leaguepingo-core.exe'\}\]/);
  assert.match(config,/publish:null/);
  assert.match(config,/publish:'never'/);
  const ci=fs.readFileSync(path.join(root,'.github/workflows/ci.yml'),'utf8');
  assert.ok(ci.indexOf('Build audited Electron directory candidate') > ci.indexOf('run: bash scripts/build.sh bin/leaguepingo-ci.exe'));
  assert.ok(ci.indexOf('Verify packaged Electron and external core') < ci.indexOf('Prepare development download'));
  assert.match(ci,/run: node scripts\/ci-download.mjs/);
  const download=fs.readFileSync(path.join(root,'scripts/ci-download.mjs'),'utf8');
  assert.ok(!download.includes('electron-candidate'));
});
test('unsupported host refuses candidate build without creating an output',{skip:process.platform==='win32'},()=>{
  const result=spawnSync(process.execPath,[path.join(__dirname,'package.cjs')],{encoding:'utf8'});
  assert.equal(result.status,1);assert.match(result.stderr,/Windows amd64/);
});

test('installed audit preserves unknown files while rejecting changed managed bytes and redirected paths',async t=>{
  const f=await fixture(t);
  write(f.unpacked,'resources/user-note.txt','Keep me');
  assert.equal(auditInstalled(f.unpacked,f.receipt),f.receipt);
  assert.throws(()=>auditCandidate(f.output,f.receipt),/differ/);
  fs.appendFileSync(path.join(f.unpacked,'resources/app.asar'),'changed');
  assert.throws(()=>auditInstalled(f.unpacked,f.receipt),/hash/);
  const g=await fixture(t);
  const redirected=path.join(g.root,'linked-install');fs.mkdirSync(redirected);
  fs.copyFileSync(path.join(g.unpacked,'LeaguePingoCandidate.exe'),path.join(redirected,'LeaguePingoCandidate.exe'));
  fs.symlinkSync(path.join(g.unpacked,'resources'),path.join(redirected,'resources'),'junction');
  assert.throws(()=>auditInstalled(redirected,g.receipt),/link/);
});

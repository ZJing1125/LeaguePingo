// Synthetic PE/ASAR fixtures shared by packaging/lifecycle tests only.
const fs=require('node:fs'),path=require('node:path'),os=require('node:os');
const {execFileSync}=require('node:child_process');
const {NtExecutable,NtExecutableResource,Resource}=require('resedit');
const {editWindowsResources}=require('app-builder-lib/out/util/resEdit');
const {hostFiles,stageApplication,files,fingerprint}=require('./package-files.cjs');
const {branding}=require('./branding.cjs');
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
async function fixture(t,mutate=()=>{},version='0.2.0-dev') {
  const root = temporary(t);source(root);
  const stage=path.join(root,'app');
  const application=stageApplication(root,stage,version);
  mutate(stage);
  const output=path.join(root,'candidate');
  const unpacked=path.join(output,'win-unpacked');
  const executable=path.join(unpacked,'LeaguePingoCandidate.exe');
  const brand=branding(version);
  const pe=NtExecutable.createEmpty(false,false),resource=NtExecutableResource.from(pe);
  Resource.VersionInfo.create({lang:1033,fixedInfo:{},strings:[{lang:1033,codepage:1200,values:{FileVersion:'45.5.0',ProductName:'Electron'}}]}).outputToResourceEntries(resource.entries);
  const manifest=Buffer.from('<assembly><requestedExecutionLevel level="asInvoker" uiAccess="false"/></assembly>');
  resource.entries.push({type:24,id:1,lang:1033,codepage:0,bin:manifest.buffer.slice(manifest.byteOffset,manifest.byteOffset+manifest.byteLength)});
  resource.outputResource(pe);write(unpacked,'LeaguePingoCandidate.exe',Buffer.from(pe.generate()));
  await editWindowsResources({file:executable,versionStrings:brand.strings,fileVersion:brand.strings.FileVersion,
    productVersion:brand.strings.ProductVersion,iconPath:path.resolve(__dirname,'../../build/windows/icon.ico'),requestedExecutionLevel:'asInvoker'});
  write(unpacked,'resources/leaguepingo-core.exe');
  // asar 3.4.1 resolves after out.end(), before the write stream finishes.
  // A separate writer must exit normally before bytes are copied/fingerprinted.
  execFileSync(process.execPath,['-e',"require(process.argv[1]).createPackage(process.argv[2],process.argv[3]).catch(()=>{process.exitCode=1})",
    require.resolve('@electron/asar'),stage,path.join(unpacked,'resources/app.asar')],{timeout:30000,stdio:'pipe'});
  const receipt={schemaVersion:1,kind:'electron-directory-candidate',platform:'windows-amd64',commit:'b'.repeat(40),version,realClientAcceptance:'pending',defaultDelivery:false,branding:brand,application,
    files:files(unpacked).map(name=>({name,...fingerprint(path.join(unpacked,name))})),
  };
  return {root,stage,output,unpacked,receipt};
}
const {archiveHash,compressorHash}=require('./nsis-tools.cjs');
const {guid,policy,buildInstallReceipt,installReceiptName}=require('./installer-policy.cjs');
const {withLock,create,seal}=require('./candidate-workspace.cjs');
async function ready(t,commit,project,options={}) {
  const f=await fixture(t,()=>{},options.version);project??=f.root;
  let output,state;
  await withLock(project,async token=>{
    output=create(token,commit);fs.cpSync(f.stage,path.join(output,'app'),{recursive:true});
    fs.cpSync(f.unpacked,path.join(output,'win-unpacked'),{recursive:true});
    fs.copyFileSync(path.join(f.unpacked,'resources/leaguepingo-core.exe'),path.join(output,'leaguepingo-core.exe'));
    const receipt={...f.receipt,commit};write(output,'CANDIDATE.json',JSON.stringify(receipt));
    const installReceiptPath=path.join(output,'installer',installReceiptName);
    write(output,'installer/'+installReceiptName,JSON.stringify(buildInstallReceipt(receipt),null,2)+'\n');
    write(output,'installer/candidate-policy.nsh','\ufeff'+policy(receipt,installReceiptPath));
    write(output,'installer/leaguepingo-candidate-setup.exe',options.setupBytes??'Synthetic fixture; never execute');
    await require('app-builder-lib/out/targets/blockmap/blockmap').buildBlockMap(path.join(output,'installer/leaguepingo-candidate-setup.exe'),'gzip',path.join(output,'installer/leaguepingo-candidate-setup.exe.blockmap'));
    const installer={schemaVersion:2,differentialPackage:true,kind:'electron-nsis-candidate',commit,version:receipt.version,guid,
      sourceReceiptSha256:fingerprint(path.join(output,'CANDIDATE.json')).sha256,nsisArchiveSha256:archiveHash,compressorArchiveSha256:compressorHash,
      perUser:true,forceClose:false,supportsUpgrade:false,automaticUpdate:false,installerCache:'verified-copy-removed',cacheProtocol:2,signed:false,defaultDelivery:false,realClientAcceptance:'pending',
      file:{name:'leaguepingo-candidate-setup.exe',...fingerprint(path.join(output,'installer/leaguepingo-candidate-setup.exe'))},
      blockmap:{name:'leaguepingo-candidate-setup.exe.blockmap',...fingerprint(path.join(output,'installer/leaguepingo-candidate-setup.exe.blockmap'))}};
    write(output,'installer/INSTALLER.json',JSON.stringify(installer));require('./candidate-update.cjs').writeUpdate(output);state=seal(token,commit);
  });return {project,output,state};
}
module.exports={temporary,write,source,fixture,ready};

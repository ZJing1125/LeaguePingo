const fs=require('node:fs');
const path=require('node:path');
const {execFileSync}=require('node:child_process');
const {fingerprint,auditCandidate}=require('./package-files.cjs');
const {readTools,readCompressor,archiveHash,compressorHash}=require('./nsis-tools.cjs');
const {guid,installReceiptName,buildInstallReceipt,policy,installerConfig,auditInstaller}=require('./installer-policy.cjs');
const {fail}=require('./package.cjs');
const {cacheProtocol}=require('./installer-cache.cjs');
const {withLock}=require('./candidate-workspace.cjs');
const root=path.resolve(__dirname,'../..');
const git=args=>execFileSync('git',args,{cwd:root,encoding:'utf8'}).trim();
async function main() {
  if(process.platform!=='win32' || process.arch!=='x64' || process.argv.length!==2)throw new Error('Candidate installer requires Windows amd64; no flags');
  await withLock(root,async()=>{
  execFileSync(process.execPath,['scripts/workflow.mjs','environment'],{cwd:root,stdio:'inherit'});
  const commit=git(['rev-parse','HEAD']);
  if(git(['status','--porcelain']))throw new Error('Installer requires clean committed source');
  const candidate=path.join(root,'artifacts/electron-candidate',commit);
  const sourceReceipt=path.join(candidate,'CANDIDATE.json');
  const receipt=auditCandidate(candidate,JSON.parse(fs.readFileSync(sourceReceipt)));
  if(receipt.commit!==commit)throw new Error('Installer candidate commit mismatch');
  const sourceHash=fingerprint(sourceReceipt).sha256;
  const tools=readTools(); // No implicit compiler, plugin or signing downloads.
  // Native compiler avoids the upstream .cmd wrapper's double argument parsing.
  process.env.ELECTRON_BUILDER_NSIS_DIR=path.join(tools,'windows');
  process.env.ELECTRON_BUILDER_7ZIP_PATH=readCompressor();
  process.env.ELECTRON_BUILDER_NSIS_RESOURCES_DIR=tools;
  const output=path.join(candidate,'installer');
  fs.mkdirSync(output);
  const installReceiptPath=path.join(output,installReceiptName);
  fs.writeFileSync(installReceiptPath,JSON.stringify(buildInstallReceipt(receipt),null,2)+'\n',{flag:'wx'});
  const include=path.join(output,'candidate-policy.nsh');
  fs.writeFileSync(include,'\ufeff'+policy(receipt,installReceiptPath),{flag:'wx'});
  const {build,Platform,Arch}=require('electron-builder');
  await build({projectDir:path.join(candidate,'app'),prepackaged:path.join(candidate,'win-unpacked'),
    publish:'never',targets:Platform.WINDOWS.createTarget(['nsis'],Arch.x64),
    config:{...installerConfig(root,output,include),electronVersion:receipt.electron},
  });
  auditCandidate(candidate,receipt); // NSIS must not mutate the audited runtime.
  if(sourceHash!==fingerprint(sourceReceipt).sha256 || git(['rev-parse','HEAD'])!==commit || git(['status','--porcelain']))throw new Error('Installer input changed');
  const name='leaguepingo-candidate-setup.exe';
  const result={schemaVersion:2,differentialPackage:true,kind:'electron-nsis-candidate',commit,version:receipt.version,
    guid,sourceReceiptSha256:sourceHash,nsisArchiveSha256:archiveHash,compressorArchiveSha256:compressorHash,
    perUser:true,forceClose:false,supportsUpgrade:false,automaticUpdate:false,installerCache:'verified-copy-removed',cacheProtocol,signed:false,defaultDelivery:false,
    realClientAcceptance:'pending',file:{name,...fingerprint(path.join(output,name))},blockmap:{name:name+'.blockmap',...fingerprint(path.join(output,name+'.blockmap'))}};
  fs.writeFileSync(path.join(output,'INSTALLER.json'),JSON.stringify(result,null,2)+'\n',{flag:'wx'});
  auditInstaller(candidate,receipt);
  require('./candidate-update.cjs').writeUpdate(candidate);
  console.log('PASS: internal Electron update manifest and independent blockmap chunk verification; no publishing or execution.');
  console.log('PASS: audited per-user candidate NSIS; no publishing, in-place upgrades, automatic updates or signing.');
  });
}
if(require.main===module)main().catch(fail);

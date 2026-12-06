// Windows CI-only directory candidate. No installer, publishing, updater or
// Wails delivery rotation. A current fully verified managed build is required.
const fs = require('node:fs');
const path = require('node:path');
const { execFileSync } = require('node:child_process');
const { pathToFileURL } = require('node:url');
const { files,fingerprint,stageApplication,removeRuntimeBootstrap,auditCandidate } = require('./package-files.cjs');
const {branding}=require('./branding.cjs');
const root = path.resolve(__dirname,'../..');
function run(exe,args,options={}) {
  return execFileSync(exe,args,{cwd:root,stdio:'inherit',...options});
}
function text(exe,args) { return run(exe,args,{encoding:'utf8',stdio:'pipe'}).trim(); }
async function main() {
  if (process.platform !== 'win32' || process.arch !== 'x64' || process.argv.length !== 2) throw new Error('Candidate packaging requires Windows amd64; no flags or alternate targets');
  run(process.execPath,['scripts/workflow.mjs','environment']);
  const {checkVersion} = await import(pathToFileURL(path.join(root,'scripts/version.mjs')).href);
  const version = checkVersion().value;
  const brand=branding(version);
  const commit = text('git',['rev-parse','HEAD']);
  if (!/^[a-f0-9]{40}$/.test(commit) || text('git',['status','--porcelain'])) throw new Error('Candidate requires clean committed source');
  const {manager} = await import(pathToFileURL(path.join(root,'scripts/artifacts.mjs')).href);
  const verified = manager(root).audit().current;
  if (!verified || !/^[a-f0-9]{7,40}$/.test(verified.commit) || !commit.startsWith(verified.commit)) throw new Error('Run the managed full Windows build for this commit first');
  const base = path.join(root,'artifacts/electron-candidate');
  fs.mkdirSync(base,{recursive:true});
  if (fs.realpathSync(base) !== base) throw new Error('Candidate output symlink refused');
  const output = path.join(base,commit);
  fs.mkdirSync(output); // Existing/failed candidates are preserved for inspection.
  const lock = path.join(base,'.package-lock');
  fs.mkdirSync(lock);
  try {
    // Use only the already installed locked runtime; builder must not fetch one.
    const electronRoot = path.join(root,'electron/node_modules/electron');
    const pkg = JSON.parse(fs.readFileSync(path.join(root,'electron/package.json')));
    const runtime = path.join(electronRoot,'dist');
    if (fs.readFileSync(path.join(runtime,'version'),'utf8').trim().replace(/^v/,'') !== pkg.devDependencies.electron || !fs.existsSync(path.join(runtime,'electron.exe'))) throw new Error('Install the locked Windows Electron runtime first');
    const originalRuntime=fingerprint(path.join(runtime,'electron.exe'));
    run(process.execPath,[path.join(root,'electron/node_modules/typescript/bin/tsc'),'-p','electron/tsconfig.json']);
    // frontend/dist-electron was produced by the mandatory full verify gate.
    const stage = path.join(output,'app');
    const application = stageApplication(root,stage,version);
    const core = path.join(output,'leaguepingo-core.exe');
    const buildTime = new Date().toISOString();
    run('go',['build','-trimpath','-buildvcs=false','-ldflags',`-s -w -H=windowsgui -X main.version=${version} -X main.commit=${commit} -X main.buildTime=${buildTime}`,'-o',core,'./cmd/sidecar']);
    const { build,Platform,Arch } = require('electron-builder');
    await build({projectDir:stage,publish:'never',targets:Platform.WINDOWS.createTarget(['dir'],Arch.x64),config:{
      appId:'top.lolpingo.candidate',productName:'LeaguePingo Candidate',executableName:'LeaguePingoCandidate',
      electronVersion:pkg.devDependencies.electron,electronDist:runtime,asar:true,npmRebuild:false,
      directories:{app:stage,output},files:['**/*','!collab{,/**/*}','!**/*.test.*','!**/*.map'],
      extraResources:[{from:core,to:'leaguepingo-core.exe'}],publish:null,
      copyright:brand.strings.LegalCopyright,buildVersion:version,buildNumber:'0',
      // Locked builder edits resources in JS; disabled signing skips all
      // signing/certificate discovery while retaining icon/version editing.
      win:{signExecutable:false,icon:path.join(root,'build/windows/icon.ico'),requestedExecutionLevel:'asInvoker'},
    }});
    if(fingerprint(path.join(runtime,'electron.exe')).sha256!==originalRuntime.sha256)throw new Error('Upstream Electron runtime changed during candidate branding');
    const unpacked = path.join(output,'win-unpacked');
    // Builder intentionally retains this bootstrap for custom electronDist.
    // It is not our application and must not enter the candidate receipt.
    removeRuntimeBootstrap(runtime,unpacked);
    const receipt = {schemaVersion:1,kind:'electron-directory-candidate',platform:'windows-amd64',
      version,commit,buildTime,electron:pkg.devDependencies.electron,builder:pkg.devDependencies['electron-builder'],
      defaultDelivery:false,realClientAcceptance:'pending',branding:brand,application,
      files:files(unpacked).map(name => ({name,...fingerprint(path.join(unpacked,name))})),
    };
    if (fingerprint(path.join(unpacked,'resources/leaguepingo-core.exe')).sha256 !== fingerprint(core).sha256) throw new Error('Packaged core differs from compiled core');
    auditCandidate(output,receipt);
    if (text('git',['rev-parse','HEAD']) !== commit || text('git',['status','--porcelain'])) throw new Error('Source changed during candidate packaging');
    fs.writeFileSync(path.join(output,'CANDIDATE.json'),JSON.stringify(receipt,null,2)+'\n',{flag:'wx'});
    console.log('PASS: audited Electron directory candidate; installer, update, signing and real-game acceptance remain pending.');
  } finally { fs.rmdirSync(lock); }
}
function fail(error) {
  console.error(error.message);process.exitCode=1;
  // Same safeguard as electron-builder's CLI (#2940): dependency exit hooks
  // can reset a prior exitCode. Never turn a failed final audit green.
  process.on('exit',()=>{process.exitCode=1;});
}
module.exports={fail};
if (require.main === module) main().catch(fail);

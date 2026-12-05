// Synthetic native policy regression, not a product or candidate build.
const fs=require('node:fs');
const path=require('node:path');
const os=require('node:os');
const assert=require('node:assert/strict');
const {execFileSync}=require('node:child_process');
const {readTools}=require('./nsis-tools.cjs');
const {policy,guid}=require('./installer-policy.cjs');
async function main() {
  if(process.platform!=='win32' || process.arch!=='x64' || process.argv.length!==2)throw new Error('NSIS policy probe requires Windows amd64; no flags');
  const tools=readTools(),directory=fs.mkdtempSync(path.join(os.tmpdir(),'LP NSIS Policy '));
  const target=path.join(directory,'empty target'),old=path.join(directory,'old target');
  fs.mkdirSync(target);fs.mkdirSync(old);fs.writeFileSync(path.join(old,'existing.txt'),'preserve');
  const include=path.join(directory,'policy.nsh'),source=path.join(directory,'probe.nsi'),binary=path.join(directory,'probe.exe');
  const names=[{name:'LeaguePingoCandidate.exe'},{name:'resources/app.asar'}];
  fs.writeFileSync(include,'\ufeff'+policy({commit:'0'.repeat(40),files:names}));
  const win=path.join(tools,'windows');
  const plugin=path.join(win,'Plugins/x86-unicode');
  const nsProcess=path.join(__dirname,'../node_modules/app-builder-lib/templates/nsis/include/nsProcess.nsh');
  fs.writeFileSync(source,'\ufeff'+String.raw`
Unicode true
Name "LeaguePingo synthetic NSIS policy test"
OutFile "${binary}"
RequestExecutionLevel user
!addincludedir "${path.join(win,'Include')}"
!addplugindir /x86-unicode "${plugin}"
!include LogicLib.nsh
!include FileFunc.nsh
!include "${nsProcess}"
!define INSTALL_REGISTRY_KEY "${'Software\\'+guid}"
Var installMode
!include "${include}"
Function .onInit
  StrCpy $installMode "CurrentUser"
  SetShellVarContext current
  !insertmacro customInit
FunctionEnd
Section
  !insertmacro customCheckAppRunning
  SetOutPath $INSTDIR
  FileOpen $R0 "$INSTDIR\completed.txt" w
  FileWrite $R0 "synthetic policy reached payload"
  FileClose $R0
SectionEnd
`);
  execFileSync(path.join(win,'Bin/makensis.exe'),['-V2',source],{stdio:'inherit',env:{...process.env,NSISDIR:win}});
  function run(folder,label) {
    console.log('Native policy probe:',label);
    const value=execFileSync('powershell.exe',['-NoProfile','-NonInteractive','-Command',fs.readFileSync(path.join(__dirname,'installer-process.ps1'),'utf8')],
      {encoding:'utf8',timeout:75000,env:{...process.env,LP_TEST_INSTALLER:binary,LP_TEST_INSTALL_ARGS:`/S /D=${folder}`,LP_TEST_INSTALL_PHASE:label}});
    return Number(value.trim());
  }
  assert.equal(run(old,'policy rejects existing file'),33);
  assert.equal(fs.readFileSync(path.join(old,'existing.txt'),'utf8'),'preserve');
  assert.equal(run(target,'policy allows empty directory'),0);
  assert.equal(fs.readFileSync(path.join(target,'completed.txt'),'utf8'),'synthetic policy reached payload');
  const missing=path.join(directory,'missing target');
  assert.equal(run(missing,'policy allows missing directory'),0);
  assert.equal(fs.readFileSync(path.join(missing,'completed.txt'),'utf8'),'synthetic policy reached payload');
  fs.rmSync(directory,{recursive:true,force:true});
  console.log('PASS: native NSIS policy rejects nonempty and terminates on empty directory (synthetic payload only).');
}
if(require.main===module)main().catch(require('./package.cjs').fail);

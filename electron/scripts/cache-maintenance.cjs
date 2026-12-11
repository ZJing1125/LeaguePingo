// Explicit maintenance of one owned failed-install cache, never startup work.
const fs=require('node:fs');
const path=require('node:path');
const {execFileSync}=require('node:child_process');
const {cacheRoot,ownerFile,leaseFile,cacheProtocol,cacheDirectory}=require('./installer-cache.cjs');
const {appId}=require('./installer-policy.cjs');
function argumentsFor(args) {
  if(!['inspect','clean'].includes(args[0]) || args.length!==(args[0]==='clean'?3:2) || args[0]==='clean' && args[2]!=='--apply')
    throw new Error('Usage: cache-maintenance.cjs inspect <full-commit> | clean <full-commit> --apply');
  cacheDirectory(args[1]);
  return {commit:args[1],apply:args[0]==='clean'};
}
function manage({commit,apply=false}) {
  cacheDirectory(commit);
  if(typeof apply!=='boolean')throw new Error('Invalid cache action');
  if(process.platform!=='win32' || process.arch!=='x64')throw new Error('Cache maintenance requires Windows amd64');
  let script=fs.readFileSync(path.join(__dirname,'cache-maintenance.ps1'),'utf8');
  for(const [key,value]of Object.entries({CACHE_ROOT:cacheRoot,OWNER_FILE:ownerFile,LEASE_FILE:leaseFile,PROTOCOL:String(cacheProtocol),APP_ID:appId}))
    script=script.replaceAll('@'+key+'@',value);
  const raw=execFileSync('powershell.exe',['-NoProfile','-NonInteractive','-Command',script],
    {encoding:'utf8',timeout:45000,maxBuffer:8192,env:{...process.env,LP_CACHE_COMMIT:commit,LP_CACHE_APPLY:apply?'yes':'no'}});
  const report=JSON.parse(raw.trim());
  if(report.commit!==commit || !['absent','ready','removed','preserved'].includes(report.state))throw new Error('Invalid cache maintenance result');
  return report;
}
module.exports={argumentsFor,manage};
if(require.main===module) {
  try {const options=argumentsFor(process.argv.slice(2)),result=manage(options);console.log(JSON.stringify(result));if(options.apply && result.state==='preserved')process.exitCode=2;}
  catch(error){console.error(error.message);process.exitCode=1;}
}

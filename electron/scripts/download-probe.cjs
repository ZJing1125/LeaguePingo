// Explicit offline network probe of the current audited NSIS. No public URLs.
const path=require('node:path');
const {execFileSync}=require('node:child_process');
const {withLock}=require('./candidate-workspace.cjs');
const {auditUpdate}=require('./candidate-update.cjs');
const {fingerprint}=require('./candidate-tree.cjs');
const root=path.resolve(__dirname,'../..');
async function main() {
  if(process.platform!=='win32' || process.arch!=='x64' || process.argv.length!==2)throw new Error('NSIS download probe requires Windows amd64; no flags');
  await withLock(root,async()=>{
    const commit=execFileSync('git',['rev-parse','HEAD'],{cwd:root,encoding:'utf8'}).trim();
    if(execFileSync('git',['status','--porcelain'],{cwd:root,encoding:'utf8'}).trim())throw new Error('Download probe requires clean committed source');
    const parent=execFileSync('git',['cat-file','-p',commit],{cwd:root,encoding:'utf8'}).split('\n\n',1)[0].split('\n').find(line=>/^parent [a-f0-9]{40}$/.test(line))?.slice(7);
    if(!parent)throw new Error('Current commit needs a recorded parent for the derived fixture');
    const candidate=path.join(root,'artifacts/electron-candidate',commit),m=auditUpdate(candidate);
    if(m.commit!==commit)throw new Error('Download probe candidate mismatch');
    const artifact=path.join(candidate,'installer',m.artifact.name),map=path.join(candidate,'installer',m.blockmap.name);
    const saved=fingerprint(artifact),manifest=path.join(candidate,'installer/CANDIDATE-UPDATE.json');
    let output;
    try {output=execFileSync('go',['test','-v','-count=1','-run','^TestNSISCandidateDownloadProbe$','./internal/candidateupdate'],{
      cwd:root,encoding:'utf8',timeout:150000,maxBuffer:1048576,env:{...process.env,GOTOOLCHAIN:'local',
        LP_TEST_CANDIDATE_DOWNLOAD:'1',LP_TEST_CANDIDATE_MANIFEST:manifest,LP_TEST_CANDIDATE_ARTIFACT:artifact,
        LP_TEST_CANDIDATE_BLOCKMAP:map,LP_TEST_CANDIDATE_PROOF:JSON.stringify([commit,parent])},
    });}catch(error){
      const diagnostic=String(error.stdout??'').split('\n').filter(line=>/=== RUN|--- (PASS|FAIL|SKIP)|nsis_probe_test\.go:[0-9]+:/.test(line)).slice(-40);
      for(const line of diagnostic)console.error(line.slice(0,1000));
      throw new Error('Required NSIS download probe failed; isolated evidence retained');
    }
    if(!output.includes('--- PASS: TestNSISCandidateDownloadProbe ') || output.includes('--- SKIP: TestNSISCandidateDownloadProbe'))throw new Error('Required NSIS probe did not execute');
    if(JSON.stringify(saved)!==JSON.stringify(fingerprint(artifact)))throw new Error('Audited NSIS changed during download probe');
    auditUpdate(candidate);
    for(const line of output.split('\n').filter(line=>line.includes('verified actual NSIS via loopback HTTPS:')))console.log(line.trim().replace(/^.*verified actual/,'verified actual'));
    console.log('PASS: audited NSIS full/differential/range-fallback HTTPS downloads, dual hashes and unchanged original; derived baseline only, no execution/publishing.');
  });
}
module.exports={main};
if(require.main===module)main().catch(require('./package.cjs').fail);

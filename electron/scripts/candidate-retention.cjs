// Explicit developer retention; no profile access or updater registration.
const fs=require('node:fs');
const path=require('node:path');
const {execFileSync}=require('node:child_process');
const {stateName,plan}=require('./candidate-workspace.cjs');
const {fingerprint}=require('./candidate-tree.cjs');
function native(project,input) {
  if(process.platform!=='win32' || process.arch!=='x64')throw new Error('Candidate removal requires Windows amd64');
  let raw;
  try {raw=execFileSync('go',['run','./cmd/candidateclean'],{cwd:project,input:JSON.stringify(input),encoding:'utf8',timeout:120000,maxBuffer:8192,env:{...process.env,GOTOOLCHAIN:'local'}});}
  catch(error) {if(error.status!==2 || !error.stdout)throw new Error('Native candidate cleanup could not complete');raw=error.stdout;}
  const report=JSON.parse(raw);
  if(report.commit!==input.commit || !['removed','preserved','partial'].includes(report.state))throw new Error('Invalid native candidate report');
  return report;
}
function summary(p) {
  return {current:p.current??null,unknown:p.unknown,entries:p.entries.map(e=>({commit:e.state.commit,sequence:e.state.sequence,
    status:!e.valid?'preserved-changed':e.retain?'retained':'eligible-for-native-check',files:e.state.files.length}))};
}
function sweep(token,execute=native) {
  const p=plan(token),results=[];
  for(const entry of p.entries) {
    if(entry.retain || !entry.valid)continue;
    const dir=path.join(token.base,entry.state.commit);
    const input={commit:entry.state.commit,dirs:entry.state.dirs,files:[...entry.state.files,{name:stateName,...fingerprint(path.join(dir,stateName))}]};
    const result=execute(path.resolve(token.base,'../..'),input);
    results.push(result);
    if(result.state==='removed' && fs.existsSync(dir))throw new Error('Native removal did not remove the workspace');
    if(result.state==='partial')throw new Error('Partial candidate cleanup; remaining evidence preserved');
  }
  return {before:summary(p),results};
}
module.exports={native,summary,sweep};

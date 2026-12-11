const fs=require('node:fs');
const path=require('node:path');
const {location,withLock,plan,pin}=require('./candidate-workspace.cjs');
const {ancestors}=require('./candidate-tree.cjs');
const {summary,sweep}=require('./candidate-retention.cjs');
function argumentsFor(args) {
  if(args.length===1 && args[0]==='inspect')return {action:'inspect'};
  if(args.length===2 && args[0]==='clean' && args[1]==='--apply')return {action:'clean'};
  if(args.length===3 && args[0]==='pin' && /^[a-f0-9]{40}$/.test(args[1]) && args[2]==='--apply')return {action:'pin',commit:args[1]};
  throw new Error('Usage: candidates.cjs inspect | clean --apply | pin <full-commit> --apply');
}
async function main() {
  const args=argumentsFor(process.argv.slice(2)),project=path.resolve(__dirname,'../..'),base=location(project);
  if(args.action!=='inspect' && (process.platform!=='win32' || process.arch!=='x64'))throw new Error('Candidate maintenance requires Windows amd64');
  ancestors(base,true);
  if(!fs.existsSync(base)) {console.log(JSON.stringify({current:null,unknown:0,entries:[]}));return;}
  const result=await withLock(project,token=>{
    if(args.action==='inspect')return summary(plan(token));
    if(args.action==='pin')return {retainedRollback:pin(token,args.commit),realClientAcceptance:'pending'};
    return sweep(token);
  });
  console.log(JSON.stringify(result));
}
module.exports={argumentsFor};
if(require.main===module)main().catch(require('./package.cjs').fail);

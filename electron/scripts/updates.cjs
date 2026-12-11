const fs=require('node:fs');
const path=require('node:path');
const {execFileSync}=require('node:child_process');
const {withLock,location,header,verify}=require('./candidate-workspace.cjs');
const {auditUpdate}=require('./candidate-update.cjs');
const {verifyBlockmap,reusePlan}=require('./blockmap.cjs');
const semver=require(require.resolve('semver',{paths:[require.resolve('app-builder-lib')]}));
const commit=value=>typeof value==='string' && /^[a-f0-9]{40}$/.test(value);
function argumentsFor(args) {
  if(args.length===4 && args[0]==='--from' && args[2]==='--to' && commit(args[1]) && commit(args[3]) && args[1]!==args[3])return {from:args[1],to:args[3]};
  throw new Error('Usage: updates.cjs --from <full-commit> --to <full-commit>');
}
function compare(project,from,to) {
  if(!commit(from) || !commit(to) || from===to)throw new Error('Two distinct source commits required');
  const base=location(project);
  for(const id of [from,to])verify(base,header(base,id));
  try {execFileSync('git',['merge-base','--is-ancestor',from,to],{cwd:project,stdio:'pipe',timeout:10000});}
  catch {throw new Error('Target must descend from the source commit');}
  const oldRoot=path.join(base,from),newRoot=path.join(base,to),old=auditUpdate(oldRoot),next=auditUpdate(newRoot);
  if(!semver.valid(old.version) || !semver.valid(next.version) || semver.lt(next.version,old.version))throw new Error('Update version downgrade refused');
  const blocks=(root,m)=>verifyBlockmap(path.join(root,'installer',m.artifact.name),path.join(root,'installer',m.blockmap.name));
  const plan=reusePlan(blocks(oldRoot,old),blocks(newRoot,next));
  return {kind:'electron-internal-update-comparison',from,to,platform:'windows-amd64',
    totalBytes:plan.totalBytes,reusedBytes:plan.reusedBytes,downloadBytes:plan.downloadBytes,
    blockmapBytes:next.blockmap.bytes,rangeCount:plan.operations.filter(o=>o.type==='fetch').length,
    supportsUpgrade:false,automaticUpdate:false,published:false,realClientAcceptance:'pending'};
}
async function main() {
  const args=argumentsFor(process.argv.slice(2)),project=path.resolve(__dirname,'../..');
  if(!fs.existsSync(location(project)))throw new Error('No managed candidate workspaces');
  const result=await withLock(project,()=>compare(project,args.from,args.to));console.log(JSON.stringify(result));
}
module.exports={argumentsFor,compare};
if(require.main===module)main().catch(require('./package.cjs').fail);

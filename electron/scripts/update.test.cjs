const test=require('node:test'),assert=require('node:assert/strict');
const fs=require('node:fs'),path=require('node:path');
const {randomBytes}=require('node:crypto');
const {gzipSync,gunzipSync}=require('node:zlib');
const {execFileSync}=require('node:child_process');
const {buildBlockMap}=require('app-builder-lib/out/targets/blockmap/blockmap');
const {temporary,write,ready}=require('./package-fixture.cjs');
const {hashes,readBlockmap,verifyBlockmap,reusePlan}=require('./blockmap.cjs');
const {manifestName,auditUpdate}=require('./candidate-update.cjs');
const {argumentsFor,compare}=require('./updates.cjs');
async function mapped(root,name,bytes) {
 write(root,name,bytes);const file=path.join(root,name);await buildBlockMap(file,'gzip',file+'.blockmap');
 return {file,map:verifyBlockmap(file,file+'.blockmap')};
}
test('actual builder blockmap can reconstruct changed installer bytes from verified old chunks and exact fetch ranges',async t=>{
 const root=temporary(t),oldBytes=randomBytes(2*1024*1024),nextBytes=Buffer.from(oldBytes);
 nextBytes.fill(3,800000,800100);
 const old=await mapped(root,'old.exe',oldBytes),next=await mapped(root,'next.exe',nextBytes);
 const p=reusePlan(old.map,next.map),rebuilt=Buffer.alloc(nextBytes.length);
 assert.ok(p.reusedBytes>0 && p.downloadBytes>0);assert.equal(p.totalBytes,p.reusedBytes+p.downloadBytes);
 let cursor=0;
 for(const op of p.operations) {
  assert.equal(op.to,cursor);cursor+=op.bytes;
  const source=op.type==='copy'?oldBytes.subarray(op.from,op.from+op.bytes):nextBytes.subarray(op.to,op.to+op.bytes);
  source.copy(rebuilt,op.to);
 }
 assert.deepEqual(rebuilt,nextBytes);write(root,'rebuilt.exe',rebuilt);assert.deepEqual(hashes(path.join(root,'rebuilt.exe')),hashes(next.file));
});
test('blockmap rejects malformed, oversized, incomplete and forged chunks independently of receipt hashes',async t=>{
 const root=temporary(t),f=await mapped(root,'setup.exe',randomBytes(128*1024)),mapFile=f.file+'.blockmap';
 const original=fs.readFileSync(mapFile),decoded=JSON.parse(gunzipSync(original));
 for(const mutate of [m=>m.version='3',m=>m.files[0].offset=1,m=>m.files[0].name='../file',m=>m.files[0].sizes.pop(),m=>m.files[0].sizes[0]=32769,m=>m.files[0].checksums[0]='A'.repeat(24),m=>m.extra='unknown']) {
  const changed=structuredClone(decoded);mutate(changed);fs.writeFileSync(mapFile,gzipSync(Buffer.from(JSON.stringify(changed))));
  assert.throws(()=>verifyBlockmap(f.file,mapFile));
 }
 fs.writeFileSync(mapFile,gzipSync(Buffer.alloc(8*1024*1024+1)));assert.throws(()=>readBlockmap(mapFile,128*1024));
 fs.writeFileSync(mapFile,original);fs.appendFileSync(f.file,'changed');assert.throws(()=>verifyBlockmap(f.file,mapFile));
});
function history(t) {
 const root=temporary(t);
 const git=args=>execFileSync('git',args,{cwd:root,encoding:'utf8',stdio:['ignore','pipe','pipe']}).trim();
 git(['init','--initial-branch=dev']);
 const commit=()=>{git(['-c','user.name=Fixture','-c','user.email=fixture@example.invalid','commit','--allow-empty','-m','test-owned commit']);return git(['rev-parse','HEAD']);};
 return {root,from:commit(),to:commit()};
}
test('internal update comparison verifies sealed workspaces and real git ancestry without opening an updater',async t=>{
 const h=history(t);await ready(t,h.from,h.root);await ready(t,h.to,h.root);
 const result=compare(h.root,h.from,h.to);
 assert.equal(result.kind,'electron-internal-update-comparison');assert.equal(result.published,false);assert.equal(result.automaticUpdate,false);assert.equal(result.supportsUpgrade,false);
 assert.equal(result.downloadBytes,0);assert.equal(result.reusedBytes,result.totalBytes);assert.ok(result.blockmapBytes>0);
 assert.throws(()=>compare(h.root,h.to,h.from),/descend/);
 for(const args of [[],['inspect'],['inspect','--from',h.from,'--to',h.from],['download','--from',h.from,'--to',h.to],['inspect','--root','elsewhere','--to',h.to]])assert.throws(()=>argumentsFor(args));
 assert.deepEqual(argumentsFor(['--from',h.from,'--to',h.to]),{from:h.from,to:h.to});
});
test('internal metadata refuses Wails kind, public URLs, optimistic upgrade claims and hash drift',async t=>{
 const f=await ready(t,'a'.repeat(40)),file=path.join(f.output,manifestName),original=JSON.parse(fs.readFileSync(file));
 for(const mutation of [{kind:'wails-update'},{platform:'windows-arm64'},{channel:'dev'},{supportsUpgrade:true},{automaticUpdate:true},{defaultDelivery:true},{signed:true},{realClientAcceptance:'passed'},{url:'https://example.invalid/setup.exe'},{artifact:{...original.artifact,sha512:'A'.repeat(88)}}]){
  fs.writeFileSync(file,JSON.stringify({...original,...mutation}));assert.throws(()=>auditUpdate(f.output));
 }
});
test('a descendant commit still cannot downgrade the installer version',async t=>{
 const h=history(t);await ready(t,h.from,h.root,{version:'1.0.0'});await ready(t,h.to,h.root,{version:'0.2.0-dev'});
 assert.throws(()=>compare(h.root,h.from,h.to),/downgrade/);
});

const test=require('node:test'),assert=require('node:assert/strict');
const fs=require('node:fs'),path=require('node:path');
const {ready,write}=require('./package-fixture.cjs');
const {files,fingerprint}=require('./package-files.cjs');
const {ownerName,stateName,location,withLock,create,seal,plan,pin}=require('./candidate-workspace.cjs');
const {sweep}=require('./candidate-retention.cjs');
const {argumentsFor}=require('./candidates.cjs');
test('workspace owner and complete inventory bind actual PE, ASAR, staged files, core and NSIS bytes',async t=>{
  const f=await ready(t,'1'.repeat(40));
  assert.equal(f.state.sequence,1);assert.equal(f.state.realClientAcceptance,'pending');
  assert.ok(f.state.files.some(row=>row.name==='app/frontend/hud.html'));
  assert.ok(f.state.files.some(row=>row.name===ownerName));
  assert.ok(f.state.files.some(row=>row.name==='installer/candidate-policy.nsh'));
  assert.deepEqual([...f.state.files.map(f=>f.name),stateName].sort(),files(f.output));
  await withLock(f.project,token=>{
    assert.deepEqual(seal(token,'1'.repeat(40)),f.state,'Repeated seal must not change sequence or inventory');
    assert.throws(()=>create(token,'1'.repeat(40)),/EEXIST/);
  });
});
test('local sequence retains current and prior validated comparison, with explicit older rollback choice',async t=>{
  const first=await ready(t,'1'.repeat(40));
  await ready(t,'2'.repeat(40),first.project);await ready(t,'3'.repeat(40),first.project);
  await withLock(first.project,token=>{
    let p=plan(token);assert.equal(p.current,'3'.repeat(40));assert.equal(p.entries[0].retain,false);
    assert.deepEqual(p.entries.filter(e=>e.retain).map(e=>e.state.commit),['2'.repeat(40),'3'.repeat(40)]);
    pin(token,'1'.repeat(40));p=plan(token);
    assert.deepEqual(p.entries.filter(e=>e.retain).map(e=>e.state.commit),['1'.repeat(40),'3'.repeat(40)]);
  });
});
test('unknown legacy directories and modified inventories are preserved, with valid fallback retained',async t=>{
  const f=await ready(t,'1'.repeat(40));const second=await ready(t,'2'.repeat(40),f.project);await ready(t,'3'.repeat(40),f.project);
  write(location(f.project),'4'.repeat(40)+'/settings.json','Do not read or manage this legacy configuration');
  write(second.output,'settings.json','User configuration must never enter inventory');
  await withLock(f.project,token=>{
    const p=plan(token);assert.equal(p.unknown,1);assert.equal(p.entries[1].valid,false);
    assert.equal(p.entries[0].retain,true,'Last valid comparison must survive an intervening modified candidate');
    assert.equal(fs.readFileSync(path.join(second.output,'settings.json'),'utf8'),'User configuration must never enter inventory');
  });
});
test('a modified pinned workspace cannot displace the last valid rollback',async t=>{
  const first=await ready(t,'1'.repeat(40));await ready(t,'2'.repeat(40),first.project);await ready(t,'3'.repeat(40),first.project);
  await withLock(first.project,token=>pin(token,'1'.repeat(40)));
  fs.appendFileSync(path.join(first.output,'leaguepingo-core.exe'),'changed after pin');
  await withLock(first.project,token=>{
    const p=plan(token);
    assert.deepEqual(p.entries.filter(e=>e.valid && e.retain).map(e=>e.state.commit),['2'.repeat(40),'3'.repeat(40)]);
    assert.equal(p.entries[0].valid,false);assert.equal(p.entries[0].retain,true);
    const result=sweep(token,()=>assert.fail('No valid rollback may be removed for a damaged pin'));
    assert.deepEqual(result.results,[]);
  });
});
test('unknown pin metadata, changed managed bytes and redirected directories cannot become cleanup authority',async t=>{
  const f=await ready(t,'1'.repeat(40));
  write(location(f.project),'.retention.json','{"unknown":"preserve"}');
  await withLock(f.project,token=>assert.throws(()=>pin(token,'1'.repeat(40)),/retention/));
  assert.equal(fs.readFileSync(path.join(location(f.project),'.retention.json'),'utf8'),'{"unknown":"preserve"}');
  fs.unlinkSync(path.join(location(f.project),'.retention.json')); // Asserted test-owned data only.
  fs.appendFileSync(path.join(f.output,'leaguepingo-core.exe'),'changed');
  await withLock(f.project,token=>assert.equal(plan(token).entries[0].valid,false));
  const outside=path.join(f.project,'outside');fs.mkdirSync(outside);write(outside,'note.txt','keep');
  fs.symlinkSync(outside,path.join(f.output,'redirect'),'junction');
  await withLock(f.project,token=>assert.equal(plan(token).entries[0].valid,false));
  assert.equal(fs.readFileSync(path.join(outside,'note.txt'),'utf8'),'keep');
});
test('the operation lock is exclusive and released without clearing foreign locks',async t=>{
  const f=await ready(t,'1'.repeat(40));
  await withLock(f.project,async()=>{await assert.rejects(withLock(f.project,()=>{}),/EEXIST/);});
  const lock=path.join(location(f.project),'.package-lock');fs.mkdirSync(lock);write(lock,'unknown.txt','preserve');
  await assert.rejects(withLock(f.project,()=>{}),/EEXIST/);assert.equal(fs.readFileSync(path.join(lock,'unknown.txt'),'utf8'),'preserve');
});
test('retention never dispatches current/rollback and never accepts pretend native deletion',async t=>{
  const f=await ready(t,'1'.repeat(40));await ready(t,'2'.repeat(40),f.project);await ready(t,'3'.repeat(40),f.project);
  await withLock(f.project,token=>{
    const calls=[];
    const report=sweep(token,(_root,input)=>{calls.push(input.commit);return {commit:input.commit,state:'preserved',reason:'in-use-or-inaccessible',removed:0};});
    assert.deepEqual(calls,['1'.repeat(40)]);assert.equal(report.results.length,1);
    assert.throws(()=>sweep(token,(_root,input)=>({commit:input.commit,state:'removed',reason:'verified-removal',removed:input.files.length})),/did not remove/);
    assert.ok(fs.existsSync(f.output));
  });
});
test('retention actions reject alternate roots/force and explicit repin can repair a known missing target',async t=>{
  assert.deepEqual(argumentsFor(['inspect']),{action:'inspect'});
  assert.deepEqual(argumentsFor(['clean','--apply']),{action:'clean'});
  for(const args of [[],['clean'],['inspect','--root','elsewhere'],['clean','--force'],['pin','../x','--apply'],['pin','1'.repeat(40)]])assert.throws(()=>argumentsFor(args));
  const f=await ready(t,'1'.repeat(40));
  write(location(f.project),'.retention.json',JSON.stringify({schemaVersion:1,kind:'electron-candidate-retention',commit:'9'.repeat(40)}));
  await withLock(f.project,token=>{
    assert.throws(()=>plan(token),/absent/);pin(token,'1'.repeat(40));assert.equal(plan(token).current,'1'.repeat(40));
  });
});

test('Windows native helper rotates a real sealed workspace through the stdin protocol and preserves both retained candidates', {skip:process.platform!=='win32'}, async t=>{
  const {execFileSync}=require('node:child_process');
  const f=await ready(t,'1'.repeat(40)),second=await ready(t,'2'.repeat(40),f.project),third=await ready(t,'3'.repeat(40),f.project);
  write(f.project,'go.mod','module leaguepingo\n');
  const binary=path.join(f.project,'test-owned-candidateclean.exe');
  execFileSync('go',['build','-o',binary,'./cmd/candidateclean'],{cwd:path.resolve(__dirname,'../..'),timeout:60000,stdio:'pipe'});
  await withLock(f.project,token=>{
    const result=sweep(token,(project,input)=>JSON.parse(execFileSync(binary,[],{cwd:project,input:JSON.stringify(input),encoding:'utf8',timeout:30000,stdio:['pipe','pipe','pipe']})));
    assert.equal(result.results.length,1);assert.equal(result.results[0].state,'removed');
    assert.equal(fs.existsSync(f.output),false,'Go must remove the eligible candidate itself');
    assert.deepEqual(plan(token).entries.map(e=>e.state.commit),['2'.repeat(40),'3'.repeat(40)]);
    assert.ok(fs.existsSync(path.join(second.output,stateName)));assert.ok(fs.existsSync(path.join(third.output,stateName)));
  });
});

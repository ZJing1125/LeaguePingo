const fs=require('node:fs');
const path=require('node:path');
const {createHash}=require('node:crypto');
const {safeName,auditCandidate}=require('./package-files.cjs');
const {auditInstaller,buildInstallReceipt,installReceiptName,policy}=require('./installer-policy.cjs');
const {plain,ancestors,tree,fingerprint,readJSON,parentDirectories,exactNames}=require('./candidate-tree.cjs');
const ownerName='WORKSPACE-OWNER.json',stateName='WORKSPACE.json',pinName='.retention.json';
const kind='electron-candidate-workspace',locks=new WeakSet();
const validCommit=commit=>typeof commit==='string' && /^[a-f0-9]{40}$/.test(commit);
const bytesFingerprint=bytes=>({bytes:bytes.length,sha256:createHash('sha256').update(bytes).digest('hex')});
function location(project) {return path.join(path.resolve(project),'artifacts/electron-candidate');}
async function withLock(project,action) {
  const base=location(project);ancestors(base,true);fs.mkdirSync(base,{recursive:true});ancestors(base);
  const lock=path.join(base,'.package-lock');fs.mkdirSync(lock);
  const token={base};locks.add(token);
  try{return await action(token);}finally{locks.delete(token);fs.rmdirSync(lock);}
}
function workspace(token,commit) {
  if(!locks.has(token) || !validCommit(commit))throw new Error('Candidate operation requires the owned workspace lock');
  return path.join(token.base,commit);
}
function create(token,commit) {
  const output=workspace(token,commit);fs.mkdirSync(output);
  fs.writeFileSync(path.join(output,ownerName),JSON.stringify({schemaVersion:1,kind,commit,defaultDelivery:false})+'\n',{flag:'wx'});
  return output;
}
function header(base,commit) {
  if(!validCommit(commit))throw new Error('Invalid candidate commit');
  const dir=path.join(base,commit);plain(dir,true);
  const state=readJSON(path.join(dir,stateName));
  if(Object.keys(state).sort().join(',')!=='commit,defaultDelivery,dirs,files,kind,realClientAcceptance,schemaVersion,sequence,validation')throw new Error('Unknown candidate workspace metadata');
  if(state.schemaVersion!==1 || state.kind!==kind || state.commit!==commit || !Number.isSafeInteger(state.sequence) || state.sequence<1 || state.defaultDelivery!==false || state.realClientAcceptance!=='pending' || state.validation!=='native-install-uninstall-offline' || !Array.isArray(state.files) || !Array.isArray(state.dirs) || state.files.length+state.dirs.length>10000)throw new Error('Invalid candidate workspace receipt');
  for(const row of state.files) {
    safeName(row.name);
    if(Object.keys(row).sort().join(',')!=='bytes,name,sha256')throw new Error('Unknown workspace file metadata');
    if(row.name===stateName || !Number.isSafeInteger(row.bytes) || row.bytes<0 || row.bytes>2147483648 || !/^[a-f0-9]{64}$/.test(row.sha256))throw new Error('Invalid workspace file record');
  }
  state.dirs.forEach(safeName);
  for(const required of [ownerName,'CANDIDATE.json','installer/INSTALLER.json','win-unpacked/LeaguePingoCandidate.exe','win-unpacked/resources/leaguepingo-core.exe'])
    if(!state.files.some(f=>f.name===required))throw new Error('Incomplete candidate workspace receipt');
  return state;
}
function headers(base) {
  const states=[];let unknown=0;
  for(const name of fs.readdirSync(base)) {
    if(states.length+unknown>128)throw new Error('Candidate workspace count budget exceeded');
    if(name==='.package-lock' || name===pinName)continue;
    if(name===pinName+'.next')throw new Error('Pending candidate retention write; preserve for inspection');
    if(!validCommit(name)){unknown++;continue;}
    const dir=path.join(base,name),stat=fs.lstatSync(dir);
    if(stat.isSymbolicLink() || !stat.isDirectory() || !fs.existsSync(path.join(dir,stateName))){unknown++;continue;}
    states.push(header(base,name));
    if(states.length+unknown>128)throw new Error('Candidate workspace count budget exceeded');
  }
  if(states.length+unknown>128)throw new Error('Candidate workspace count budget exceeded');
  if(new Set(states.map(s=>s.sequence)).size!==states.length)throw new Error('Duplicate candidate workspace sequence');
  return {states:states.sort((a,b)=>a.sequence-b.sequence),unknown};
}
function verify(base,state) {
  const dir=path.join(base,state.commit),actual=tree(dir);
  exactNames(actual.files,[...state.files.map(f=>f.name),stateName]);exactNames(actual.dirs,state.dirs);
  for(const row of state.files) {
    const now=fingerprint(path.join(dir,row.name));
    if(row.bytes!==now.bytes || row.sha256!==now.sha256)throw new Error('Candidate workspace hash changed');
  }
  return state;
}
function expectedFiles(output,receipt,installer) {
  const expected=new Map(receipt.application.map(row=>['app/'+row.name,{bytes:row.bytes,sha256:row.sha256}]));
  for(const row of receipt.files)expected.set('win-unpacked/'+row.name,{bytes:row.bytes,sha256:row.sha256});
  const update=require('./candidate-update.cjs').auditUpdate(output);
  expected.set('installer/'+update.blockmap.name,{bytes:update.blockmap.bytes,sha256:update.blockmap.sha256});
  expected.set('installer/CANDIDATE-UPDATE.json',fingerprint(path.join(output,'installer/CANDIDATE-UPDATE.json')));
  const core=receipt.files.find(f=>f.name==='resources/leaguepingo-core.exe');
  expected.set('leaguepingo-core.exe',{bytes:core.bytes,sha256:core.sha256});
  for(const name of [ownerName,'CANDIDATE.json','installer/INSTALLER.json'])expected.set(name,fingerprint(path.join(output,name)));
  expected.set('installer/'+installer.file.name,{bytes:installer.file.bytes,sha256:installer.file.sha256});
  const installReceiptPath=path.join(output,'installer',installReceiptName);
  expected.set('installer/'+installReceiptName,bytesFingerprint(Buffer.from(JSON.stringify(buildInstallReceipt(receipt),null,2)+'\n')));
  expected.set('installer/candidate-policy.nsh',bytesFingerprint(Buffer.from('\ufeff'+policy(receipt,installReceiptPath))));
  for(const name of ['builder-debug.yml','builder-effective-config.yaml','installer/builder-debug.yml','installer/builder-effective-config.yaml']) {
    if(fs.existsSync(path.join(output,name))) {
      if(plain(path.join(output,name)).size>4194304)throw new Error('Builder metadata budget exceeded');
      expected.set(name,fingerprint(path.join(output,name)));
    }
  }
  if(fs.existsSync(path.join(output,'.icon-ico/icon.ico')))expected.set('.icon-ico/icon.ico',receipt.branding.icon);
  return expected;
}
function seal(token,commit) {
  const output=workspace(token,commit);ancestors(output);const owner=readJSON(path.join(output,ownerName),1024);
  if(Object.keys(owner).sort().join(',')!=='commit,defaultDelivery,kind,schemaVersion' || owner.schemaVersion!==1 || owner.kind!==kind || owner.commit!==commit || owner.defaultDelivery!==false)throw new Error('Unproven candidate workspace ownership');
  const existing=headers(token.base);
  if(fs.existsSync(path.join(output,stateName)))return verify(token.base,header(token.base,commit));
  const receipt=auditCandidate(output,readJSON(path.join(output,'CANDIDATE.json')));
  if(receipt.commit!==commit)throw new Error('Workspace commit mismatch');
  const installer=auditInstaller(output,receipt),expected=expectedFiles(output,receipt,installer),actual=tree(output);
  if(actual.files.length+actual.dirs.length>=10000)throw new Error('Candidate inventory must reserve space for its receipt');
  exactNames(actual.files,[...expected.keys()]);
  const dirs=parentDirectories([...expected.keys()]);
  if(actual.dirs.includes('.icon-ico') && !dirs.includes('.icon-ico'))dirs.push('.icon-ico');
  exactNames(actual.dirs,dirs);
  for(const [name,row]of expected) {
    const now=fingerprint(path.join(output,name));
    if(now.bytes!==row.bytes || now.sha256!==row.sha256)throw new Error('Workspace output changed before sealing');
  }
  const state={schemaVersion:1,kind,commit,sequence:(existing.states.at(-1)?.sequence??0)+1,
    validation:'native-install-uninstall-offline',defaultDelivery:false,realClientAcceptance:'pending',
    files:[...expected].map(([name,row])=>({name,...row})).sort((a,b)=>a.name<b.name?-1:a.name>b.name?1:0),dirs:actual.dirs};
  fs.writeFileSync(path.join(output,stateName),JSON.stringify(state,null,2)+'\n',{flag:'wx'});return state;
}
function plan(token) {
  if(!locks.has(token))throw new Error('Candidate plan requires owned workspace lock');
  const {states,unknown}=headers(token.base),entries=states.map(state=>{
    try{verify(token.base,state);return {state,valid:true};}catch{return {state,valid:false};}
  });
  const current=states.at(-1)?.commit;
  const pinned=retentionChoice(token.base);
  if(pinned && !states.some(s=>s.commit===pinned))throw new Error('Retained candidate is absent; choose an existing validated rollback explicitly');
  const previous=entries.findLast(e=>e.valid && e.state.commit!==current)?.state.commit;
  const keep=new Set([current,pinned,previous].filter(Boolean));
  // A pinned older rollback replaces the ordinary previous comparison slot.
  const pinnedValid=entries.some(e=>e.valid && e.state.commit===pinned);
  if(pinnedValid && pinned!==current && previous!==pinned)keep.delete(previous);
  return {current,unknown,entries:entries.map(entry=>({...entry,retain:keep.has(entry.state.commit)}))};
}
function retentionChoice(base) {
  const file=path.join(base,pinName);
  if(!fs.existsSync(file))return;
  const value=readJSON(file,1024);
  if(Object.keys(value).sort().join(',')!=='commit,kind,schemaVersion' || value.schemaVersion!==1 || value.kind!=='electron-candidate-retention' || !validCommit(value.commit))throw new Error('Invalid candidate retention choice');
  return value.commit;
}
function pin(token,commit) {
  const dir=workspace(token,commit),state=header(token.base,commit);verify(token.base,state);
  retentionChoice(token.base); // Replace only known metadata, including a missing old target.
  const target=path.join(token.base,pinName),next=path.join(token.base,pinName+'.next');
  if(fs.existsSync(target))readJSON(target,1024);
  fs.writeFileSync(next,JSON.stringify({schemaVersion:1,kind:'electron-candidate-retention',commit})+'\n',{flag:'wx'});
  fs.renameSync(next,target);return path.basename(dir);
}
module.exports={ownerName,stateName,location,withLock,create,seal,plan,pin,header,verify};

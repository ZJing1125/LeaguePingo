// Developer workspace inventories, never a renderer or user-profile walker.
const fs=require('node:fs');
const path=require('node:path');
const {createHash}=require('node:crypto');
const {safeName}=require('./package-files.cjs');
function plain(file,directory=false) {
  const stat=fs.lstatSync(file);
  if(stat.isSymbolicLink() || (directory?!stat.isDirectory():!stat.isFile()))throw new Error('Candidate path is not a plain file/directory');
  return stat;
}
function ancestors(file,allowMissing=false) {
  let current=path.resolve(file);
  while(true) {
    const stat=fs.lstatSync(current,{throwIfNoEntry:false});
    if(stat) {if(stat.isSymbolicLink() || !stat.isDirectory())throw new Error('Candidate ancestor link/type refused');}
    else if(!allowMissing)throw new Error('Candidate ancestor missing');
    const parent=path.dirname(current);if(parent===current)break;current=parent;
  }
}
function tree(root) {
  plain(root,true);const files=[],dirs=[];
  function walk(relative) {
    for(const part of fs.readdirSync(path.join(root,relative))) {
      const name=safeName(relative?relative+'/'+part:part),file=path.join(root,name),stat=fs.lstatSync(file);
      if(stat.isSymbolicLink())throw new Error('Candidate tree link refused');
      if(stat.isDirectory()) {dirs.push(name);walk(name);}
      else if(stat.isFile())files.push(name);
      else throw new Error('Unsupported candidate entry');
      if(files.length+dirs.length>10000)throw new Error('Candidate tree budget exceeded');
    }
  }
  walk('');return {files:files.sort(),dirs:dirs.sort()};
}
function fingerprint(file) {
  const info=plain(file),hash=createHash('sha256'),buffer=Buffer.alloc(65536);
  if(info.size>2147483648)throw new Error('Candidate file budget exceeded');
  const fd=fs.openSync(file,'r');let bytes=0;
  try {let n;while((n=fs.readSync(fd,buffer,0,buffer.length,null))>0){bytes+=n;hash.update(buffer.subarray(0,n));}}
  finally {fs.closeSync(fd);}
  if(bytes!==info.size)throw new Error('Candidate changed while hashing');
  return {bytes,sha256:hash.digest('hex')};
}
function readJSON(file,limit=4194304) {
  if(plain(file).size>limit)throw new Error('Candidate metadata budget exceeded');
  try{return JSON.parse(fs.readFileSync(file,'utf8'));}
  catch{throw new Error('Invalid candidate metadata');}
}
function parentDirectories(names) {
  const dirs=new Set();
  for(const name of names) {
    let dir=path.posix.dirname(name);
    while(dir!=='.'){dirs.add(dir);dir=path.posix.dirname(dir);}
  }
  return [...dirs].sort();
}
function exactNames(actual,expected) {
  const a=[...actual].sort(),b=[...expected].sort();
  if(new Set(b.map(n=>n.toLowerCase())).size!==b.length || JSON.stringify(a)!==JSON.stringify(b))throw new Error('Candidate entry set changed');
}
module.exports={plain,ancestors,tree,fingerprint,readJSON,parentDirectories,exactNames};

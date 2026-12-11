// Locked builder's blockmap-v2 format. No renderer imports or network access.
const fs=require('node:fs');
const {createHash}=require('node:crypto');
const {gunzipSync}=require('node:zlib');
const {plain}=require('./candidate-tree.cjs');
const {blake2b}=require(require.resolve('@noble/hashes/blake2.js',{paths:[require.resolve('app-builder-lib')]}));
const maxInstaller=512*1024*1024,maxMap=4*1024*1024;
function hashes(file) {
  const stat=plain(file);if(stat.size<1 || stat.size>maxInstaller)throw new Error('Installer update budget exceeded');
  const sha256=createHash('sha256'),sha512=createHash('sha512'),buffer=Buffer.alloc(65536),fd=fs.openSync(file,'r');let bytes=0;
  try {let n;while((n=fs.readSync(fd,buffer,0,buffer.length,null))>0){bytes+=n;sha256.update(buffer.subarray(0,n));sha512.update(buffer.subarray(0,n));}}
  finally {fs.closeSync(fd);}
  if(bytes!==stat.size)throw new Error('Update artifact changed while hashing');
  return {bytes,sha256:sha256.digest('hex'),sha512:sha512.digest('base64')};
}
function readBlockmap(file,artifactBytes) {
  if(plain(file).size>maxMap)throw new Error('Blockmap compressed budget exceeded');
  let map;
  try {map=JSON.parse(gunzipSync(fs.readFileSync(file),{maxOutputLength:8*1024*1024}));}
  catch {throw new Error('Invalid or oversized blockmap');}
  if(!map || typeof map!=='object' || Object.keys(map).sort().join(',')!=='files,version' || map.version!=='2' || !Array.isArray(map.files) || map.files.length!==1)throw new Error('Unsupported blockmap format');
  const row=map.files[0];
  if(!row || typeof row!=='object' || Object.keys(row).sort().join(',')!=='checksums,name,offset,sizes' || row.name!=='file' || row.offset!==0 || !Array.isArray(row.sizes) || !Array.isArray(row.checksums) || !row.sizes.length || row.sizes.length>70000 || row.sizes.length!==row.checksums.length)throw new Error('Invalid blockmap layout');
  let bytes=0;
  for(let i=0;i<row.sizes.length;i++) {
    if(!Number.isSafeInteger(row.sizes[i]) || row.sizes[i]<=0 || row.sizes[i]>32768 || typeof row.checksums[i]!=='string' || !/^[A-Za-z0-9+/]{24}$/.test(row.checksums[i]))throw new Error('Invalid blockmap chunk');
    bytes+=row.sizes[i];
  }
  if(bytes!==artifactBytes)throw new Error('Blockmap does not cover exact installer bytes');
  return row;
}
function verifyBlockmap(artifact,mapFile) {
  const stat=plain(artifact);if(stat.size<1 || stat.size>maxInstaller)throw new Error('Installer update budget exceeded');
  const map=readBlockmap(mapFile,stat.size),fd=fs.openSync(artifact,'r');let offset=0;
  try {
    for(let i=0;i<map.sizes.length;i++) {
      const bytes=Buffer.alloc(map.sizes[i]);let filled=0;
      while(filled<bytes.length){const n=fs.readSync(fd,bytes,filled,bytes.length-filled,offset+filled);if(!n)throw new Error('Truncated installer');filled+=n;}
      const checksum=Buffer.from(blake2b(bytes,{dkLen:18})).toString('base64');
      if(checksum!==map.checksums[i])throw new Error('Blockmap chunk integrity failed');offset+=bytes.length;
    }
    if(fs.fstatSync(fd).size!==offset)throw new Error('Installer changed during block verification');
  } finally {fs.closeSync(fd);}
  return map;
}
function reusePlan(oldMap,newMap) {
  const old=new Map();let offset=0;
  for(let i=0;i<oldMap.sizes.length;i++) {
    old.set(oldMap.checksums[i]+':'+oldMap.sizes[i],offset);offset+=oldMap.sizes[i];
  }
  const operations=[];let target=0,reusedBytes=0;
  for(let i=0;i<newMap.sizes.length;i++) {
    const bytes=newMap.sizes[i],from=old.get(newMap.checksums[i]+':'+bytes),type=from===undefined?'fetch':'copy';
    const last=operations.at(-1);
    if(last?.type===type && (type==='fetch' || last.from+last.bytes===from))last.bytes+=bytes;
    else operations.push({type,to:target,bytes,...(type==='copy'?{from}:{})});
    if(type==='copy')reusedBytes+=bytes;target+=bytes;
  }
  return {operations,reusedBytes,downloadBytes:target-reusedBytes,totalBytes:target};
}
module.exports={maxInstaller,hashes,readBlockmap,verifyBlockmap,reusePlan};

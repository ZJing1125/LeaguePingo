// Explicit CI prerequisite; product/build commands never download compilers.
const fs = require('node:fs');
const path = require('node:path');
const tar = require('tar');
const {sha256,fingerprint} = require('./package-files.cjs');
const archiveHash='56997fdefe25e7928a1a68b4583d08b240b66cf660234053b20131a74cc082f4';
const compressorHash='be071f15bd6da2f78fe81c6ddef2009b0c4d8a51f36b780cb806c7e6df95e1b3';
const compressorURL='https://github.com/electron-userland/electron-builder-binaries/releases/download/7zip%401.0.0/7zip-win-x64.tar.gz';
const archiveURL='https://github.com/electron-userland/electron-builder-binaries/releases/download/nsis%401.2.1/nsis-bundle-3.12.tar.gz';
const root=path.resolve(__dirname,'../..');
const cache=path.join(root,'.tools/electron-nsis',archiveHash);
const compressorCache=path.join(root,'.tools/electron-7zip',compressorHash);
function toolFiles(dir,prefix='') {
  if(fs.lstatSync(dir).isSymbolicLink()) throw new Error('Tool cache link refused');
  return fs.readdirSync(dir).flatMap(name=>{
    const key=prefix?prefix+'/'+name:name,full=path.join(dir,name),stat=fs.lstatSync(full);
    if(stat.isSymbolicLink()) throw new Error('Tool cache link refused');
    if(stat.isDirectory()) return toolFiles(full,key);
    if(!stat.isFile()) throw new Error('Unsupported tool file');
    return [{name:key,...fingerprint(full)}];
  }).sort((a,b)=>a.name<b.name?-1:a.name>b.name?1:0);
}
function readTools(folder=cache) {
  const receipt=JSON.parse(fs.readFileSync(path.join(folder,'TOOLS.json')));
  if(receipt.schemaVersion!==1 || receipt.archiveHash!==archiveHash) throw new Error('Invalid NSIS tools receipt');
  const directory=path.join(folder,'nsis-bundle');
  if(JSON.stringify(toolFiles(directory))!==JSON.stringify(receipt.files)) throw new Error('NSIS tools changed');
  for(const name of ['makensis.cmd','windows/makensis.exe','windows/Bin/makensis.exe','windows/Plugins/x86-unicode/nsProcess.dll','windows/Plugins/x86-unicode/StdUtils.dll','windows/Plugins/x86-unicode/nsisunz.dll']) {
    if(!receipt.files.some(f=>f.name===name)) throw new Error('Incomplete NSIS tools');
  }
  return directory;
}
function selected(name,entry) {
  if(name.includes('\\') || name.startsWith('/') || name.split('/').some(p=>p==='..') || name.includes(':')) throw new Error('Unsafe NSIS archive path');
  const take=name==='nsis-bundle/' || /^nsis-bundle\/(?:windows(?:\/|$)|makensis\.cmd$|VERSION\.txt$|LICENSE$)/.test(name);
  if(take && !['File','Directory'].includes(entry.type)) throw new Error('NSIS archive link refused');
  return take;
}
async function extractTools(bytes,folder,expected=archiveHash) {
  if(bytes.length>16*1024*1024 || sha256(bytes)!==expected) throw new Error('NSIS archive integrity failed');
  fs.mkdirSync(folder);
  const archive=path.join(folder,'bundle.tar.gz');
  fs.writeFileSync(archive,bytes,{flag:'wx'});
  await tar.x({file:archive,cwd:folder,strict:true,filter:selected});
  fs.unlinkSync(archive);
  const files=toolFiles(path.join(folder,'nsis-bundle'));
  fs.writeFileSync(path.join(folder,'TOOLS.json'),JSON.stringify({schemaVersion:1,archiveHash:expected,files})+'\n',{flag:'wx'});
}
function selectedCompressor(name,entry) {
  if(name.includes('\\') || name.startsWith('/') || name.split('/').some(p=>p==='..') || name.includes(':')) throw new Error('Unsafe compressor archive path');
  const take=['7zip/','7zip/bin/','7zip/bin/7za.exe','7zip/LICENSE.txt','7zip/COPYING'].includes(name);
  if(take && !['File','Directory'].includes(entry.type)) throw new Error('Compressor archive link refused');
  return take;
}
async function extractCompressor(bytes,folder,expected=compressorHash) {
  if(bytes.length>4*1024*1024 || sha256(bytes)!==expected) throw new Error('Compressor archive integrity failed');
  fs.mkdirSync(folder);
  const archive=path.join(folder,'compressor.tar.gz');fs.writeFileSync(archive,bytes,{flag:'wx'});
  await tar.x({file:archive,cwd:folder,strict:true,filter:selectedCompressor});
  fs.unlinkSync(archive);
  fs.writeFileSync(path.join(folder,'TOOLS.json'),JSON.stringify({schemaVersion:1,archiveHash:expected,files:toolFiles(path.join(folder,'7zip'))})+'\n',{flag:'wx'});
}
function readCompressor(folder=compressorCache) {
  const receipt=JSON.parse(fs.readFileSync(path.join(folder,'TOOLS.json')));
  if(receipt.schemaVersion!==1 || receipt.archiveHash!==compressorHash || !receipt.files?.some(f=>f.name==='bin/7za.exe') || JSON.stringify(toolFiles(path.join(folder,'7zip')))!==JSON.stringify(receipt.files)) throw new Error('Compressor cache integrity failed');
  return path.join(folder,'7zip/bin/7za.exe');
}
async function ensure(folder,url,extract,read) {
  if(fs.existsSync(folder)) {read(folder);return;}
  fs.mkdirSync(path.dirname(folder),{recursive:true});
  if(fs.realpathSync(path.dirname(folder))!==path.dirname(folder)) throw new Error('Tool cache parent link refused');
  const response=await fetch(url,{signal:AbortSignal.timeout(120000)});
  if(!response.ok) throw new Error('Tool archive download failed');
  const chunks=[];let size=0;
  for await(const chunk of response.body) {size+=chunk.length;if(size>16*1024*1024)throw new Error('Tool archive too large');chunks.push(chunk);}
  await extract(Buffer.concat(chunks),folder);read(folder);
}
async function prepare() {
  if(process.platform!=='win32' || process.arch!=='x64' || process.env.GITHUB_ACTIONS!=='true' || process.argv.length!==2) throw new Error('NSIS preparation is an explicit Windows amd64 CI prerequisite');
  await ensure(cache,archiveURL,extractTools,readTools);
  await ensure(compressorCache,compressorURL,extractCompressor,readCompressor);
  console.log('PASS: explicitly prepared hash-verified NSIS 3.12 and 7zip tools');
}
module.exports={archiveHash,archiveURL,compressorHash,readTools,extractTools,selected,readCompressor,extractCompressor,selectedCompressor};
if(require.main===module) prepare().catch(require('./package.cjs').fail);

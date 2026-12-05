// Explicit CI prerequisite; product/build commands never download compilers.
const fs = require('node:fs');
const path = require('node:path');
const tar = require('tar');
const {sha256,fingerprint} = require('./package-files.cjs');
const archiveHash='56997fdefe25e7928a1a68b4583d08b240b66cf660234053b20131a74cc082f4';
const archiveURL='https://github.com/electron-userland/electron-builder-binaries/releases/download/nsis%401.2.1/nsis-bundle-3.12.tar.gz';
const root=path.resolve(__dirname,'../..');
const cache=path.join(root,'.tools/electron-nsis',archiveHash);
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
  for(const name of ['makensis.cmd','windows/makensis.exe','windows/Plugins/x86-unicode/nsProcess.dll','windows/Plugins/x86-unicode/StdUtils.dll','windows/Plugins/x86-unicode/nsisunz.dll']) {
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
async function prepare() {
  if(process.platform!=='win32' || process.arch!=='x64' || process.env.GITHUB_ACTIONS!=='true' || process.argv.length!==2) throw new Error('NSIS preparation is an explicit Windows amd64 CI prerequisite');
  if(fs.existsSync(cache)) {readTools();console.log('PASS: pinned NSIS tools cache verified');return;}
  fs.mkdirSync(path.dirname(cache),{recursive:true});
  if(fs.realpathSync(path.dirname(cache))!==path.dirname(cache)) throw new Error('Tool cache parent link refused');
  const response=await fetch(archiveURL,{signal:AbortSignal.timeout(120000)});
  if(!response.ok) throw new Error('NSIS archive download failed');
  const chunks=[];let size=0;
  for await(const chunk of response.body) {size+=chunk.length;if(size>16*1024*1024)throw new Error('NSIS archive too large');chunks.push(chunk);}
  await extractTools(Buffer.concat(chunks),cache);
  readTools();console.log('PASS: explicitly prepared hash-verified NSIS 3.12 tool bundle');
}
module.exports={archiveHash,archiveURL,readTools,extractTools,selected};
if(require.main===module) prepare().catch(require('./package.cjs').fail);

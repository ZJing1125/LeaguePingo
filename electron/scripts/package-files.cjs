// Candidate packaging has a separate receipt; it never registers a Wails
// binary, updates a release, or marks game acceptance. Helpers are portable.
const fs = require('node:fs');
const path = require('node:path');
const { createHash } = require('node:crypto');
const asar = require('@electron/asar');
const {branding,auditBrand}=require('./branding.cjs');

const hostFiles = ['application.js','preload.js','sidecar.js','requests.js',
  'desktopController.js','quickGate.js','placement.js','rendererMessages.js','externalURL.js','contracts.js'];
const sha256 = bytes => createHash('sha256').update(bytes).digest('hex');
const fingerprint = file => ({ bytes:fs.statSync(file).size, sha256:sha256(fs.readFileSync(file)) });
function safeName(name) {
  if (typeof name !== 'string' || !name || /[\\:\x00-\x1f]/.test(name) || name.split('/').some(p => !p || p === '.' || p === '..')) throw new Error('Unsafe package path');
  const segments = name.toLowerCase().split('/');
  if (segments.some(p => ['collab','tests','test','artifacts','.git','.tools','.leaguepingo','agents.local.md','settings.json'].includes(p)) || /\.(?:test\.[cm]?js|map|go|ts|vue|pem|pfx|key)$/i.test(name)) throw new Error('Development/private file in candidate');
  return name;
}
function files(root) {
  if (fs.lstatSync(root).isSymbolicLink() || !fs.lstatSync(root).isDirectory()) throw new Error('Package root must be a real directory');
  const result = [];
  function walk(relative) {
    for (const name of fs.readdirSync(path.join(root,relative))) {
      const key = safeName(relative ? relative+'/'+name : name);
      const stat = fs.lstatSync(path.join(root,key));
      if (stat.isSymbolicLink()) throw new Error('Package symlink refused');
      if (stat.isDirectory()) walk(key);
      else if (stat.isFile()) result.push(key);
      else throw new Error('Unsupported package entry');
      if (result.length > 10000) throw new Error('Package file limit exceeded');
    }
  }
  walk('');
  return result.sort();
}
function copyFile(from,to) {
  if (!fs.lstatSync(from).isFile() || fs.lstatSync(from).isSymbolicLink()) throw new Error('Package source must be a regular file');
  fs.mkdirSync(path.dirname(to),{recursive:true});
  fs.copyFileSync(from,to,fs.constants.COPYFILE_EXCL);
}
function stageApplication(root,stage,version) {
  fs.mkdirSync(stage); // Never merge a previous build into the candidate.
  const pkg = JSON.parse(fs.readFileSync(path.join(root,'electron/package.json')));
  fs.writeFileSync(path.join(stage,'package.json'),JSON.stringify({
    name:'leaguepingo-desktop',version,main:'application.js',license:'MIT',author:{name:branding(version).strings.CompanyName},
    description:'LeaguePingo Electron migration candidate',dependencies:pkg.dependencies,
  },null,2)+'\n',{flag:'wx'});
  for (const name of hostFiles) copyFile(path.join(root,'electron/dist',name),path.join(stage,name));
  copyFile(path.join(root,'LICENSE'),path.join(stage,'LICENSE'));
  const frontend = path.join(root,'frontend/dist-electron');
  for (const name of files(frontend)) {
    if (!/\.(?:html|js|css|png|jpg|jpeg|webp|svg|ico|woff2?)$/i.test(name)) throw new Error('Unexpected frontend resource');
    copyFile(path.join(frontend,name),path.join(stage,'frontend',name));
  }
  for (const name of ['index.html','hud.html','brand/icon-32.png']) {
    if (!fs.existsSync(path.join(stage,'frontend',name))) throw new Error('Missing candidate frontend entry');
  }
  const ws = path.join(root,'electron/node_modules/ws');
  const wsPackage = JSON.parse(fs.readFileSync(path.join(ws,'package.json')));
  if (wsPackage.version !== pkg.dependencies.ws) throw new Error('Unlocked runtime dependency');
  for (const name of files(ws)) {
    // builder also drops dependency READMEs; omit them before source hashing.
    if (name !== 'README.md') copyFile(path.join(ws,name),path.join(stage,'node_modules/ws',name));
  }
  // Keep runtime exports and license attribution. Normalize build-only metadata
  // before hashing, so builder's package.json cleanup cannot change our input.
  const wsRuntime = Object.fromEntries(['name','version','description','homepage','repository','author','license','main','exports','browser','engines','peerDependencies','peerDependenciesMeta']
    .filter(key => wsPackage[key] !== undefined).map(key => [key,wsPackage[key]]));
  fs.writeFileSync(path.join(stage,'node_modules/ws/package.json'),JSON.stringify(wsRuntime,null,2)+'\n');
  return files(stage).map(name => ({name,...fingerprint(path.join(stage,name))}));
}
function validateAppName(name) {
  safeName(name);
  if (hostFiles.includes(name) || name === 'package.json' || name === 'LICENSE') return;
  if (/^frontend\/(?:index\.html|hud\.html|(?:assets|brand)\/.+\.(?:js|css|png|jpg|jpeg|webp|svg|ico|woff2?))$/i.test(name)) return;
  if (/^node_modules\/ws\/(?:package\.json|LICENSE|README\.md|index\.js|browser\.js|wrapper\.mjs|lib\/[a-z-]+\.js)$/.test(name)) return;
  throw new Error('Unexpected ASAR entry');
}
function removeRuntimeBootstrap(runtime,unpacked) {
  const name='resources/default_app.asar';
  const target=path.join(unpacked,name),source=path.join(runtime,name);
  if (!fs.existsSync(target)) return;
  if (!fs.lstatSync(target).isFile() || !fs.existsSync(source) || !fs.lstatSync(source).isFile() || fingerprint(target).sha256 !== fingerprint(source).sha256) throw new Error('Unexpected runtime bootstrap content');
  // Only the verified copy in this newly-created candidate is ours to remove.
  fs.unlinkSync(target);
}
function checkedFile(root,name) {
  safeName(name);
  if(fs.lstatSync(root).isSymbolicLink())throw new Error('Installed root link refused');
  let current=root;
  for(const part of name.split('/')) {
    current=path.join(current,part);
    if(fs.lstatSync(current).isSymbolicLink())throw new Error('Installed file link refused');
  }
  if(!fs.statSync(current).isFile())throw new Error('Managed installed file missing');
  return current;
}
function auditApplication(unpacked,receipt,exact) {
  if (receipt.schemaVersion !== 1 || receipt.kind !== 'electron-directory-candidate' || receipt.platform !== 'windows-amd64' || !/^[a-f0-9]{40}$/.test(receipt.commit) || receipt.realClientAcceptance !== 'pending' || receipt.defaultDelivery !== false) throw new Error('Invalid candidate receipt');
  const expected = receipt.files.map(f => safeName(f.name));
  if (new Set(expected).size !== expected.length || exact && JSON.stringify(files(unpacked)) !== JSON.stringify([...expected].sort())) throw new Error('Candidate files differ from receipt');
  for (const file of receipt.files) {
    const info = fingerprint(checkedFile(unpacked,file.name));
    if (info.bytes !== file.bytes || info.sha256 !== file.sha256) throw new Error('Candidate hash mismatch');
    if (file.name.startsWith('resources/') && !['resources/app.asar','resources/leaguepingo-core.exe'].includes(file.name)) throw new Error('Unexpected external resource: '+file.name);
  }
  for (const required of ['LeaguePingoCandidate.exe','resources/app.asar','resources/leaguepingo-core.exe']) {
    if (!expected.includes(required)) throw new Error('Missing candidate executable or resource');
  }
  auditBrand(path.join(unpacked,'LeaguePingoCandidate.exe'),receipt.branding,receipt.version);
  const archive = path.join(unpacked,'resources/app.asar');
  asar.uncache(archive);
  const entries = asar.listPackage(archive).map(name => name.replaceAll('\\','/').replace(/^\//,'')).filter(name => {
    safeName(name);
    // ASAR's public path API splits directories with the host separator.
    // Receipts stay POSIX; lookups must use native separators on Windows.
    const stat = asar.statFile(archive,path.normalize(name),false);
    if (stat.link || stat.unpacked) throw new Error('ASAR links/unpacked entries refused');
    return !stat.files;
  }).sort();
  entries.forEach(validateAppName);
  const sourceNames = receipt.application.map(f => f.name).sort();
  if (new Set(sourceNames).size !== sourceNames.length || JSON.stringify(entries) !== JSON.stringify(sourceNames)) throw new Error('ASAR files differ from staged source');
  for (const file of receipt.application) {
    const value = asar.extractFile(archive,path.normalize(file.name));
    if (value.length !== file.bytes || sha256(value) !== file.sha256) throw new Error('ASAR content differs from source');
  }
  for (const name of [...hostFiles,'frontend/index.html','frontend/hud.html','package.json','LICENSE','node_modules/ws/package.json']) {
    if (!entries.includes(name)) throw new Error('Missing runtime application file');
  }
  const pkg = JSON.parse(asar.extractFile(archive,'package.json'));
  if (pkg.version !== receipt.version || pkg.main !== 'application.js' || pkg.devDependencies || pkg.scripts || pkg.build || Object.keys(pkg.dependencies ?? {}).join(',') !== 'ws') throw new Error('Unexpected packaged metadata');
  return receipt;
}
function auditCandidate(output,receipt) {return auditApplication(path.join(output,'win-unpacked'),receipt,true);}
// Installed users can add files. Verify only managed bytes; do not read their
// extra files or let them enter an uninstall/deletion list.
function auditInstalled(root,receipt) {return auditApplication(root,receipt,false);}
module.exports = { hostFiles,sha256,fingerprint,safeName,files,stageApplication,removeRuntimeBootstrap,auditCandidate,auditInstalled };

// Internal update metadata only. No feed URL, downloader or installer executor.
const fs=require('node:fs');
const path=require('node:path');
const {isDeepStrictEqual}=require('node:util');
const {auditCandidate,fingerprint}=require('./package-files.cjs');
const {auditInstaller}=require('./installer-policy.cjs');
const {readJSON}=require('./candidate-tree.cjs');
const {hashes,verifyBlockmap}=require('./blockmap.cjs');
const manifestName='installer/CANDIDATE-UPDATE.json';
function expected(candidate) {
  const receipt=auditCandidate(candidate,readJSON(path.join(candidate,'CANDIDATE.json'))),installer=auditInstaller(candidate,receipt);
  const artifact=path.join(candidate,'installer',installer.file.name),map=path.join(candidate,'installer',installer.blockmap.name);
  verifyBlockmap(artifact,map);
  return {schemaVersion:1,kind:'electron-internal-update-candidate',channel:'internal',platform:'windows-amd64',
    commit:receipt.commit,version:receipt.version,sourceReceiptSha256:fingerprint(path.join(candidate,'CANDIDATE.json')).sha256,
    installerReceiptSha256:fingerprint(path.join(candidate,'installer/INSTALLER.json')).sha256,
    supportsUpgrade:false,automaticUpdate:false,signed:false,defaultDelivery:false,realClientAcceptance:'pending',
    artifact:{name:installer.file.name,...hashes(artifact)},blockmap:{name:installer.blockmap.name,...hashes(map)}};
}
function writeUpdate(candidate) {
  const manifest=expected(candidate);
  fs.writeFileSync(path.join(candidate,manifestName),JSON.stringify(manifest,null,2)+'\n',{flag:'wx'});return manifest;
}
function auditUpdate(candidate) {
  const manifest=readJSON(path.join(candidate,manifestName),8192);
  if(!isDeepStrictEqual(manifest,expected(candidate)))throw new Error('Internal update identity or integrity mismatch');
  return manifest;
}
module.exports={manifestName,writeUpdate,auditUpdate};

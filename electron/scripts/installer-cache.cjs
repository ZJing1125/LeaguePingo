const fs=require('node:fs');
const path=require('node:path');
const cacheRoot='LeaguePingoCandidateInstallCache';
const ownerFile='.owner.ini';
const leaseFile='.install.lock';
const cacheProtocol=2;
const legacyCacheRoot='leaguepingo-desktop-updater';
function cacheDirectory(commit) {
  if(!/^[a-f0-9]{40}$/.test(commit))throw new Error('Invalid installer cache commit');
  return `${cacheRoot}/${commit}`;
}
function cacheRelative(commit) {return cacheDirectory(commit)+'/installer.exe';}
function cachePolicy(commit,appId) {
  const directory=cacheDirectory(commit);
  if(!/^[a-z0-9.]+$/.test(appId))throw new Error('Invalid installer cache identity');
  return fs.readFileSync(path.join(__dirname,'installer-cache.nsh'),'utf8')
    .replaceAll('@CACHE_ROOT@',cacheRoot).replaceAll('@CACHE_DIR@',directory.replaceAll('/','\\'))
    .replaceAll('@OWNER_FILE@',ownerFile).replaceAll('@LEASE_FILE@',leaseFile).replaceAll('@PROTOCOL@',String(cacheProtocol))
    .replaceAll('@COMMIT@',commit).replaceAll('@APP_ID@',appId);
}
module.exports={cacheRoot,legacyCacheRoot,ownerFile,leaseFile,cacheProtocol,cacheDirectory,cacheRelative,cachePolicy};

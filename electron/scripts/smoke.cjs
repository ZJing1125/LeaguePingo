// Real Electron + both Vue entries + isolated Go. Never discovers a game or
// starts native input hooks. This is not Windows/game acceptance.
const assert = require('node:assert/strict');
const { execFileSync } = require('node:child_process');
const { mkdtempSync, rmSync } = require('node:fs');
const { tmpdir } = require('node:os');
const { join, resolve } = require('node:path');
const { _electron } = require('../../frontend/node_modules/playwright');
const { entryWindow } = require('../dist/smokeEntry');

async function run() {
  const directory=mkdtempSync(join(tmpdir(),'leaguepingo-desktop-'));
  const binary=join(directory,process.platform==='win32'?'core.exe':'core');
  let desktop;
  const errors=[];
  try {
    execFileSync('go',['build','-o',binary,'./cmd/sidecar'],{cwd:resolve(__dirname,'../..'),stdio:'inherit'});
    desktop=await _electron.launch({
      executablePath:require('electron'),
      args:[...(process.platform==='linux'?['--no-sandbox']:[]),resolve(__dirname,'..')],
      env:{...process.env,LP_CORE_PATH:binary,LEAGUEPINGO_OFFLINE_SMOKE:'1',LP_TEST_DESKTOP_DIR:join(directory,'desktop'),APPDATA:directory,XDG_CONFIG_HOME:directory},
      timeout:30000,
    });
    const observe=page=>page.on('pageerror',error=>errors.push(error.message));
    desktop.on('window',observe);
    desktop.windows().forEach(observe);
    const main=await entryWindow(desktop,'index.html');
    await main.waitForSelector('.desktop-app',{timeout:15000});
    const windows=await desktop.evaluate(({BrowserWindow})=>BrowserWindow.getAllWindows().map(window=>({url:window.webContents.getURL(),sandbox:window.webContents.getLastWebPreferences().sandbox})));
    assert.equal(windows.length,2);assert.ok(windows.every(window=>window.sandbox===true));
    const hud=await entryWindow(desktop,'hud.html');
    assert.ok(hud,'missing HUD entry');
    await hud.waitForSelector('.overlay-shell',{state:'attached',timeout:15000});
    const runtime=await main.evaluate(async()=>({bridge:!!window.leaguepingo,node:typeof window.require,info:await window.leaguepingo.call('Info',[],crypto.randomUUID())}));
    assert.equal(runtime.bridge,true);assert.equal(runtime.node,'undefined');assert.equal(runtime.info.ok,true);
    assert.equal(runtime.info.value.autoAnalysisBrief,false);
    const host=await main.evaluate(()=>window.leaguepingo.control('HostStatus'));
    assert.equal(host.state,'inactive');assert.equal(host.stage,'inactive');
    assert.deepEqual(host.access,{self:'unknown',client:'unknown',game:'unknown',elevationMismatch:false});
    const foreign=await hud.evaluate(()=>window.leaguepingo.control('HostStatus').then(()=>true,()=>false));
    assert.equal(foreign,false,'HUD cannot invoke main-only host diagnostics');
    const forbidden=await main.evaluate(()=>window.leaguepingo.call('../../lifecycle/shutdown',[],crypto.randomUUID()));
    assert.equal(forbidden.ok,false);
    await main.evaluate(()=>window.leaguepingo.control('Close'));
    assert.equal(await desktop.evaluate(({BrowserWindow})=>BrowserWindow.getAllWindows().find(window=>window.webContents.getURL().endsWith('index.html')).isVisible()),false);
    assert.deepEqual(errors,[]);
    console.log('PASS: native Electron sandbox, Vue main/HUD, Go bridge, whitelist and close-to-tray (offline).');
  } catch(error) {
    // Offline-only diagnostics: entry URLs and JS errors, never bootstrap data,
    // IPC credentials or real player responses. Keep all original assertions.
    console.error('Native entry diagnostics:',JSON.stringify({windows:desktop?.windows().map(page=>page.url()),errors}));
    throw error;
  } finally {
    if(desktop) await desktop.close();
    rmSync(directory,{recursive:true,force:true,maxRetries:5,retryDelay:100});
  }
}
run().catch(error=>{console.error(error);process.exitCode=1;});

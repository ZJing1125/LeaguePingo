import { app, BrowserWindow, globalShortcut, ipcMain, Menu, nativeImage, screen, shell, Tray } from 'electron';
import path from 'node:path';
import { mkdirSync } from 'node:fs';
import { readBootstrap, type HostEvent } from './contracts';
import { Sidecar } from './sidecar';
import { Requests, allowedHUDCall } from './requests';
import { DesktopController } from './desktopController';
import { dock, panel, fit, gameHUD, separateDisplays } from './placement';
import { RendererMessages } from './rendererMessages';
import { externalGuideURL } from './externalURL';

const core = new Sidecar();
// Native smoke runs must never restore saved automation or write user settings.
if (process.env.LEAGUEPINGO_OFFLINE_SMOKE === '1' && process.env.LP_TEST_DESKTOP_DIR) {
  if (!path.isAbsolute(process.env.LP_TEST_DESKTOP_DIR)) throw new Error('Invalid isolated desktop directory');
  mkdirSync(process.env.LP_TEST_DESKTOP_DIR,{recursive:true});
  app.setPath('userData',process.env.LP_TEST_DESKTOP_DIR);
} else {
  // Keep source/package profiles aligned with the explicit migration tool.
  const profile = path.join(app.getPath('appData'),'leaguepingo-desktop');
  mkdirSync(profile,{recursive:true});
  app.setPath('userData',profile);
}
const requests = new Requests();
let mainWindow: BrowserWindow;
let hud: BrowserWindow;
let controller: DesktopController;
let tray: Tray | undefined;
let quitting = false;
let syncing = false;
let initialised = false;
let reconnects = 0;
let reconnectTimer: ReturnType<typeof setTimeout> | undefined;
const mainMessages = new RendererMessages(), hudMessages = new RendererMessages();
let replay: HostEvent[] = [];
let syncVersion = 0;
let panelBounds: Electron.Rectangle | undefined;
const geometryTimers = new Map<BrowserWindow,ReturnType<typeof setTimeout>>();
let lastExternal = 0;

const topics: Record<string, string> = {
  'engine.snapshot':'leaguepingo:snapshot', 'player.updated':'leaguepingo:player-updated',
  'guide.state':'leaguepingo:guide', 'automation.accept':'leaguepingo:auto-accept',
  'automation.postgame':'leaguepingo:post-game', 'live.snapshot':'leaguepingo:live',
};

function send(name: string, data: unknown, sender?: string) {
  if (quitting) return;
  const value = { name, data, sender };
  if (!mainWindow || mainWindow.isDestroyed()) return;
  if (name !== 'leaguepingo:sleep' && !mainWindow.isVisible()) mainMessages.add(value);
  else mainWindow.webContents.send('core:event',value);
  if (name !== 'leaguepingo:sleep' && hud && !hud.isDestroyed()) {
    if (hud.isVisible()) hud.webContents.send('core:event',value);
    else hudMessages.add(value);
  }
}

function showMain() {
  if (!mainWindow || mainWindow.isDestroyed()) return;
  controller.releaseMain();
  mainWindow.show(); mainWindow.restore(); mainWindow.focus();
  send('leaguepingo:sleep',false);
}

function apply(event: HostEvent) {
  if (event.topic === 'engine.snapshot') controller.observe(event.payload);
  if (event.topic === 'live.snapshot') controller.observeLive(event.payload);
  if (event.topic === 'hold.trim') controller.trimQuick(event.payload.press,event.payload.keys);
  if (event.topic === 'hold.state') controller.holdChanged(event.payload);
  if (event.topic === 'window.frame') controller.frameChanged(event.payload);
  if (event.topic === 'window.toggle') controller.triggerToggle();
  const name = topics[event.topic];
  if (name) send(name,event.payload);
}

async function resynchronize() {
  const version = ++syncVersion;
  syncing = true;
  replay = [];
  try {
    const data = readBootstrap(await core.bootstrap());
    if (quitting || version !== syncVersion) return;
    if (!initialised) {
      const savedOverlay = data.settings.overlay;
      panelBounds = savedOverlay && (savedOverlay.x !== 0 || savedOverlay.y !== 0) ? savedOverlay : undefined;
      controller.initialise(data); initialised = true;
      if (!data.snapshot.connected || !['GameStart','InProgress'].includes(data.snapshot.phase)) mainWindow.show();
    }
    else {
      controller.observe(data.snapshot);
      if (data.host?.frame) controller.frameChanged(data.host.frame);
      controller.holdChanged({visible:data.host?.holdVisible === true,available:data.host?.holdAvailable === true,warning:data.host?.holdWarning,connectionId:data.host?.holdConnectionId,gameId:data.host?.holdGameId,gameRevision:data.host?.holdGameRevision});
    }
    send('leaguepingo:snapshot',data.snapshot);
    send('leaguepingo:guide',data.guides);
    controller.observeLive(data.live);
    send('leaguepingo:live',data.live);
    for (const event of replay) apply(event);
    controller.resume();reconnects = 0;
  } catch { if (version === syncVersion) disconnected(); }
  finally { if (version === syncVersion) { syncing = false; replay = []; } }
}

function disconnected() {
  if (quitting || reconnectTimer) return;
  syncVersion++;syncing = false;replay = [];
  send('leaguepingo:live',null);
  core.disconnect();controller?.suspend();
  // Never leave a stale HUD or restart a core with ambiguous write outcomes.
  if (reconnects >= 3) { process.stderr.write('Desktop event transport unavailable\n');app.quit();return; }
  const delay = 500 * 2 ** reconnects++;
  reconnectTimer = setTimeout(() => { reconnectTimer = undefined; if (!quitting) core.connect(); }, delay);
}

function verify(event: Electron.IpcMainInvokeEvent | Electron.IpcMainEvent) {
  const window = BrowserWindow.fromWebContents(event.sender);
  if (quitting || ![mainWindow,hud].includes(window!) || event.senderFrame !== event.sender.mainFrame) throw new Error('Forbidden caller');
  return window!;
}

function installIPC() {
  ipcMain.on('hud:caption-empty',(event,revision:unknown)=>{
    try {
      if (verify(event)===hud && typeof revision==='number' && Number.isSafeInteger(revision)) controller.captionEmpty(revision);
    } catch { /* Ignore stale windows and foreign frames. */ }
  });
  ipcMain.on('hud:ready',(event,token:unknown)=>{
    try {
      if (verify(event)===hud && typeof token==='number' && Number.isSafeInteger(token)) controller.quickReady(token);
    } catch { /* Ignore stale windows and foreign frames. */ }
  });
  ipcMain.handle('core:call',(event,method: unknown,args: unknown,id: unknown) => {
    const caller = verify(event);
    if (typeof method !== 'string' || !Array.isArray(args) || args.length > 8) return { ok:false,error:{code:'InvalidResponse'} };
    if (caller === hud && !allowedHUDCall(method,args) || caller === mainWindow && method === 'AuxiliaryReady') {
      return {ok:false,error:{code:'Unsupported'}};
    }
    return requests.run(event.sender.id,id,signal => controller.call(method,args,signal));
  });
  ipcMain.on('core:cancel',(event,id) => { try { verify(event);requests.cancel(event.sender.id,id); } catch { /* Ignore foreign frames. */ } });
  ipcMain.handle('window:control',(event,action: unknown) => {
    const window = verify(event);
    if (window === hud && action !== 'IsFocused' && action !== 'IsMaximised') throw new Error('Forbidden caller');
    switch (action) {
      case 'IsMaximised': return window.isMaximized();
      case 'IsFocused': return window.isFocused();
      case 'Minimise': window.minimize(); return;
      case 'ToggleMaximise': if (window.isMaximized()) window.unmaximize(); else window.maximize(); return;
      case 'Close': window.close(); return;
      case 'HostStatus':
        if (window !== mainWindow) throw new Error('Forbidden caller');
        return core.request('/api/v1/host/status',undefined,AbortSignal.timeout(1200));
      default: throw new Error('Unsupported window action');
    }
  });
}

const captionPreview = process.env.LEAGUEPINGO_U3_CAPTION === '1';
const residentCaption = (process.env.LEAGUEPINGO_U3_CAPTION ?? (app.isPackaged ? 'resident' : '')) === 'resident';
const workspacePreview = (process.env.LEAGUEPINGO_WORKSPACE ?? (app.isPackaged ? '1' : '0')) === '1';

function createWindows() {
  const preload = path.join(__dirname,'preload.js');
  mainWindow = new BrowserWindow({width:1280,height:800,minWidth:880,minHeight:640,title:'LeaguePingo',frame:false,show:false,webPreferences:{preload,contextIsolation:true,nodeIntegration:false,sandbox:true}});
  hud = new BrowserWindow({width:1100,height:640,minWidth:28,minHeight:200,title:'LeaguePingo',frame:false,transparent:true,backgroundColor:'#00000000',show:false,skipTaskbar:true,hasShadow:false,focusable:false,webPreferences:{preload,contextIsolation:true,nodeIntegration:false,sandbox:true,backgroundThrottling:false}});
  hud.setIgnoreMouseEvents(true);
  controller = new DesktopController({
    main:mainWindow,hud,call:(method,args,signal) => core.call(method,args,signal),
    register:(key,callback) => globalShortcut.register(key,callback),unregister:key => globalShortcut.unregister(key),
    quick:data=>{
      if (!quitting && !hud.isDestroyed()) hud.webContents.send('core:event',{name:'leaguepingo:quick',data});
    },
    prepareHUD:() => {
      if (hud.isVisible()) return;
      hudMessages.flush(value => hud.webContents.send('core:event',value));
      hud.webContents.send('core:event',{name:'leaguepingo:sleep',data:false});
    },
    captionPreview, residentCaption,
    canKeepMain:physical => separateDisplays(screen, mainWindow.getBounds(), physical),
    gameHUD:(rect,mode) => gameHUD(screen,rect,mode),
    emit:send,place:(rect,width,collapsed) => dock(screen,rect,workspacePreview ? 324 : width,collapsed,workspacePreview ? 44 : 28),panel:() => panelBounds ? fit(screen,panelBounds) : panel(screen),
    fit:(rect,main) => fit(screen,rect,main ? {width:880,height:640} : undefined),
    focusGame:(own,connection,game,revision,signal) => core.request('/api/v1/window/focus-game',[own,connection,game,revision],signal ? AbortSignal.any([signal,AbortSignal.timeout(800)]) : AbortSignal.timeout(800)),
    authorizeGame:(own,connection,game,revision,signal) => core.request('/api/v1/window/authorize-game',[own,connection,game,revision],signal ? AbortSignal.any([signal,AbortSignal.timeout(800)]) : AbortSignal.timeout(800)),
  });
  for (const window of [mainWindow,hud]) {
    const id = window.webContents.id;
    window.webContents.setWindowOpenHandler(({url}) => {
      const target=externalGuideURL(url);
      if (target && window.isFocused() && Date.now()-lastExternal >= 1000) {
        lastExternal=Date.now();void shell.openExternal(target).catch(() => {});
      }
      return {action:'deny'};
    });
    window.webContents.on('will-navigate',event => event.preventDefault());
    window.webContents.on('will-attach-webview',event => event.preventDefault());
    window.webContents.on('render-process-gone',() => { requests.close(id);if (!quitting) app.quit(); });
    window.on('closed',() => requests.close(id));
    window.on('close',event => { if (!quitting) { event.preventDefault(); if (window === mainWindow) window.hide(); else void controller.call('HideOverlay',[]); } });
    window.on('move',() => rememberGeometry(window));
    window.on('resize',() => rememberGeometry(window));
  }
  for (const [native,event] of Object.entries({maximize:'WindowMaximise',unmaximize:'WindowUnMaximise',restore:'WindowRestore',focus:'WindowFocus',blur:'WindowLostFocus'})) {
    mainWindow.on(native as 'focus',() => send(`common:${event}`,null,'main'));
  }
  mainWindow.on('hide',() => send('leaguepingo:sleep',true));
  mainWindow.on('move',() => controller.recheckMain());
  mainWindow.on('resize',() => controller.recheckMain());
  mainWindow.on('minimize',() => controller.releaseMain());
  mainWindow.on('show',() => {
    mainMessages.flush(value => mainWindow.webContents.send('core:event',value));
    send('leaguepingo:sleep',false);
  });
  hud.on('hide',() => hud.webContents.send('core:event',{name:'leaguepingo:sleep',data:true}));
  screen.on('display-metrics-changed',() => controller.refreshDisplays());
  screen.on('display-added',() => controller.refreshDisplays());
  screen.on('display-removed',() => controller.refreshDisplays());
}

function rememberGeometry(window: BrowserWindow) {
  clearTimeout(geometryTimers.get(window));
  if (quitting || !initialised || window.isDestroyed() || window.isMaximized() || window.isMinimized() || window === hud && controller.getStatus().mode !== 'persistent') return;
  geometryTimers.set(window,setTimeout(() => {
    geometryTimers.delete(window);
    if (quitting || window.isDestroyed() || window === hud && controller.getStatus().mode !== 'persistent') return;
    const bounds = window.getBounds();
    if (window === hud) panelBounds = bounds;
    void core.request('/api/v1/window/save-bounds',[window === mainWindow,bounds]).catch(() => {});
  },400));
}

async function start() {
  const binary = app.isPackaged ? path.join(process.resourcesPath,'leaguepingo-core.exe') : process.env.LP_CORE_PATH;
  if (!binary || !path.isAbsolute(binary)) throw new Error('LP_CORE_PATH must be absolute');
  core.on('closed',() => { if (!quitting) app.quit(); });
  await core.start(binary,[],path.join(app.getPath('userData'),'core'));
  if (quitting) return;
  createWindows(); installIPC();
  const root = app.isPackaged ? path.join(__dirname,'frontend') : path.resolve(__dirname,'../../frontend/dist-electron');
  tray = new Tray(nativeImage.createFromPath(path.join(root,'brand/icon-32.png')));
  tray.setToolTip('LeaguePingo');
  tray.setContextMenu(Menu.buildFromTemplate([
    {label:'打开 LeaguePingo',click:showMain},
    {label:'对局中保留副屏主窗（本次运行）',type:'checkbox',checked:false,
      click:item => controller.setKeepSecondary(item.checked)},
    {label:'显示／收起游戏助手',click:() => { void controller.call('ToggleOverlay',[]).catch(() => {}); }},
    {type:'separator'},{label:'退出',click:() => app.quit()},
  ]));
  tray.on('click',showMain);
  const query: Record<string, string> = { view: 'companion' };
  if (captionPreview) query.caption = '1';
  if (workspacePreview) query.workspace = '1';
  const mainQuery: Record<string,string> = {};
  if (workspacePreview) mainQuery.workspace = '1';
  if (residentCaption) mainQuery.resident = '1';
  await Promise.all([
    mainWindow.loadFile(path.join(root,'index.html'),{query:mainQuery}),
    hud.loadFile(path.join(root,'hud.html'),{query}),
  ]);
  core.on('snapshot',(event: HostEvent) => {
    if (event.topic === 'transport.ready') { void resynchronize(); return; }
    if (syncing) { if (replay.length < 64) replay.push(event); else disconnected(); }
    else apply(event);
  });
  core.on('disconnected',disconnected);
  core.connect();
}

if (!app.requestSingleInstanceLock()) app.quit();
else {
  app.on('second-instance',showMain);
  app.on('before-quit',event => {
    if (quitting) return;
    event.preventDefault();quitting = true;
    if (reconnectTimer) clearTimeout(reconnectTimer);
    for (const timer of geometryTimers.values()) clearTimeout(timer);
    controller?.close();
    for (const window of [mainWindow,hud]) if (window && !window.isDestroyed()) requests.close(window.webContents.id);
    tray?.destroy();
    void core.stop().finally(() => app.quit());
  });
  void app.whenReady().then(start).catch(() => { process.stderr.write('Desktop startup failed\n'); app.quit(); });
}

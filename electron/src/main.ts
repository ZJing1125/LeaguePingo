import { app, BrowserWindow, ipcMain } from 'electron';
import path from 'node:path';
import { Sidecar } from './sidecar';

const core = new Sidecar();
let mainWindow: BrowserWindow | undefined;
let quitting = false;

if (!app.requestSingleInstanceLock()) app.quit();
else {
  app.on('second-instance', () => { mainWindow?.show(); mainWindow?.focus(); });
  app.on('before-quit', event => {
    if (quitting) return;
    event.preventDefault();
    quitting = true;
    void core.stop().finally(() => app.quit());
  });
  app.on('window-all-closed', () => app.quit());
  void app.whenReady().then(async () => {
    const binary = app.isPackaged ? path.join(process.resourcesPath, 'leaguepingo-core.exe') : process.env.LP_CORE_PATH;
    if (!binary || !path.isAbsolute(binary)) throw new Error('An absolute LP_CORE_PATH is required for development');
    await core.start(binary, [], path.join(app.getPath('userData'), 'core'));
    mainWindow = new BrowserWindow({
      width: 900, height: 640, show: false,
      webPreferences: { preload: path.join(__dirname, 'preload.js'), contextIsolation: true, nodeIntegration: false, sandbox: true },
    });
    const allowed = (event: Electron.IpcMainInvokeEvent) => {
      if (event.sender !== mainWindow?.webContents || event.senderFrame !== mainWindow.webContents.mainFrame) throw new Error('Forbidden caller');
    };
    ipcMain.handle('core:bootstrap', event => { allowed(event); return core.bootstrap(); });
    ipcMain.handle('core:call', (event, method: unknown, args: unknown) => {
      allowed(event);
      if (typeof method !== 'string' || !Array.isArray(args) || args.length > 8) throw new Error('Invalid operation');
      return core.call(method, args);
    });
    core.on('snapshot', event => mainWindow?.webContents.send('core:event', event));
    core.on('closed', () => { if (!quitting) app.quit(); });
    core.on('disconnected', () => mainWindow?.webContents.send('core:event', { topic: 'transport.disconnected' }));
    mainWindow.webContents.setWindowOpenHandler(() => ({ action: 'deny' }));
    mainWindow.webContents.on('will-navigate', event => event.preventDefault());
    await mainWindow.loadFile(path.join(__dirname, 'renderer', 'index.html'));
    mainWindow.show();
    core.connect();
  }).catch(() => { process.stderr.write('Desktop startup failed\n'); app.quit(); });
}

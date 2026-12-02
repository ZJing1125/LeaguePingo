import { contextBridge, ipcRenderer } from 'electron';

contextBridge.exposeInMainWorld('leaguepingo', {
  bootstrap: () => ipcRenderer.invoke('core:bootstrap'),
  call: (method: string, args: unknown[]) => ipcRenderer.invoke('core:call', method, args),
  subscribe: (listener: (event: unknown) => void) => {
    const receive = (_event: Electron.IpcRendererEvent, value: unknown) => listener(value);
    ipcRenderer.on('core:event', receive);
    return () => ipcRenderer.removeListener('core:event', receive);
  },
});

import { contextBridge, ipcRenderer } from 'electron';

contextBridge.exposeInMainWorld('leaguepingo', {
  bootstrap: () => ipcRenderer.invoke('core:bootstrap'),
  call: (method: string, args: unknown[], id: string) => ipcRenderer.invoke('core:call', method, args, id),
  cancel: (id: string) => ipcRenderer.send('core:cancel', id),
  control: (action: string) => ipcRenderer.invoke('window:control', action),
  subscribe: (listener: (event: unknown) => void) => {
    const receive = (_event: Electron.IpcRendererEvent, value: unknown) => listener(value);
    ipcRenderer.on('core:event', receive);
    return () => ipcRenderer.removeListener('core:event', receive);
  },
});

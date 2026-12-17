import { contextBridge, ipcRenderer } from 'electron';

contextBridge.exposeInMainWorld('leaguepingo', {
  call: (method: string, args: unknown[], id: string) => ipcRenderer.invoke('core:call', method, args, id),
  captionEmpty: (revision:number) => ipcRenderer.send('hud:caption-empty',revision),
  quickReady: (token:number) => ipcRenderer.send('hud:ready',token),
  cancel: (id: string) => ipcRenderer.send('core:cancel', id),
  control: (action: string) => ipcRenderer.invoke('window:control', action),
  subscribe: (listener: (event: unknown) => void) => {
    const receive = (_event: Electron.IpcRendererEvent, value: unknown) => listener(value);
    ipcRenderer.on('core:event', receive);
    return () => ipcRenderer.removeListener('core:event', receive);
  },
});

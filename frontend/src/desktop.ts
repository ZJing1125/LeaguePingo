import { hostBridge, type HostEvent } from './hostBridge';
import { codedError } from './errors';

const common = Object.fromEntries(['WindowMaximise','WindowUnMaximise','WindowRestore','WindowFocus','WindowLostFocus'].map(name => [name, `common:${name}`]));
export const Events = {
  Types: { Common: common },
  On(name: string, listener: (event: HostEvent) => void): () => void {
    const bridge = hostBridge();
    if (bridge) return bridge.subscribe(event => { if (event.name === name) listener(event); });
    let disposed = false;
    let unsubscribe: (() => void) | undefined;
    void import('./legacyDesktop').then(({ Events }) => {
      if (!disposed) unsubscribe = Events.On(name, listener);
    });
    return () => { disposed = true; unsubscribe?.(); };
  },
};

async function control(action: 'IsMaximised' | 'IsFocused' | 'Minimise' | 'ToggleMaximise' | 'Close') {
  const bridge = hostBridge();
  if (bridge) return bridge.control(action);
  const { Window } = await import('./legacyDesktop');
  return Window[action]();
}
export const Window = {
  IsMaximised: () => control('IsMaximised'),
  IsFocused: () => control('IsFocused'),
  Minimise: () => control('Minimise'),
  ToggleMaximise: () => control('ToggleMaximise'),
  Close: () => control('Close'),
  HostStatus: async () => {
    const bridge = hostBridge();
    if (!bridge) return null;
    try { return await bridge.control('HostStatus'); }
    catch { throw codedError('NetworkUnavailable'); }
  },
};

export function acknowledgeQuick(token:number) {
  hostBridge()?.quickReady?.(token);
}

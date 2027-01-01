import { RpcFailure } from './sidecar';

// Requests belong to a webContents instance, so one window cannot cancel another.
export class Requests {
  private pending = new Map<number, Map<string, AbortController>>();

  async run(owner: number, id: unknown, action: (signal: AbortSignal) => Promise<unknown>) {
    if (typeof id !== 'string' || !/^[\w-]{1,80}$/.test(id)) return { ok: false, error: { code: 'InvalidResponse' } };
    let requests = this.pending.get(owner);
    if (!requests) { requests = new Map(); this.pending.set(owner, requests); }
    if (requests.has(id) || requests.size >= 32) return { ok: false, error: { code: 'ServiceBusy' } };
    const controller = new AbortController();
    requests.set(id, controller);
    try {
      const value = await action(controller.signal);
      return controller.signal.aborted ? { ok:false,error:{code:'RequestCanceled'} } : { ok: true, value };
    }
    catch (error) {
      return { ok: false, error: { code: controller.signal.aborted ? 'RequestCanceled' : error instanceof RpcFailure ? error.code : 'Unexpected', retryAt: error instanceof RpcFailure ? error.retryAt : undefined } };
    } finally {
      requests.delete(id);
      if (!requests.size && this.pending.get(owner) === requests) this.pending.delete(owner);
    }
  }

  cancel(owner: number, id: unknown) {
    if (typeof id === 'string') this.pending.get(owner)?.get(id)?.abort();
  }

  close(owner: number) {
    for (const controller of this.pending.get(owner)?.values() ?? []) controller.abort();
    this.pending.delete(owner);
  }
}

// Only actions used by the auxiliary page, including opt-out controls.
const hudReads = new Set(['LiveSnapshot','RefreshCurrentRunes','Snapshot','OverlayStatus','GuideStatus','AutoAcceptStatus','PostGameStatus']);
const hudActions = new Set(['AuxiliaryReady','HideOverlay','MuteAnalysisBrief','CancelPostGame','SkipAutoAccept']);

export function allowedHUDCall(method: string, args: unknown[]): boolean {
  // Speech settings and audition are explicit main-window actions only.
  if (['ConfigureVoice','MuteVoice','PreviewVoice'].includes(method)) return false;
  if (hudReads.has(method) || hudActions.has(method)) return args.length === 0;
  const [first, second, third] = args;
  switch (method) {
    case 'SetSidebarCollapsed':
    case 'SetOverlayPinned':
      return args.length === 1 && typeof first === 'boolean';
    case 'SetScoutQueue':
      return args.length === 1 && Number.isSafeInteger(first);
    case 'ApplyGuideRunes':
      return args.length === 2 && Number.isSafeInteger(first) && Array.isArray(second) &&
        second.length === 9 && second.every(Number.isSafeInteger);
    case 'GuideCandidates':
      return args.length===3 && typeof first==='string' && Number.isSafeInteger(second) && Array.isArray(third) && third.length<=3 && third.every(Number.isSafeInteger);
    case 'GuidePickedAugments':
      return args.length===4 && typeof first==='string' && Number.isSafeInteger(second) && Number.isSafeInteger(third) && typeof args[3]==='boolean';
    case 'SelectGuide':
      return args.length === 3 && typeof first === 'string' && Number.isSafeInteger(second) && typeof third === 'boolean';
    case 'RecordUIResponse':
    case 'AcknowledgeResponse':
      return args.length === 2 && (method === 'RecordUIResponse' ? typeof first === 'string' : Number.isSafeInteger(first)) && Number.isFinite(second);
    default:
      return false;
  }
}

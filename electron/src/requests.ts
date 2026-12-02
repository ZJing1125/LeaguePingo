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

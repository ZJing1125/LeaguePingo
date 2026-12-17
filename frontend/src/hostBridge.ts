export interface HostEvent { name: string; data: unknown; sender?: string }
export type Reply = { ok: true; value?: unknown } | { ok: false; error: { code: string; retryAt?: string } };

export function validReply(input: unknown): input is Reply {
  if (!input || typeof input !== 'object' || !('ok' in input)) return false;
  if (input.ok === true) return !('error' in input);
  if (input.ok !== false || 'value' in input || !('error' in input)) return false;
  const error = input.error;
  return !!error && typeof error === 'object' && 'code' in error && typeof error.code === 'string'
    && (!('retryAt' in error) || error.retryAt === undefined || typeof error.retryAt === 'string');
}
export interface HostBridge {
  call(method: string, args: unknown[], id: string): Promise<Reply>;
  captionEmpty?(revision: number): void;
  quickReady?(token: number): void;
  cancel(id: string): void;
  control(action: string): Promise<unknown>;
  subscribe(listener: (event: HostEvent) => void): () => void;
}
declare global { interface Window { leaguepingo?: HostBridge } }

export function hostBridge(): HostBridge | undefined {
  return typeof window === 'undefined' ? undefined : window.leaguepingo;
}

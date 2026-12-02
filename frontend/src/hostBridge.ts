export interface HostEvent { name: string; data: unknown; sender?: string }
export interface Reply { ok: boolean; value?: unknown; error?: { code: string; retryAt?: string } }
export interface HostBridge {
  call(method: string, args: unknown[], id: string): Promise<Reply>;
  cancel(id: string): void;
  control(action: string): Promise<unknown>;
  subscribe(listener: (event: HostEvent) => void): () => void;
}
declare global { interface Window { leaguepingo?: HostBridge } }

export function hostBridge(): HostBridge | undefined {
  return typeof window === 'undefined' ? undefined : window.leaguepingo;
}

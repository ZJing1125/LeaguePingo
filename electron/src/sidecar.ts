import { spawn, ChildProcessWithoutNullStreams } from 'node:child_process';
import { randomBytes } from 'node:crypto';
import { EventEmitter } from 'node:events';
import { request as httpRequest } from 'node:http';
import { readEvent } from './contracts';
import { WebSocket } from 'ws';

export class RpcFailure extends Error {
  constructor(public code: string, public retryAt?: string) { super(code); }
}

export const methods = new Set([
  'Snapshot', 'RefreshReview', 'SetScoutQueue', 'CurrentPlayer', 'Lookup',
  'LookupPlayer', 'RefreshRoster', 'RefreshLookup', 'RefreshPlayer', 'RefreshHistory',
  'RetryHistory', 'RefreshData', 'PrioritizePlayer', 'HistoryPage', 'MatchDetail',
  'MatchTimeline', 'LoadProfile', 'EnsureProfile', 'LoadRanks', 'GuideStatus',
  'ConfigureVoice', 'MuteVoice', 'PreviewVoice','LiveSnapshot','RefreshCurrentRunes', 'GuideCandidates','GuidePickedAugments', 'SelectGuide', 'ApplyGuideRunes', 'WaitForQueryIdle', 'HistoryPageForQueue', 'VerifyHistoryQueue',
]);
const settingsMethods = new Set([
  'Info', 'ConfigureGuides', 'ConfigureAutoAccept', 'AutoAcceptStatus', 'SkipAutoAccept',
  'ConfigurePostGame', 'PostGameStatus', 'CancelPostGame', 'ConfigureAnalysisBrief',
  'PreviewAnalysisBrief', 'PreviewAnalysisBriefWithOptions', 'MuteAnalysisBrief',
  'ConfigureCompanion', 'ConfigureHold', 'ConfigureShortcut', 'SetOverlayPinned',
]);
const diagnosticsMethods = new Set(['RecordUIResponse', 'AcknowledgeResponse', 'ExportDiagnostics']);

export function rpcPath(method: string): string {
  if (methods.has(method)) return `/api/v1/rpc/business/${method}`;
  if (settingsMethods.has(method)) return `/api/v1/rpc/settings/${method}`;
  if (diagnosticsMethods.has(method)) return `/api/v1/rpc/diagnostics/${method}`;
  throw new RpcFailure('Unsupported');
}

export class Sidecar extends EventEmitter {
  private child?: ChildProcessWithoutNullStreams;
  private token = '';
  private port = 0;
  private socket?: WebSocket;
  private stopping = false;
  private stopped?: Promise<void>;

  async start(binary: string, args: string[] = [], dataDir?: string): Promise<void> {
    if (this.child) throw new Error('Sidecar already started');
    this.token = randomBytes(32).toString('hex');
    const env = { ...process.env, ...(dataDir ? { LP_DATA_DIR: dataDir } : {}), LP_AUTH_TOKEN: this.token, LP_PARENT_PID: String(process.pid) };
    const child = spawn(binary, args, { env, stdio: ['pipe', 'pipe', 'pipe'], windowsHide: true });
    this.child = child;
    // Never forward raw process logs into a renderer or persist credentials.
    child.stderr.resume();
    child.on('exit', () => { this.socket?.terminate(); this.emit('closed'); });
    await new Promise<void>((resolve, reject) => {
      let buffer = '';
      const timer = setTimeout(() => finish(new Error('Sidecar startup timed out')), 5000);
      const onError = () => finish(new Error('Sidecar failed to start'));
      const onExit = () => finish(new Error('Sidecar exited before ready'));
      const finish = (error?: Error) => {
        clearTimeout(timer);
        child.stdout.off('data', onData);
        child.off('error', onError);
        child.off('exit', onExit);
        if (error) { child.stdin.end(); child.kill(); reject(error); }
        else resolve();
      };
      const onData = (chunk: Buffer) => {
        buffer += chunk.toString('utf8');
        if (buffer.length > 4096) { finish(new Error('Invalid sidecar handshake')); return; }
        if (!buffer.includes('\n')) return;
        try {
          const ready = JSON.parse(buffer.split('\n')[0]);
          if (ready.type !== 'ready' || ready.protocol !== 1 || ready.pid !== child.pid ||
              !Number.isInteger(ready.port) || ready.port < 1 || ready.port > 65535) throw new Error();
          this.port = ready.port;
          finish();
        } catch { finish(new Error('Invalid sidecar handshake')); }
      };
      child.stdout.on('data', onData);
      child.once('error', onError);
      child.once('exit', onExit);
    });
    child.stdout.resume();
    await this.request('/api/v1/health');
  }

  async request(path: string, args?: unknown[], signal?: AbortSignal): Promise<unknown> {
    if (!this.port || this.stopping) throw new RpcFailure('NetworkUnavailable');
    // node:http does not consult proxy environment variables. The session
    // token must stay on loopback even when a desktop has a global proxy.
    return new Promise((resolve, reject) => {
      const timeout = AbortSignal.timeout(args ? 190000 : 5000);
      const combined = signal ? AbortSignal.any([signal, timeout]) : timeout;
      const request = httpRequest({
        hostname: '127.0.0.1', port: this.port, path,
        method: args ? 'POST' : 'GET', agent: false,
        headers: { Authorization: `Bearer ${this.token}`, 'Content-Type': 'application/json' },
        signal: combined,
      }, response => {
        const chunks: Buffer[] = [];
        let length = 0;
        response.on('data', chunk => {
          length += chunk.length;
          if (length > (8 << 20)) { request.destroy(new Error('Sidecar response too large')); return; }
          chunks.push(chunk);
        });
        response.on('error', () => reject(new RpcFailure(signal?.aborted ? 'RequestCanceled' : 'NetworkUnavailable')));
        response.on('end', () => {
          try {
            const value = JSON.parse(Buffer.concat(chunks).toString('utf8'));
            if (response.statusCode !== 200) {
              reject(new RpcFailure(typeof value.code === 'string' ? value.code : 'Unexpected', value.retryAt));
              return;
            }
            resolve(value);
          }
          catch { reject(new RpcFailure('InvalidResponse')); }
        });
      });
      request.on('error', () => reject(new RpcFailure(signal?.aborted ? 'RequestCanceled' : timeout.aborted ? 'RequestTimeout' : 'NetworkUnavailable')));
      request.end(args ? JSON.stringify(args) : undefined);
    });
  }

  call(method: string, args: unknown[], signal?: AbortSignal): Promise<unknown> { return this.request(rpcPath(method), args, signal); }
  bootstrap(): Promise<unknown> { return this.request('/api/v1/bootstrap'); }

  connect(): void {
    this.disconnect();
    const socket = new WebSocket(`ws://127.0.0.1:${this.port}/ws/events`, {
      headers: { Authorization: `Bearer ${this.token}` }, maxPayload: 4 << 20,
    });
    this.socket = socket;
    let sequence: number | undefined;
    socket.on('message', data => {
      if (socket !== this.socket || this.stopping) return;
      try {
        const event = readEvent(JSON.parse(data.toString()));
        if (sequence === undefined ? event.topic !== 'transport.ready' : event.seq !== sequence+1 || event.topic === 'transport.ready') throw new Error();
        sequence = event.seq;
        this.emit('snapshot', event);
      } catch { socket.terminate(); }
    });
    socket.on('error', () => { if (!this.stopping && socket === this.socket) this.emit('disconnected'); });
    socket.on('close', () => { if (!this.stopping && socket === this.socket) this.emit('disconnected'); });
  }

  disconnect(): void {
    const socket=this.socket;
    this.socket=undefined;
    socket?.terminate();
  }

  stop(): Promise<void> {
    this.stopped ??= this.stopProcess();
    return this.stopped;
  }

  private async stopProcess(): Promise<void> {
    if (this.stopping) return;
    this.socket?.terminate();
    const child = this.child;
    if (!child || child.exitCode !== null || child.signalCode !== null) return;
    const exited = new Promise<void>(resolve => child.once('exit', () => resolve()));
    const request = this.request('/api/v1/lifecycle/shutdown', []).catch(() => undefined);
    this.stopping = true;
    child.stdin.end();
    let timer: NodeJS.Timeout | undefined;
    await Promise.race([exited, new Promise<void>(resolve => { timer = setTimeout(resolve, 1500); })]);
    if (timer) clearTimeout(timer);
    if (child.exitCode === null && child.signalCode === null) {
      child.kill();
      await Promise.race([exited, new Promise<void>(resolve => {
        const deadline = setTimeout(resolve, 1500);
        exited.then(() => clearTimeout(deadline));
      })]);
    }
    // request owns a timeout, but should not hold shutdown open after EOF.
    void request;
  }
}

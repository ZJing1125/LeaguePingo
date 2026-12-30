import { QuickGate, type QuickPacket } from './quickGate';
import type { BrowserWindow, Rectangle } from 'electron';
import { fields, preferences, type Initial } from './contracts';
import { RpcFailure } from './sidecar';

export interface OverlayState {
  revision: number; visible: boolean; pinned: boolean; mode: string;
  shortcutAvailable: boolean; shortcut: string; warning: string;
  holdEnabled: boolean; holdKey: string; holdAvailable: boolean; holdWarning: string;
  sidebarEnabled: boolean; previewEnabled: boolean; sidebarWidth: number;
  sidebarSide: string; collapsed: boolean;
}
export interface Snapshot { connected: boolean; phase: string; region: string; gameId: number; connectionId?: number; generation?: number; updatedAt?: string; participants?: unknown[] | null }
type Elevation = 'unknown' | 'standard' | 'elevated';
export interface HostAccess { self: Elevation; client: Elevation; game: Elevation; elevationMismatch: boolean }
export interface Frame { supported: boolean; clientActive: boolean; gameActive: boolean; gameId?: number; gameAvailable?: boolean; gameRevision?: number; client: Rectangle; gameClient?: Rectangle; connectionId?: number; access?: HostAccess }
export interface Ports {
  main: BrowserWindow; hud: BrowserWindow;
  call(method: string, args: unknown[], signal?: AbortSignal): Promise<unknown>;
  register(key: string, callback: () => void): boolean;
  unregister(key: string): void;
  emit(name: string, data: unknown): void;
  place(client: Rectangle, width: number, collapsed: boolean): { bounds: Rectangle; side: string; collapsed: boolean };
  focusGame(own: string, connection: number, game: number, revision: number, signal?: AbortSignal): Promise<unknown>;
  authorizeGame(own: string, connection: number, game: number, revision: number, signal?: AbortSignal): Promise<unknown>;
  prepareHUD(): void;
  quick(value:{anchored?:boolean;token:number;frame:QuickPacket}|null):void;
  panel(): Rectangle;
  gameHUD?(physical: Rectangle, mode: 'hold' | 'caption'): Rectangle | undefined;
  captionPreview?: boolean;
  residentCaption?: boolean;
  canKeepMain?(physical: Rectangle): boolean;
  fit?(bounds: Rectangle, main: boolean): Rectangle;
}

const pregame = new Set(['Lobby','Matchmaking','ReadyCheck','ChampSelect']);
const inGame = new Set(['GameStart','InProgress']);

export class DesktopController {
  readonly state: OverlayState = { revision: 0, visible: false, pinned: true, mode: 'hidden', shortcutAvailable: false, shortcut: 'Ctrl+Shift+P', warning: '', holdEnabled: true, holdKey: 'Backquote', holdAvailable: false, holdWarning: '', sidebarEnabled: true, previewEnabled: true, sidebarWidth: 320, sidebarSide: '', collapsed: false };
  private snapshot: Snapshot = { connected: false, phase: '', region: '', gameId: 0 };
  private frame?: Frame;
  private registered = '';
  private previewTimer?: ReturnType<typeof setTimeout>;
  private gameEntered = 0;
  private entrySuppressed = false;
  private previewed = new Set<string>();
  private ready = false;
  private disposed = false;
  private focusRevision = 0;
  private keepSecondary = false;
  private retained: 'none' | 'pending' | 'shown' = 'none';

  setKeepSecondary(enabled: boolean) {
    this.keepSecondary = enabled;
    if (!enabled) this.endRetention();
  }

  private endRetention() {
    const wasShown = this.retained === 'shown';
    this.retained = 'none';
    if (wasShown) this.ports.main.hide();
  }

  recheckMain(fromFrame = false) {
    if (this.retained === 'none' || (!fromFrame && this.retained === 'pending')) return;
    const frame = this.frame;
    const verified = frame?.supported && frame.gameAvailable && frame.gameClient &&
      frame.connectionId === this.snapshot.connectionId && frame.gameId === this.snapshot.gameId &&
      !!frame.gameId && !!frame.gameRevision;
    if (!verified || !frame?.gameClient) {
      if (this.retained === 'shown') this.endRetention();
      return;
    }
    if (!this.ports.canKeepMain?.(frame.gameClient)) {
      this.endRetention();
      return;
    }
    if (this.retained === 'pending') {
      this.retained = 'shown';
      this.ports.main.showInactive();
    }
  }

  releaseMain() {
    this.retained = 'none';
  }
  private focusAbort?: AbortController;
  private lane: Promise<unknown> = Promise.resolve();
  private userCollapsed = false;
  private transportPaused = false;
  private held = false;
  private lastToggleAt = 0;

  private quick: QuickGate;
  constructor(private ports: Ports) {
    this.quick = new QuickGate(value=>ports.quick(value && ports.gameHUD ? {...value, anchored:true} : value),()=>{
      if (this.state.mode==='hold') this.hide(false);
    });
  }

  quickReady(token:number) {
    if (this.held && this.holdTargetReady() && this.quick.ready(token)) this.show('hold');
  }

  captionEmpty(revision:number) {
    if (this.state.mode === 'caption' && revision === this.state.revision) this.hide(false);
  }

  trimQuick(press:number,keys:string[]) { this.quick.trim(press,keys); }

  initialise(data: Initial) {
    const cfg = data.settings;
    this.applyConfig(cfg);
    this.state.pinned = cfg.pinned;
    if (cfg.main && this.ports.fit) this.ports.main.setBounds(this.ports.fit(cfg.main,true));
    this.state.holdAvailable = data.host?.holdAvailable === true;
    this.state.holdWarning = data.host?.holdWarning ?? '';
    this.state.shortcutAvailable = this.ports.register(cfg.shortcut, () => { this.triggerToggle(); });
    if (this.state.shortcutAvailable) this.registered = cfg.shortcut;
    else this.state.warning = '快捷键不可用';
    this.observe(data.snapshot);
    if (data.host?.frame) this.frameChanged(data.host.frame);
    // Bootstrap describes a level, never a new key-down edge.
    this.held = data.host?.holdVisible === true;
  }

  triggerToggle() {
    const now = Date.now();
    if (now - this.lastToggleAt < 250) return;
    this.lastToggleAt = now;
    void this.call('ToggleOverlay', []).catch(() => {});
  }

  getStatus() { return { ...this.state }; }

  suspend() {
    this.endRetention();
    this.transportPaused = true;
    // Retain revision floors but never reuse foreground authority across a gap.
    if (this.frame) this.frame = {...this.frame, gameActive:false, gameAvailable:false, clientActive:false};
    this.hide(false);
  }
  resume() {
    this.transportPaused = false;
    this.reconcile();
  }

  refreshDisplays() {
    if (this.disposed) return;
    this.endRetention();
    if (this.quick.active || this.state.mode === 'caption' || this.state.mode === 'preview' && this.ports.captionPreview) this.hide(false);
    if (this.ports.fit) {
      this.ports.main.setBounds(this.ports.fit(this.ports.main.getBounds(),true));
      if (this.state.visible && !['sidebar','rail'].includes(this.state.mode)) this.ports.hud.setBounds(this.ports.fit(this.ports.hud.getBounds(),false));
    }
    if (this.state.visible) this.ports.hud.setAlwaysOnTop(this.state.pinned || ['hold','preview','caption'].includes(this.state.mode),'screen-saver');
    this.reconcile();
  }

  observe(snapshot: Snapshot) {
    if ((snapshot.generation ?? 0) < (this.snapshot.generation ?? 0) ||
        snapshot.generation === this.snapshot.generation && Date.parse(snapshot.updatedAt ?? '') < Date.parse(this.snapshot.updatedAt ?? '')) return;
    const wasInGame = inGame.has(this.snapshot.phase);
    const previousGame = this.snapshot.gameId;
    const previousPhase = this.snapshot.phase;
    if (this.snapshot.connectionId !== snapshot.connectionId || this.snapshot.gameId !== snapshot.gameId) { this.hide(false); }
    this.snapshot = snapshot;
    const currentGame = snapshot.connected && inGame.has(snapshot.phase);
    if (!snapshot.connected || !currentGame && snapshot.phase !== 'Reconnect') {
      this.gameEntered = 0;this.entrySuppressed = false;
    } else {
      if (!this.gameEntered) this.gameEntered = Date.now();
      if (snapshot.phase === 'Reconnect') this.entrySuppressed = true;
      if (currentGame && previousGame > 0 && snapshot.gameId > 0 && previousGame !== snapshot.gameId && (inGame.has(previousPhase) || previousPhase === 'Reconnect')) {
        this.gameEntered = Date.now();this.entrySuppressed = false;
      }
    }
    if (!currentGame || previousGame !== snapshot.gameId || this.frame?.connectionId !== snapshot.connectionId) {
      this.retained = 'none';
    }
    if (currentGame && (!wasInGame || previousGame && previousGame !== snapshot.gameId)) {
      const main = this.ports.main;
      this.retained = this.keepSecondary && !this.transportPaused && main.isVisible() && !main.isMinimized()
        ? 'pending' : 'none';
      this.ports.emit('leaguepingo:sleep', true);
      this.ports.main.hide();
      this.hide(false);
    }
    if (!currentGame && wasInGame) this.hide(false);
    if (!snapshot.connected) this.hide(false);
    this.reconcile();
  }

  frameChanged(frame: Frame) {
    if (frame.connectionId === undefined && (this.snapshot.connectionId !== undefined || this.frame?.connectionId !== undefined)) return;
    if (frame.connectionId !== undefined && this.frame?.connectionId !== undefined && frame.connectionId < this.frame.connectionId) return;
    if (frame.gameRevision !== undefined && this.frame?.gameRevision !== undefined && frame.gameRevision < this.frame.gameRevision) return;
    const changed = this.frame?.gameRevision !== frame.gameRevision;
    const prev = this.frame?.gameClient, next = frame.gameClient;
    const moved = prev?.x !== next?.x || prev?.y !== next?.y ||
      prev?.width !== next?.width || prev?.height !== next?.height;
    this.frame = frame;
    this.recheckMain(true);
    if ((moved || changed) && (this.quick.active || this.state.mode === 'caption' || this.state.mode === 'preview' && this.ports.captionPreview)) {
      this.hide(false);
      return;
    }
    if (this.quick.active && !this.holdTargetReady()) {
      this.hide(false);
      return;
    }
    if (this.snapshot.connectionId !== frame.connectionId) {
      if (['sidebar','rail','preview','caption'].includes(this.state.mode)) this.hide(false);
      return;
    }
    if (inGame.has(this.snapshot.phase) && (!frame.gameAvailable || frame.gameId !== this.snapshot.gameId || changed && this.state.mode === 'persistent')) this.hide(false);
    if (inGame.has(this.snapshot.phase) && !frame.gameActive && !this.ports.hud.isFocused()) this.hide(false);
    this.reconcile();
  }

  observeLive(live:Record<string,unknown>) {
    const focus=live.focus;
    const generation=focus && typeof focus==='object' && 'generation' in focus ? focus.generation : undefined;
    const held=this.quick.active;
    this.quick.observeLive(live.seq,generation);
    if(held && !this.quick.active) this.hide(false);
  }

  private holdTargetReady() {
    const frame = this.frame;
    return this.ready && !this.disposed && !this.transportPaused && this.state.holdEnabled &&
      this.state.holdAvailable && this.snapshot.connected && inGame.has(this.snapshot.phase) &&
      this.snapshot.gameId > 0 && frame?.gameAvailable && frame.gameActive &&
      frame.connectionId === this.snapshot.connectionId && frame.gameId === this.snapshot.gameId;
  }

  holdChanged(value: { quick?:QuickPacket; visible: boolean; available: boolean; warning?: string; connectionId?: number; gameId?: number; gameRevision?: number }) {
    if (value.connectionId !== this.snapshot.connectionId || value.gameId !== this.snapshot.gameId || value.gameRevision === undefined || this.frame?.gameRevision !== undefined && value.gameRevision < this.frame.gameRevision) return;
    const pressed = value.visible && !this.held;
    this.held = value.visible;
    this.state.holdAvailable = value.available;
    this.state.holdWarning = value.warning ?? '';
    const allowed = value.visible && this.holdTargetReady() && value.gameRevision === this.frame?.gameRevision;
    if (pressed && allowed && this.state.mode !== 'persistent') {
      this.consumePreview();
      if (this.state.visible) this.hide(false);
      if (!value.quick || this.ports.hud.isDestroyed()) return;
      // The last native size may still be the collapsed client rail.
      // Lay out the hidden renderer at its final size before requesting ACK.
      const bounds = this.gameBounds('hold');
      if (!bounds) return;
      this.ports.hud.setBounds(bounds);
      this.quick.start(value.quick);
    } else if (!allowed && this.quick.active) {
      // Only a real release of an acknowledged quick frame can open the
      // read-only caption. Never surprise a player after a failed press.
      const resume = this.ports.residentCaption && !value.visible && this.state.mode === 'hold'
        && value.gameRevision === this.frame?.gameRevision && this.holdTargetReady();
      const bounds = resume && this.gameBounds('caption');
      if (bounds) this.show('caption', bounds);
      else this.hide(false);
    }
    else this.publish();
  }

  private gameBounds(mode: 'hold' | 'caption') {
    if (!this.ports.gameHUD) return this.ports.panel();
    const rect = this.frame?.gameClient;
    return rect && this.ports.gameHUD(rect, mode);
  }

  private reconcile() {
    if (this.disposed || this.transportPaused || !this.ready) return;
    const currentFrame = this.frame?.connectionId === this.snapshot.connectionId;
    if (currentFrame && this.snapshot.connected && pregame.has(this.snapshot.phase) && this.state.sidebarEnabled && this.frame?.clientActive) {
      const placement = this.ports.place(this.frame.client, this.state.sidebarWidth, this.userCollapsed);
      const oldMode = this.state.mode;
      const changed = this.state.collapsed !== placement.collapsed || this.state.sidebarSide !== placement.side;
      this.state.collapsed = placement.collapsed;
      this.state.sidebarSide = placement.side;
      if (JSON.stringify(this.ports.hud.getBounds()) !== JSON.stringify(placement.bounds)) this.ports.hud.setBounds(placement.bounds);
      this.show(placement.collapsed ? 'rail' : 'sidebar');
      if (changed && oldMode === this.state.mode) this.publish();
    } else if (['sidebar','rail'].includes(this.state.mode) && !this.ports.hud.isFocused()) this.hide(false);
    const key = `${this.snapshot.region}:${this.snapshot.gameId}`;
    if (!this.ports.residentCaption && !this.quick.active && currentFrame && this.snapshot.connected && inGame.has(this.snapshot.phase) && this.snapshot.gameId > 0 && this.frame?.gameId === this.snapshot.gameId && this.frame.gameAvailable === true && this.frame.gameActive && this.state.previewEnabled && !this.entrySuppressed && !this.previewed.has(key) && Date.now() >= this.gameEntered && Date.now()-this.gameEntered <= 45000 && this.snapshot.participants?.length && this.state.mode === 'hidden') {
      const bounds = this.ports.captionPreview ? this.gameBounds('caption') : this.ports.panel();
      if (!bounds) return;
      this.consumePreview(); this.show('preview', bounds);
      this.previewTimer = setTimeout(() => { if (this.state.mode === 'preview') this.hide(false); }, 6000);
    }
  }

  private show(mode: string, bounds?: Rectangle) {
    if (mode!=='hold') this.quick.clear();
    this.focusAbort?.abort(); this.focusAbort = undefined;
    if (this.disposed || this.transportPaused || this.ports.hud.isDestroyed()) return;
    if (this.state.mode === mode && this.state.visible) return;
    this.focusRevision++;
    const readonly = ['hold','preview','caption'].includes(mode);
    this.state.mode = mode; this.state.visible = true;
    const hud = this.ports.hud;
    if (!['sidebar','rail','hold'].includes(mode)) hud.setBounds(bounds ?? this.ports.panel());
    hud.setAlwaysOnTop(this.state.pinned || readonly, 'screen-saver');
    hud.setIgnoreMouseEvents(readonly);
    // A visible hold already rejects focus. Resetting it during the handoff
    // can deactivate the foreground owner on Windows.
    if (mode !== 'caption') hud.setFocusable(!readonly);
    // Queue the latest mode, cached data and wake signal before the native
    // show. IPC dispatch alone does not guarantee a Chromium paint.
    this.publish();
    this.ports.prepareHUD();
    // A resident caption inherits the already visible read-only hold window.
    if (mode !== 'caption') hud.showInactive();
    if (mode === 'persistent') hud.focus();
  }

  private hide(restore: boolean) {
    this.quick.clear();
    this.focusAbort?.abort(); this.focusAbort = undefined;
    const focusRevision = ++this.focusRevision;
    if (this.previewTimer) clearTimeout(this.previewTimer);
    this.previewTimer = undefined;
    const hud = this.ports.hud;
    const ownedFocus = !hud.isDestroyed() && hud.isFocused();
    this.state.visible = false; this.state.mode = 'hidden';
    if (!hud.isDestroyed()) {
      hud.setIgnoreMouseEvents(true);
      // On Windows even a redundant setFocusable(false) deactivates a
      // visible widget. A read-only HUD is already non-activating.
      if (hud.isFocusable()) hud.setFocusable(false);
      // Request focus only while the game or our window is still foreground.
      if (restore && ownedFocus && inGame.has(this.snapshot.phase)) {
        const handle = hud.getNativeWindowHandle();
        const own = handle.length >= 8 ? handle.readBigUInt64LE().toString() : String(handle.readUInt32LE());
        this.focusAbort = new AbortController();
        void this.ports.focusGame(own, this.snapshot.connectionId ?? 0, this.snapshot.gameId, this.frame?.gameRevision ?? 0, this.focusAbort.signal).catch(() => {}).finally(() => { if (focusRevision === this.focusRevision && !hud.isDestroyed()) hud.hide(); });
      } else hud.hide();
    }
    this.publish();
  }

  private async openGame(signal?: AbortSignal): Promise<boolean> {
    const frame = this.frame;
    const snapshot = this.snapshot;
    if (!frame?.gameAvailable || frame.connectionId !== snapshot.connectionId || frame.gameId !== snapshot.gameId || frame.gameRevision === undefined) return false;
    const revision = ++this.focusRevision;
    const window = this.ports.hud.isFocused() ? this.ports.hud : this.ports.main;
    const handle = window.getNativeWindowHandle();
    const own = handle.length >= 8 ? handle.readBigUInt64LE().toString() : String(handle.readUInt32LE());
    const allowed = await this.ports.authorizeGame(own, snapshot.connectionId ?? 0, snapshot.gameId, frame.gameRevision, signal);
    if (allowed !== true || signal?.aborted || this.disposed || this.transportPaused || revision !== this.focusRevision || this.snapshot.connectionId !== snapshot.connectionId || this.snapshot.gameId !== snapshot.gameId) return false;
    if (!this.frame?.gameAvailable || this.frame.connectionId !== frame.connectionId || this.frame.gameId !== frame.gameId || this.frame.gameRevision !== frame.gameRevision) return false;
    this.show('persistent');
    return this.state.visible;
  }

  private consumePreview() {
    if (this.previewTimer) clearTimeout(this.previewTimer);
    this.previewTimer = undefined;
    if (this.gameEntered) this.entrySuppressed = true;
    if (this.gameEntered && this.snapshot.gameId > 0) this.previewed.add(`${this.snapshot.region}:${this.snapshot.gameId}`);
    if (this.previewed.size > 64) this.previewed.delete(this.previewed.values().next().value!);
  }

  private publish() { this.state.revision++; this.ports.emit('leaguepingo:overlay', this.getStatus()); }

  private applyConfig(info: unknown) {
    if (!preferences(info)) throw new RpcFailure('InvalidResponse');
    const revokeHold = this.quick.active && (!info.holdEnabled || info.holdKey !== this.state.holdKey);
    this.state.shortcut = info.shortcut;
    this.state.holdEnabled = info.holdEnabled;
    this.state.holdKey = info.holdKey;
    this.state.sidebarEnabled = info.sidebarEnabled;
    this.state.previewEnabled = info.previewEnabled;
    this.state.sidebarWidth = info.sidebarWidth;
    if (revokeHold || this.state.mode === 'caption' && !info.holdEnabled) this.hide(false);
  }

  call(name: string, args: unknown[], signal?: AbortSignal): Promise<unknown> {
    if (this.disposed || signal?.aborted) return Promise.reject(new RpcFailure('RequestCanceled'));
    if (this.transportPaused && ['ToggleOverlay','SetSidebarCollapsed'].includes(name)) return Promise.reject(new RpcFailure('NetworkUnavailable'));
    if (name.startsWith('Configure') || name === 'SetOverlayPinned') {
      const action = () => this.configure(name, args, signal);
      this.lane = this.lane.then(action, action);
      return this.lane;
    }
    switch (name) {
      case 'OverlayStatus': return Promise.resolve(this.getStatus());
      case 'AuxiliaryReady': this.ready = true; this.reconcile(); return Promise.resolve();
      case 'HideOverlay': this.consumePreview(); this.userCollapsed = pregame.has(this.snapshot.phase); this.hide(true); this.reconcile(); return Promise.resolve(this.getStatus());
      case 'SetSidebarCollapsed':
        if (typeof args[0] !== 'boolean') return Promise.reject(new RpcFailure('InvalidResponse'));
        this.userCollapsed = args[0]; this.reconcile(); return Promise.resolve(this.getStatus());
      case 'ToggleOverlay':
        this.consumePreview();
        if (['sidebar','rail'].includes(this.state.mode)) { this.userCollapsed = !this.userCollapsed; this.reconcile(); }
        else if (this.state.mode === 'caption') {
          this.hide(false);
          return this.openGame(signal);
        }
        else if (this.state.visible) this.hide(true);
        else if (inGame.has(this.snapshot.phase)) return this.openGame(signal);
        else this.show('persistent');
        return Promise.resolve(this.state.visible);
      case 'UpdateStatus': case 'CheckForUpdates': case 'CancelUpdate': return this.ports.call('Info', [], signal).then(info => {
        if (!fields(info) || typeof info.version !== 'string' || typeof info.commit !== 'string') throw new RpcFailure('InvalidResponse');
        return {status:'unavailable',currentVersion:info.version,currentCommit:info.commit};
      });
      case 'InstallUpdate': return Promise.reject(new RpcFailure('Unsupported'));
      default: return this.ports.call(name, args, signal);
    }
  }

  private async configure(name: string, args: unknown[], signal?: AbortSignal): Promise<unknown> {
    if (this.disposed || signal?.aborted) throw new RpcFailure('RequestCanceled');
    if (name === 'ConfigureShortcut') {
      const raw = args[0];
      if (typeof raw !== 'string' || !/^CTRL\+SHIFT\+[A-Z]$/.test(raw.trim().toUpperCase())) throw new RpcFailure('InvalidShortcut');
      const key = 'Ctrl+Shift+'+raw.trim().slice(-1).toUpperCase();
      const old = this.registered;
      if (key !== old && !this.ports.register(key, () => { this.triggerToggle(); })) throw new RpcFailure('ShortcutUnavailable');
      try {
        // Once dispatched, a settings mutation completes as a transaction even
        // if its UI requester leaves. Cancel only while it is still queued.
        const info = await this.ports.call(name, [key]);
        if (!preferences(info) || info.shortcut !== key) throw new RpcFailure('InvalidResponse');
        if (old && old !== key) this.ports.unregister(old);
        this.registered = key; this.state.shortcutAvailable = true; this.state.warning = ''; this.applyConfig(info); this.publish();
        return info;
      } catch (error) { if (key !== old) this.ports.unregister(key); throw error; }
    }
    const value = await this.ports.call(name, args);
    if (name === 'SetOverlayPinned') { this.state.pinned = value === true; this.ports.hud.setAlwaysOnTop(this.state.pinned || ['hold','preview','caption'].includes(this.state.mode),'screen-saver');this.publish();return this.getStatus(); }
    if (['ConfigureCompanion','ConfigureHold'].includes(name)) { this.applyConfig(value); this.publish(); this.reconcile(); }
    return value;
  }

  close() {
    this.disposed = true;
    this.quick.clear();
    if (this.previewTimer) clearTimeout(this.previewTimer);
    if (this.registered) this.ports.unregister(this.registered);
  }
}

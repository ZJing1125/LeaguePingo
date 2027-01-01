import type * as Generated from '../bindings/leaguepingo/appservice';
import { hostBridge, validReply } from './hostBridge';
import { cancellable, type Request } from './apiRequest';
import { codedError } from './errors';
import messages from '../../internal/apperrors/messages.json';
type Client = { [K in keyof typeof Generated]: (...args: Parameters<typeof Generated[K]>) => Request<Awaited<ReturnType<typeof Generated[K]>>> };
let legacyService: typeof Generated | undefined;

function invoke<T>(name: keyof typeof Generated, args: unknown[]): Request<T> {
  let cancelled = false;
  let settled = false;
  let legacy: { cancel: () => Promise<void> } | undefined;
  let rejectCall: (error: unknown) => void = () => {};
  const bridge = hostBridge();
  const id = bridge ? crypto.randomUUID() : '';
  const promise = new Promise<T>((resolve, reject) => {
    rejectCall = reject;
    const run = async () => {
      if (bridge) {
        const reply = await bridge.call(name, args, id);
        if (cancelled) return;
        if (!validReply(reply)) throw codedError('InvalidResponse');
        if (!reply.ok) {
          const candidate = reply.error?.code;
          const code = candidate && Object.hasOwn(messages, candidate) ? candidate as keyof typeof messages : 'Unexpected';
          const error = codedError(code);
          if (reply.error?.retryAt) (error.cause as Record<string, unknown>).retryAt = reply.error.retryAt;
          throw error;
        }
        return reply.value as T;
      }
      const service = legacyService ??= (await import('./legacyDesktop')).Service;
      if (cancelled) return;
      const call = (service[name] as unknown as (...values: unknown[]) => Request<T>)(...args);
      legacy = call;
      return await call;
    };
    void run().then(value => { settled = true; if (!cancelled) resolve(value as T); }, error => { settled = true; if (!cancelled) reject(error); });
  });
  return cancellable(promise, async () => {
    if (settled || cancelled) return;
    cancelled = true;
    rejectCall(codedError('RequestCanceled'));
    if (bridge) bridge.cancel(id);
    else await legacy?.cancel();
  });
}

const names = ["ConfigureVoice","MuteVoice","PreviewVoice","LiveSnapshot","RefreshCurrentRunes","AcknowledgeResponse","ApplyGuideRunes","AutoAcceptStatus","AuxiliaryReady","CancelPostGame","CancelUpdate","CheckForUpdates","ConfigureAnalysisBrief","ConfigureAutoAccept","ConfigureCompanion","ConfigureGuides","ConfigureHold","ConfigurePostGame","ConfigureShortcut","CurrentPlayer","EnsureProfile","ExportDiagnostics","GuidePickedAugments","GuideCandidates","GuideStatus","HideOverlay","HistoryPage","HistoryPageForQueue","Info","InstallUpdate","LoadProfile","LoadRanks","Lookup","LookupPlayer","MatchDetail","MatchTimeline","MuteAnalysisBrief","OverlayStatus","PostGameStatus","PreviewAnalysisBrief","PreviewAnalysisBriefWithOptions","PrioritizePlayer","RecordUIResponse","RefreshData","RefreshHistory","RefreshLookup","RefreshPlayer","RefreshReview","RefreshRoster","RetryHistory","SelectGuide","SetOverlayPinned","SetScoutQueue","SetSidebarCollapsed","SkipAutoAccept","Snapshot","ToggleOverlay","UpdateStatus","VerifyHistoryQueue","WaitForQueryIdle"] as const;
const client = Object.fromEntries(names.map(name => [name, (...args: unknown[]) => invoke(name, args)])) as Client;
export const { ConfigureVoice, MuteVoice, PreviewVoice, LiveSnapshot, RefreshCurrentRunes, AcknowledgeResponse, ApplyGuideRunes, AutoAcceptStatus, AuxiliaryReady, CancelPostGame, CancelUpdate, CheckForUpdates, ConfigureAnalysisBrief, ConfigureAutoAccept, ConfigureCompanion, ConfigureGuides, ConfigureHold, ConfigurePostGame, ConfigureShortcut, CurrentPlayer, EnsureProfile, ExportDiagnostics, GuidePickedAugments, GuideCandidates, GuideStatus, HideOverlay, HistoryPage, HistoryPageForQueue, Info, InstallUpdate, LoadProfile, LoadRanks, Lookup, LookupPlayer, MatchDetail, MatchTimeline, MuteAnalysisBrief, OverlayStatus, PostGameStatus, PreviewAnalysisBrief, PreviewAnalysisBriefWithOptions, PrioritizePlayer, RecordUIResponse, RefreshData, RefreshHistory, RefreshLookup, RefreshPlayer, RefreshReview, RefreshRoster, RetryHistory, SelectGuide, SetOverlayPinned, SetScoutQueue, SetSidebarCollapsed, SkipAutoAccept, Snapshot, ToggleOverlay, UpdateStatus, VerifyHistoryQueue, WaitForQueryIdle } = client;

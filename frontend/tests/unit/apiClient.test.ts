import { afterEach, expect, it, vi } from 'vitest';
import * as Client from '../../src/apiClient';
import { cancellable } from '../../src/apiRequest';
import { codedError, errorMessage, retryTime } from '../../src/errors';
import type { HostBridge, HostEvent, Reply } from '../../src/hostBridge';

const legacy=vi.hoisted(()=>({Snapshot:vi.fn()}));
vi.mock('../../src/legacyDesktop',()=>({Service:legacy}));
afterEach(()=>{vi.unstubAllGlobals();vi.clearAllMocks();});
function bridge(call:HostBridge['call']) {
  const host={call:vi.fn(call),cancel:vi.fn(),control:vi.fn(),subscribe:vi.fn<HostBridge['subscribe']>(()=>()=>{})};
  vi.stubGlobal('window',{leaguepingo:host});return host;
}

it('all 57 API names use the same typed bridge without loading Wails',async()=>{
  const host=bridge(async()=>({ok:true,value:{connected:false}}));
  expect(Object.keys(Client)).toHaveLength(57);
  expect(await Client.Snapshot()).toEqual({connected:false});
  expect(host.call).toHaveBeenCalledWith('Snapshot',[],expect.any(String));
  const runes=[8229,8226,8210,8237,8444,8451,5008,5008,5001];
  await Client.MuteVoice(true);
  expect(host.call).toHaveBeenCalledWith("MuteVoice",[true],expect.any(String));
  await Client.PreviewVoice();
  expect(host.call).toHaveBeenCalledWith("PreviewVoice",[],expect.any(String));
  await Client.ApplyGuideRunes(99,runes);
  expect(host.call).toHaveBeenCalledWith('ApplyGuideRunes',[99,runes],expect.any(String));
  expect(legacy.Snapshot).not.toHaveBeenCalled();
});

it('preserves closed error codes and retry hints without exposing arbitrary errors',async()=>{
  const retryAt='2026-12-03T00:00:00Z';
  const host=bridge(async()=>({ok:false,error:{code:'RateLimited',retryAt}}));
  const error=await Client.Snapshot().catch(value=>value);
  expect(errorMessage(error)).toBe(codedError('RateLimited').message);expect(retryTime(error)).toBe(Date.parse(retryAt));
  host.call.mockResolvedValueOnce({ok:false,error:{code:'private token text'}});
  expect(errorMessage(await Client.Snapshot().catch(value=>value))).toBe(codedError('Unexpected').message);
});

it('cancels the original request through then/catch/finally and rejects late results',async()=>{
  let finish!:(reply:Reply)=>void;
  const host=bridge(()=>new Promise(resolve=>{finish=resolve;}));
  const final=vi.fn();
  const request=Client.Snapshot().then(value=>value).catch(error=>{throw error;}).finally(final);
  const result=request.catch(error=>error);
  await request.cancel();await request.cancel();finish({ok:true,value:{connected:true}});
  const error=await result;
  expect(error.cause.code).toBe('RequestCanceled');expect(host.cancel).toHaveBeenCalledOnce();expect(final).toHaveBeenCalledOnce();
});

it('legacy fallback forwards cancellation, including before the module resolves',async()=>{
  vi.stubGlobal('window',{});
  const early=Client.Snapshot();const rejection=early.catch(error=>error);
  await early.cancel();expect((await rejection).cause.code).toBe('RequestCanceled');expect(legacy.Snapshot).not.toHaveBeenCalled();
  let finish!:(value:unknown)=>void;
  const cancel=vi.fn().mockResolvedValue(undefined);
  legacy.Snapshot.mockReturnValue(cancellable(new Promise(resolve=>{finish=resolve;}),cancel));
  const request=Client.Snapshot();const result=request.catch(error=>error);
  await vi.waitFor(()=>expect(legacy.Snapshot).toHaveBeenCalledOnce());
  await request.cancel();finish({connected:true});expect((await result).cause.code).toBe('RequestCanceled');expect(cancel).toHaveBeenCalledOnce();
});

it('finally preserves fulfillment and rejection semantics',async()=>{
  const cancel=vi.fn().mockResolvedValue(undefined);
  expect(await cancellable(Promise.resolve(3),cancel).finally(()=>{})).toBe(3);
  await expect(cancellable(Promise.resolve(3),cancel).finally(()=>{throw new Error('final');})).rejects.toThrow('final');
  await expect(cancellable(Promise.reject(new Error('original')),cancel).finally(()=>{})).rejects.toThrow('original');
});

it('desktop adapter filters subscriptions and forwards native window controls',async()=>{
  let listener!:(event:HostEvent)=>void;
  const unsubscribe=vi.fn();
  const host=bridge(async()=>({ok:true}));
  host.subscribe.mockImplementation(fn=>{listener=fn;return unsubscribe;});
  const {Events,Window}=await import('../../src/desktop');
  const receive=vi.fn(),stop=Events.On('leaguepingo:snapshot',receive);
  listener({name:'unrelated',data:0});listener({name:'leaguepingo:snapshot',data:1});
  expect(receive).toHaveBeenCalledOnce();stop();expect(unsubscribe).toHaveBeenCalledOnce();
  await Window.ToggleMaximise();expect(host.control).toHaveBeenCalledWith('ToggleMaximise');
});

it('rejects malformed host responses before exposing data or retry metadata',async()=>{
  for (const reply of [null,{ok:'true'},{ok:true,error:{}},{ok:false,error:{code:'RateLimited',retryAt:42}}]) {
    bridge(async()=>reply as unknown as Reply);
    expect(errorMessage(await Client.Snapshot().catch(e=>e))).toBe(codedError('InvalidResponse').message);
  }
});

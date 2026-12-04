import { afterEach, expect, it, vi } from 'vitest';
import { readHostDiagnostics } from '../../src/hostDiagnostics';
import { Window } from '../../src/desktop';

afterEach(() => vi.unstubAllGlobals());
const valid = { state:'observed', stage:'game', clientAvailable:true, gameAvailable:true, holdAvailable:true,
  access:{self:'standard',client:'elevated',game:'unknown',elevationMismatch:false} };

it('normalizes permissions and retains no extra transport or native fields', () => {
  const result = readHostDiagnostics({...valid,pid:123,token:'secret',access:{...valid.access,window:456}});
  expect(result.access.elevationMismatch).toBe(true);
  expect(JSON.stringify(result)).not.toMatch(/pid|secret|window|token/);
});

it('pending, inactive and absent targets never inherit a stale mismatch', () => {
  for (const state of ['inactive','pending']) {
    const result = readHostDiagnostics({...valid,state});
    expect(result.clientAvailable).toBe(false); expect(result.gameAvailable).toBe(false);
    expect(result.access).toEqual({self:'unknown',client:'unknown',game:'unknown',elevationMismatch:false});
  }
  const result = readHostDiagnostics({...valid,stage:'pregame',clientAvailable:false});
  expect(result.gameAvailable).toBe(false);expect(result.access.client).toBe('unknown');
  expect(result.access.game).toBe('unknown');expect(result.access.elevationMismatch).toBe(false);
});

it('rejects malformed status instead of inventing ordinary privilege or readiness', () => {
  for (const value of [null,{}, {...valid,state:'ready'}, {...valid,holdAvailable:1}, {...valid,access:{...valid.access,game:'admin'}}]) {
    expect(() => readHostDiagnostics(value)).toThrow();
  }
});

it('reads only the existing Electron control bridge and is absent on legacy Wails', async () => {
  const control = vi.fn().mockResolvedValue(valid);
  vi.stubGlobal('window',{leaguepingo:{control}});
  expect(await Window.HostStatus()).toBe(valid);expect(control).toHaveBeenCalledWith('HostStatus');
  control.mockRejectedValueOnce(new Error('private transport data'));
  await expect(Window.HostStatus()).rejects.toMatchObject({cause:{code:'NetworkUnavailable'}});
  vi.stubGlobal('window',{});
  expect(await Window.HostStatus()).toBe(null);expect(control).toHaveBeenCalledTimes(2);
});

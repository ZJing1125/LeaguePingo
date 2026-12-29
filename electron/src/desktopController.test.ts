import test from 'node:test';
import assert from 'node:assert/strict';
import type { BrowserWindow } from 'electron';
import { DesktopController, type Ports } from './desktopController';
import { RpcFailure } from './sidecar';

const cfg={shortcut:'Ctrl+Shift+P',pinned:true,holdEnabled:true,holdKey:'Backquote',sidebarEnabled:true,previewEnabled:false,sidebarWidth:320};
const snapshot={connected:true,connectionId:1,phase:'ChampSelect',region:'test',gameId:7,generation:1,updatedAt:'2026-12-02T00:00:00Z',participants:[{}]};
function fixture(settings=cfg,autoReady=true) {
  const operations: string[]=[];
  let focused=false,focusable=false;
  let bounds={x:0,y:0,width:320,height:640};
  const window={
    isDestroyed:()=>false,isFocused:()=>focused,getBounds:()=>bounds,
    hide:()=>{operations.push('hide');focused=false;},
    setBounds:(value:typeof bounds)=>{bounds=value;operations.push('bounds');},
    setAlwaysOnTop:(value:boolean)=>operations.push('top:'+value),
    setIgnoreMouseEvents:(value:boolean,...extra:unknown[])=>{assert.equal(extra.length,0);operations.push('ignore:'+value);},
    isFocusable:()=>focusable,
    setFocusable:(value:boolean)=>{focusable=value;operations.push('focusable:'+value);},
    showInactive:()=>operations.push('showInactive'),focus:()=>{focused=true;operations.push('focus');},
    getNativeWindowHandle:()=>Buffer.from([1,0,0,0,0,0,0,0]),
  } as unknown as BrowserWindow;
  const shortcuts=new Set<string>();
  const emitted: {name:string,data:any}[]=[];
  const ports: Ports={main:{hide:()=>operations.push('main.hide'),getNativeWindowHandle:()=>Buffer.from([2,0,0,0,0,0,0,0])} as unknown as BrowserWindow,hud:window,
    call:async(name,args)=>name==='SetOverlayPinned'?args[0]:{...cfg,shortcut:args[0]},
    register:key=>{shortcuts.add(key);return true;},unregister:key=>{shortcuts.delete(key);},
    quick:value=>{if(value && autoReady) controller.quickReady(value.token);},
    prepareHUD:()=>operations.push('prepare:'+emitted.at(-1)?.data?.mode),
    emit:(name,data)=>emitted.push({name,data}),place:(_,width,collapsed)=>({bounds:{x:20,y:20,width:collapsed?28:width,height:640},side:'right',collapsed}),
    panel:()=>({x:100,y:100,width:1100,height:640}),authorizeGame:async()=>true,focusGame:async()=>{operations.push('focusGame');},
  };
  const controller=new DesktopController(ports);
  controller.initialise({settings,snapshot,host:{holdAvailable:true}});
  return {controller,ports,operations,shortcuts,emitted,loseFocus:()=>{focused=false;}};
}

test('sidebar readiness, collapse and repeated snapshot do not mutate native windows',async()=>{
  const f=fixture();
  f.controller.frameChanged({connectionId:1,gameId:7,gameAvailable:true,gameRevision:1,supported:true,clientActive:true,gameActive:false,client:{x:0,y:0,width:1200,height:800}});
  assert.equal(f.controller.getStatus().visible,false);
  await f.controller.call('AuxiliaryReady',[]);
  assert.equal(f.controller.getStatus().mode,'sidebar');
  const count=f.operations.length;
  f.controller.observe({...snapshot});assert.equal(f.operations.length,count);
  await f.controller.call('HideOverlay',[]);assert.equal(f.controller.getStatus().mode,'rail');
  assert.equal(f.operations.includes('focusGame'),false);
  await f.controller.call('SetSidebarCollapsed',[false]);assert.equal(f.controller.getStatus().mode,'sidebar');
  f.controller.frameChanged({connectionId:1,gameId:7,gameAvailable:true,gameRevision:1,supported:true,clientActive:false,gameActive:false,client:{x:0,y:0,width:0,height:0}});
  assert.equal(f.controller.getStatus().visible,false);f.controller.close();
});

test('game entry sleeps main; hold is read-only; explicit close returns focus only if HUD owned it',async()=>{
  const f=fixture();await f.controller.call('AuxiliaryReady',[]);
  f.controller.observe({...snapshot,phase:'InProgress',generation:2});
  f.controller.frameChanged({connectionId:1,gameId:7,gameAvailable:true,gameRevision:1,supported:true,clientActive:false,gameActive:true,client:{x:0,y:0,width:0,height:0}});
  assert.ok(f.operations.includes('main.hide'));
  assert.ok(f.emitted.some(event=>event.name==='leaguepingo:sleep'&&event.data===true));
  f.controller.holdChanged(press);
  assert.equal(f.controller.getStatus().mode,'hold');assert.equal(f.operations.includes('focus'),false);
  assert.deepEqual(f.operations.slice(-4),['ignore:true','focusable:false','prepare:hold','showInactive']);
  await f.controller.call('SetOverlayPinned',[false]);assert.equal(f.operations.at(-1),'top:true');
  const releasing=f.operations.length;
  f.controller.holdChanged({visible:false,available:true,connectionId:1,gameId:7,gameRevision:1});
  assert.deepEqual(f.operations.slice(releasing),['ignore:true','hide']);
  await f.controller.call('ToggleOverlay',[]);assert.equal(f.controller.getStatus().mode,'persistent');
  await f.controller.call('HideOverlay',[]);await Promise.resolve();
  assert.ok(f.operations.indexOf('ignore:true')<f.operations.indexOf('focusGame'));
  assert.equal(f.operations.filter(value=>value==='focusGame').length,1);
  await f.controller.call('ToggleOverlay',[]);f.loseFocus();
  await f.controller.call('HideOverlay',[]);
  assert.equal(f.operations.filter(value=>value==='focusGame').length,1);f.controller.close();
});

test('late focus result cannot hide reopened HUD; stale phase cannot wake main',async()=>{
  const f=fixture();f.controller.observe({...snapshot,phase:'InProgress',generation:2});
  f.controller.frameChanged({connectionId:1,gameId:7,gameAvailable:true,gameRevision:1,supported:true,clientActive:false,gameActive:true,client:{x:0,y:0,width:0,height:0}});
  let complete!:()=>void;
  f.ports.focusGame=()=>new Promise<void>(resolve=>{complete=resolve;});
  await f.controller.call('ToggleOverlay',[]);await f.controller.call('HideOverlay',[]);
  await f.controller.call('ToggleOverlay',[]);
  const count=f.operations.filter(value=>value==='hide').length;
  complete();await new Promise(resolve=>setImmediate(resolve));
  assert.equal(f.operations.filter(value=>value==='hide').length,count);
  f.controller.observe(snapshot);assert.equal(f.emitted.some(event=>event.name==='leaguepingo:sleep'&&event.data===false),false);
  f.controller.close();
});

test('shortcut registration and persisted configuration roll back on failure',async()=>{
  const f=fixture();
  f.ports.call=async()=>{throw new RpcFailure('SettingsWriteFailed');};
  await assert.rejects(f.controller.call('ConfigureShortcut',['Ctrl+Shift+Q']));
  assert.deepEqual([...f.shortcuts],['Ctrl+Shift+P']);assert.equal(f.controller.getStatus().shortcut,'Ctrl+Shift+P');
  f.ports.register=()=>false;
  await assert.rejects(f.controller.call('ConfigureShortcut',['Ctrl+Shift+R']),error=>error instanceof RpcFailure&&error.code==='ShortcutUnavailable');
  f.controller.close();assert.equal(f.shortcuts.size,0);
  await assert.rejects(f.controller.call('ToggleOverlay',[]));
});

test('transport loss requires release even when bootstrap repeats a held key',async()=>{
  const f=fixture();await f.controller.call('AuxiliaryReady',[]);f.controller.observe({...snapshot,phase:'InProgress',generation:2});
  f.controller.frameChanged({connectionId:1,gameId:7,gameAvailable:true,gameRevision:1,supported:true,clientActive:false,gameActive:true,client:{x:0,y:0,width:0,height:0}});
  f.controller.holdChanged(press);
  assert.equal(f.controller.getStatus().mode,'hold');
  f.controller.suspend();assert.equal(f.controller.getStatus().visible,false);
  await assert.rejects(f.controller.call('ToggleOverlay',[]));
  f.controller.frameChanged(gameFrame);
  f.controller.holdChanged(press);
  f.controller.resume();
  f.controller.holdChanged(press);
  assert.equal(f.controller.getStatus().mode,'hidden');
  f.controller.holdChanged({...press,visible:false});
  f.controller.holdChanged(press);
  assert.equal(f.controller.getStatus().mode,'hold');
  f.controller.close();
});

test('preview expires once per region/game and is canceled on Alt+Tab',async t=>{
  t.mock.timers.enable({apis:['Date','setTimeout'],now:Date.parse('2026-12-02T00:00:00Z')});
  const f=fixture({...cfg,previewEnabled:true});
  await f.controller.call('AuxiliaryReady',[]);
  f.controller.observe({...snapshot,phase:'InProgress',generation:2});
  f.controller.frameChanged({connectionId:1,gameId:7,gameAvailable:true,gameRevision:1,supported:true,clientActive:false,gameActive:true,client:{x:0,y:0,width:0,height:0}});
  const frame={connectionId:1,gameId:7,gameAvailable:true,gameRevision:1,supported:true,clientActive:false,gameActive:true,client:{x:0,y:0,width:0,height:0}};
  f.controller.frameChanged(frame);assert.equal(f.controller.getStatus().mode,'preview');
  t.mock.timers.tick(6000);assert.equal(f.controller.getStatus().visible,false);
  f.controller.frameChanged(frame);assert.equal(f.controller.getStatus().visible,false);
  f.controller.observe({...snapshot,gameId:8,phase:'InProgress',generation:3});assert.equal(f.controller.getStatus().visible,false);
  f.controller.frameChanged({...frame,gameId:8,gameRevision:2});assert.equal(f.controller.getStatus().mode,'preview');
  f.controller.frameChanged({...frame,gameId:8,gameRevision:2,gameActive:false});assert.equal(f.controller.getStatus().visible,false);
  f.controller.frameChanged({...frame,gameId:8,gameRevision:2});assert.equal(f.controller.getStatus().visible,false);f.controller.close();
});

test('pregame sidebar actions do not consume the upcoming game preview',async()=>{
  const f=fixture({...cfg,previewEnabled:true});await f.controller.call('AuxiliaryReady',[]);
  f.controller.frameChanged({connectionId:1,gameId:7,gameAvailable:true,gameRevision:1,supported:true,clientActive:true,gameActive:false,client:{x:0,y:0,width:1200,height:800}});
  await f.controller.call('HideOverlay',[]);
  f.controller.observe({...snapshot,phase:'InProgress',generation:2});
  f.controller.frameChanged({connectionId:1,gameId:7,gameAvailable:true,gameRevision:1,supported:true,clientActive:false,gameActive:true,client:{x:0,y:0,width:0,height:0}});
  f.controller.frameChanged({connectionId:1,gameId:7,gameAvailable:true,gameRevision:1,supported:true,clientActive:false,gameActive:true,client:{x:0,y:0,width:0,height:0}});
  assert.equal(f.controller.getStatus().mode,'preview');f.controller.close();
});

test('late game ID and Reconnect cannot renew a dismissed entry preview',async()=>{
  for (const dismiss of ['manual','reconnect']) {
    const f=fixture({...cfg,previewEnabled:true});await f.controller.call('AuxiliaryReady',[]);
    f.controller.observe({...snapshot,gameId:0,phase:'GameStart',generation:2});
    if (dismiss==='manual') {await f.controller.call('ToggleOverlay',[]);await f.controller.call('HideOverlay',[]);}
    else f.controller.observe({...snapshot,gameId:0,phase:'Reconnect',generation:3});
    f.controller.observe({...snapshot,phase:'InProgress',generation:4});
    f.controller.frameChanged({connectionId:1,gameId:7,gameAvailable:true,gameRevision:1,supported:true,clientActive:false,gameActive:true,client:{x:0,y:0,width:0,height:0}});
    assert.equal(f.controller.getStatus().visible,false,dismiss);f.controller.close();
  }
});

test('client frames cannot cross connections and future frames survive event reordering',async()=>{
 const f=fixture();
 await f.controller.call('AuxiliaryReady',[]);
 f.controller.observe({...snapshot,connectionId:1});
 const frame={connectionId:1,gameId:7,gameAvailable:true,gameRevision:1,supported:true,clientActive:true,gameActive:false,client:{x:0,y:0,width:1200,height:800}};
 f.controller.frameChanged(frame);assert.equal(f.controller.getStatus().mode,'sidebar');
 f.controller.frameChanged({...frame,connectionId:2});assert.equal(f.controller.getStatus().visible,false);
 f.controller.frameChanged({...frame,connectionId:undefined});assert.equal(f.controller.getStatus().visible,false);
 f.controller.observe({...snapshot,generation:2,connectionId:2});assert.equal(f.controller.getStatus().mode,'sidebar');
 const count=f.operations.length;
 f.controller.frameChanged(frame);assert.equal(f.operations.length,count);
 f.controller.observe({...snapshot,generation:3,connectionId:3});assert.equal(f.controller.getStatus().visible,false);
 f.controller.frameChanged({...frame,connectionId:2});assert.equal(f.controller.getStatus().visible,false);
 f.controller.frameChanged({...frame,connectionId:undefined});assert.equal(f.controller.getStatus().visible,false);
 f.controller.close();
});

test('game authorization cannot reopen after a game switch or transport loss',async()=>{
 for(const action of ['switch','suspend','close']) {
  const f=fixture();f.controller.observe({...snapshot,phase:'InProgress',generation:2});
  f.controller.frameChanged({connectionId:1,gameId:7,gameRevision:1,gameAvailable:true,supported:true,clientActive:false,gameActive:true,client:{x:0,y:0,width:0,height:0}});
  let finish!:(allowed:boolean)=>void;
  f.ports.authorizeGame=()=>new Promise(resolve=>{finish=resolve;});
  const pending=f.controller.call('ToggleOverlay',[]);
  if(action==='switch')f.controller.observe({...snapshot,gameId:8,phase:'InProgress',generation:3});
  if(action==='suspend')f.controller.suspend();
  if(action==='close')f.controller.close();
  finish(true);await pending;
  assert.equal(f.controller.getStatus().visible,false,action);f.controller.close();
 }
});

test('foreign hold state and unverified explicit game windows stay hidden',async()=>{
 const f=fixture();f.controller.observe({...snapshot,phase:'InProgress',generation:2});
 f.controller.holdChanged({visible:true,available:true,connectionId:2,gameId:7,gameRevision:1});assert.equal(f.controller.getStatus().visible,false);
 f.controller.holdChanged({visible:true,available:true,connectionId:1,gameId:8,gameRevision:1});assert.equal(f.controller.getStatus().visible,false);
 assert.equal(await f.controller.call('ToggleOverlay',[]),false);
 f.controller.frameChanged({connectionId:1,gameId:7,gameRevision:2,gameAvailable:true,supported:true,clientActive:false,gameActive:true,client:{x:0,y:0,width:0,height:0}});
 f.ports.authorizeGame=async()=>false;assert.equal(await f.controller.call('ToggleOverlay',[]),false);
 f.controller.holdChanged(press);assert.equal(f.controller.getStatus().visible,false);
 f.controller.close();
});

test('late game authorization cannot open a replaced native target or foreign frame',async()=>{
 for(const next of [{gameRevision:2},{connectionId:2}]) {
  const f=fixture();f.controller.observe({...snapshot,phase:'InProgress',generation:2});
  const frame={connectionId:1,gameId:7,gameRevision:1,gameAvailable:true,supported:true,clientActive:false,gameActive:true,client:{x:0,y:0,width:0,height:0}};
  f.controller.frameChanged(frame);
  let finish!:(allowed:boolean)=>void;
  f.ports.authorizeGame=()=>new Promise(resolve=>{finish=resolve;});
  const pending=f.controller.call('ToggleOverlay',[]);
  f.controller.frameChanged({...frame,...next});
  finish(true);
  assert.equal(await pending,false);
  assert.equal(f.controller.getStatus().visible,false);
  f.controller.close();
 }
});

test('reopening HUD aborts a pending native focus return',async()=>{
 const f=fixture();f.controller.observe({...snapshot,phase:'InProgress',generation:2});
 f.controller.frameChanged({connectionId:1,gameId:7,gameRevision:1,gameAvailable:true,supported:true,clientActive:false,gameActive:true,client:{x:0,y:0,width:0,height:0}});
 let signal:AbortSignal|undefined;
 let finish!:()=>void;
 f.ports.focusGame=(_own,_connection,_game,_revision,value)=>{signal=value;return new Promise<void>(resolve=>{finish=resolve;});};
 await f.controller.call('ToggleOverlay',[]);await f.controller.call('HideOverlay',[]);
 assert.equal(signal?.aborted,false);
 await f.controller.call('ToggleOverlay',[]);assert.equal(signal?.aborted,true);
 finish();f.controller.close();
});

const press = {get quick(){return {generation:1,liveSeq:8,press:1,expires:Date.now()+4000,buildUntil:0,start:10,end:130,rows:{self:"1 / 0"}};},visible:true,available:true,connectionId:1,gameId:7,gameRevision:1};
const gameFrame = {connectionId:1,gameId:7,gameRevision:1,gameAvailable:true,gameActive:true,
  supported:true,clientActive:false,client:{x:0,y:0,width:0,height:0}};

test('a press before renderer readiness cannot open later or through key repeat',async()=>{
  const f=fixture();
  f.controller.observe({...snapshot,phase:'InProgress',generation:2});
  f.controller.frameChanged(gameFrame);
  f.controller.holdChanged(press);
  assert.equal(f.controller.getStatus().visible,false);
  await f.controller.call('AuxiliaryReady',[]);
  f.controller.holdChanged(press);
  assert.equal(f.controller.getStatus().visible,false);
  f.controller.holdChanged({...press,visible:false});
  f.controller.holdChanged(press);
  f.controller.holdChanged(press);
  assert.equal(f.operations.filter(op=>op==='showInactive').length,1);
  f.controller.close();
});

test('lost foreground and replaced native target revoke hold without restoring focus',async()=>{
  for(const change of [{gameActive:false},{gameAvailable:false},{gameRevision:2},{connectionId:2},{gameId:8}]) {
    const f=fixture();await f.controller.call('AuxiliaryReady',[]);
    f.controller.observe({...snapshot,phase:'InProgress',generation:2});
    f.controller.frameChanged(gameFrame);
    f.controller.holdChanged(press);
    assert.equal(f.controller.getStatus().mode,'hold');
    f.controller.frameChanged({...gameFrame,...change});
    assert.equal(f.controller.getStatus().visible,false,JSON.stringify(change));
    f.controller.holdChanged(press);
    assert.equal(f.controller.getStatus().visible,false);
    assert.ok(!f.operations.includes('focusGame') && !f.operations.includes('focus'));
    f.controller.close();
  }
});

test('disabled or unavailable input and unmatched frames cannot authorize hold',async()=>{
  for(const change of ['disabled','unavailable','missing','inactive','future']) {
    const f=fixture({...cfg,holdEnabled:change!=='disabled'});
    await f.controller.call('AuxiliaryReady',[]);
    f.controller.observe({...snapshot,phase:'InProgress',generation:2});
    if(change!=='missing') f.controller.frameChanged({...gameFrame,gameActive:change!=='inactive'});
    f.controller.holdChanged({...press,available:change!=='unavailable',gameRevision:change==='future'?2:1});
    assert.equal(f.controller.getStatus().visible,false,change);
    f.controller.close();
  }
});

test('bootstrap key level cannot open a hold and remapping revokes an active hold',async()=>{
  const f=fixture();
  await f.controller.call('AuxiliaryReady',[]);
  f.controller.initialise({settings:cfg,snapshot:{...snapshot,phase:'InProgress',generation:2},
    host:{frame:gameFrame,holdVisible:true,holdAvailable:true,holdConnectionId:1,holdGameId:7,holdGameRevision:1}});
  assert.equal(f.controller.getStatus().visible,false);
  f.controller.holdChanged(press);
  assert.equal(f.controller.getStatus().visible,false);
  f.controller.holdChanged({...press,visible:false});
  f.controller.holdChanged(press);
  assert.equal(f.controller.getStatus().mode,'hold');
  f.ports.call=async()=>({...cfg,holdKey:'F9'});
  await f.controller.call('ConfigureHold',[true,'F9']);
  assert.equal(f.controller.getStatus().visible,false);
  assert.ok(!f.operations.includes('focusGame'));
  f.controller.close();
});

test('a fresh key cannot reuse the last foreground frame after transport loss',async()=>{
  const f=fixture();await f.controller.call('AuxiliaryReady',[]);
  f.controller.observe({...snapshot,phase:'InProgress',generation:2});
  f.controller.frameChanged(gameFrame);
  f.controller.suspend();
  f.controller.resume();
  f.controller.holdChanged(press);
  assert.equal(f.controller.getStatus().visible,false);
  f.controller.frameChanged(gameFrame);
  assert.equal(f.controller.getStatus().visible,false);
  f.controller.holdChanged({...press,visible:false});
  f.controller.holdChanged(press);
  assert.equal(f.controller.getStatus().mode,'hold');
  f.controller.close();
});

test('only current committed quick frame may show; release, trim and expiry revoke it',async t=>{
  t.mock.timers.enable({apis:['Date','setTimeout'],now:10000});
  const f=fixture(cfg,false);
  const c=f.controller;
  await c.call('AuxiliaryReady',[]);
  c.observe({...snapshot,phase:'InProgress',generation:2});
  c.frameChanged(gameFrame);
  const staged:Array<number|null>=[];
  f.ports.quick=value=>staged.push(value?.token??null);
  const release={...press,visible:false};
  c.holdChanged(press);
  assert.equal(c.getStatus().visible,false);
  c.holdChanged(release);
  c.quickReady(1);
  assert.equal(c.getStatus().visible,false);
  c.holdChanged({...press,quick:{...press.quick,press:2,rows:{self:'1 / 0',share:'50%'}}});
  c.quickReady(1);
  c.trimQuick(1,[]);
  assert.equal(c.getStatus().visible,false);
  c.trimQuick(2,['self']);
  c.quickReady(2);
  assert.equal(c.getStatus().visible,false);
  c.quickReady(3);
  assert.equal(c.getStatus().mode,'hold');
  c.quickReady(3);
  assert.equal(f.operations.filter(x=>x==='showInactive').length,1);
  t.mock.timers.tick(4000);
  assert.equal(c.getStatus().visible,false);
  assert.deepEqual(staged,[1,null,2,3,null]);
  c.holdChanged(release);
  c.holdChanged(press);
  c.frameChanged({...gameFrame,gameActive:false});
  c.quickReady(4);
  assert.equal(c.getStatus().visible,false);
  c.close();
});

test('no snapshot means no window; stale acknowledgements cannot reopen after reconnect',async()=>{
  const f=fixture(cfg,false);
  const c=f.controller;
  await c.call('AuxiliaryReady',[]);
  c.observe({...snapshot,phase:'InProgress',generation:2});
  c.frameChanged(gameFrame);
  c.holdChanged({...press,quick:undefined});
  c.holdChanged(press);
  c.quickReady(1);
  assert.equal(c.getStatus().visible,false);
  c.holdChanged({...press,visible:false});
  c.holdChanged(press);
  c.suspend();
  c.frameChanged(gameFrame);
  c.resume();
  c.quickReady(1);
  assert.equal(c.getStatus().visible,false);
  c.close();
});

const viewportFrame={...press,gameAvailable:true,supported:true,clientActive:false,gameActive:true,
  client:{x:0,y:0,width:0,height:0},gameClient:{x:-1400,y:20,width:1280,height:720}};

test('a moved game invalidates a pending ACK and display changes retire the visible hold',async()=>{
  const f=fixture(cfg,false);
  f.ports.gameHUD=rect=>rect;
  await f.controller.call('AuxiliaryReady',[]);
  f.controller.observe({...snapshot,phase:'InProgress',generation:2});
  f.controller.frameChanged(viewportFrame);
  f.controller.holdChanged(press);
  assert.deepEqual(f.ports.hud.getBounds(),viewportFrame.gameClient);
  const moved={...viewportFrame,gameClient:{...viewportFrame.gameClient,x:12}};
  f.controller.frameChanged(moved);
  f.controller.quickReady(1);
  assert.equal(f.controller.getStatus().visible,false);
  f.controller.holdChanged({...press,visible:false});
  f.controller.holdChanged(press);
  f.controller.quickReady(2);
  assert.equal(f.controller.getStatus().mode,'hold');
  assert.deepEqual(f.ports.hud.getBounds(),moved.gameClient);
  f.controller.refreshDisplays();
  assert.equal(f.controller.getStatus().visible,false);
  f.controller.close();
});

test('caption waits for verified bounds, stays read-only and retires on geometry loss',async()=>{
  const f=fixture({...cfg,previewEnabled:true});
  f.ports.captionPreview=true;
  f.ports.gameHUD=(rect,mode)=>{assert.equal(mode,'caption');return rect;};
  await f.controller.call('AuxiliaryReady',[]);
  f.controller.observe({...snapshot,phase:'InProgress',generation:2});
  f.controller.frameChanged({...viewportFrame,gameClient:undefined});
  assert.equal(f.controller.getStatus().visible,false);
  f.controller.frameChanged(viewportFrame);
  assert.equal(f.controller.getStatus().mode,'preview');
  assert.deepEqual(f.ports.hud.getBounds(),viewportFrame.gameClient);
  assert.equal(f.operations.includes('focus'),false);
  f.controller.frameChanged({...viewportFrame,gameClient:undefined});
  assert.equal(f.controller.getStatus().visible,false);
  f.controller.close();
});

test('resident captions require an acknowledged hold, retire on empty and reject late retirement',async()=>{
  const f=fixture({...cfg,previewEnabled:true},false);
  f.ports.residentCaption=true;
  f.ports.gameHUD=rect=>rect;
  await f.controller.call('AuxiliaryReady',[]);
  f.controller.observe({...snapshot,phase:'InProgress',generation:2});
  f.controller.frameChanged(viewportFrame);
  const release=()=>f.controller.holdChanged({...press,visible:false});
  assert.equal(f.controller.getStatus().visible,false);
  f.controller.holdChanged(press);
  release();
  f.controller.quickReady(1);
  assert.equal(f.controller.getStatus().visible,false);
  f.controller.holdChanged(press);
  f.controller.quickReady(2);
  const beforeRelease=f.operations.length;
  release();
  assert.ok(!f.operations.slice(beforeRelease).some(op=>op.startsWith('focusable:')));
  const first=f.controller.getStatus();
  assert.equal(first.mode,'caption');
  assert.equal(f.operations.includes('focus'),false);
  f.controller.holdChanged(press);
  f.controller.quickReady(3);
  f.controller.captionEmpty(first.revision);
  assert.equal(f.controller.getStatus().mode,'hold');
  release();
  f.controller.captionEmpty(first.revision);
  assert.equal(f.controller.getStatus().mode,'caption');
  f.controller.captionEmpty(f.controller.getStatus().revision);
  assert.equal(f.controller.getStatus().visible,false);
  f.controller.close();
});

test('secondary workspace needs explicit consent and current verified geometry, never focus',()=>{
  const f=fixture();
  const main=f.ports.main;
  main.isVisible=()=>true;
  main.isMinimized=()=>false;
  main.showInactive=()=>{f.operations.push('main.inactive');};
  f.ports.canKeepMain=()=>true;
  f.controller.setKeepSecondary(true);
  f.controller.observe({...snapshot,phase:'GameStart',generation:2});
  const area={x:0,y:0,width:1280,height:720};
  const frame={connectionId:1,gameId:7,gameAvailable:true,gameRevision:2,supported:true,clientActive:false,gameActive:true,client:area,gameClient:area};
  f.controller.frameChanged({...frame,gameId:6});
  assert.ok(!f.operations.includes('main.inactive'));
  f.controller.frameChanged(frame);
  f.controller.frameChanged(frame);
  assert.equal(f.operations.filter(op=>op==='main.inactive').length,1);
  f.ports.canKeepMain=()=>false;
  f.controller.recheckMain();
  assert.equal(f.operations.at(-1),'main.hide');
  f.ports.canKeepMain=()=>true;
  f.controller.frameChanged(frame);
  assert.equal(f.operations.filter(op=>op==='main.inactive').length,1);
});

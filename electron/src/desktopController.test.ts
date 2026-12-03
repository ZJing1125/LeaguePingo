import test from 'node:test';
import assert from 'node:assert/strict';
import type { BrowserWindow } from 'electron';
import { DesktopController, type Ports } from './desktopController';
import { RpcFailure } from './sidecar';

const cfg={shortcut:'Ctrl+Shift+P',pinned:true,holdEnabled:true,holdKey:'Backquote',sidebarEnabled:true,previewEnabled:false,sidebarWidth:320};
const snapshot={connected:true,phase:'ChampSelect',region:'test',gameId:7,generation:1,updatedAt:'2026-12-02T00:00:00Z',participants:[{}]};
function fixture(settings=cfg) {
  const operations: string[]=[];
  let focused=false;
  let bounds={x:0,y:0,width:320,height:640};
  const window={
    isDestroyed:()=>false,isFocused:()=>focused,getBounds:()=>bounds,
    hide:()=>{operations.push('hide');focused=false;},
    setBounds:(value:typeof bounds)=>{bounds=value;operations.push('bounds');},
    setAlwaysOnTop:(value:boolean)=>operations.push('top:'+value),
    setIgnoreMouseEvents:(value:boolean,...extra:unknown[])=>{assert.equal(extra.length,0);operations.push('ignore:'+value);},
    setFocusable:(value:boolean)=>operations.push('focusable:'+value),
    showInactive:()=>operations.push('showInactive'),focus:()=>{focused=true;operations.push('focus');},
    getNativeWindowHandle:()=>Buffer.from([1,0,0,0,0,0,0,0]),
  } as unknown as BrowserWindow;
  const shortcuts=new Set<string>();
  const emitted: {name:string,data:any}[]=[];
  const ports: Ports={main:{hide:()=>operations.push('main.hide')} as unknown as BrowserWindow,hud:window,
    call:async(name,args)=>name==='SetOverlayPinned'?args[0]:{...cfg,shortcut:args[0]},
    register:key=>{shortcuts.add(key);return true;},unregister:key=>{shortcuts.delete(key);},
    emit:(name,data)=>emitted.push({name,data}),place:(_,width,collapsed)=>({bounds:{x:20,y:20,width:collapsed?28:width,height:640},side:'right',collapsed}),
    panel:()=>({x:100,y:100,width:1100,height:640}),focusGame:async()=>{operations.push('focusGame');},
  };
  const controller=new DesktopController(ports);
  controller.initialise({settings,snapshot,host:{holdAvailable:true}});
  return {controller,ports,operations,shortcuts,emitted,loseFocus:()=>{focused=false;}};
}

test('sidebar readiness, collapse and repeated snapshot do not mutate native windows',async()=>{
  const f=fixture();
  f.controller.frameChanged({supported:true,clientActive:true,gameActive:false,client:{x:0,y:0,width:1200,height:800}});
  assert.equal(f.controller.getStatus().visible,false);
  await f.controller.call('AuxiliaryReady',[]);
  assert.equal(f.controller.getStatus().mode,'sidebar');
  const count=f.operations.length;
  f.controller.observe({...snapshot});assert.equal(f.operations.length,count);
  await f.controller.call('HideOverlay',[]);assert.equal(f.controller.getStatus().mode,'rail');
  assert.equal(f.operations.includes('focusGame'),false);
  await f.controller.call('SetSidebarCollapsed',[false]);assert.equal(f.controller.getStatus().mode,'sidebar');
  f.controller.frameChanged({supported:true,clientActive:false,gameActive:false,client:{x:0,y:0,width:0,height:0}});
  assert.equal(f.controller.getStatus().visible,false);f.controller.close();
});

test('game entry sleeps main; hold is read-only; explicit close returns focus only if HUD owned it',async()=>{
  const f=fixture();await f.controller.call('AuxiliaryReady',[]);
  f.controller.observe({...snapshot,phase:'InProgress',generation:2});
  assert.ok(f.operations.includes('main.hide'));
  assert.ok(f.emitted.some(event=>event.name==='leaguepingo:sleep'&&event.data===true));
  f.controller.holdChanged({visible:true,available:true});
  assert.equal(f.controller.getStatus().mode,'hold');assert.equal(f.operations.includes('focus'),false);
  assert.deepEqual(f.operations.slice(-3),['ignore:true','focusable:false','showInactive']);
  await f.controller.call('SetOverlayPinned',[false]);assert.equal(f.operations.at(-1),'top:true');
  f.controller.holdChanged({visible:false,available:true});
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

test('transport loss hides HUD and blocks reopening until a fresh bootstrap',async()=>{
  const f=fixture();f.controller.observe({...snapshot,phase:'InProgress',generation:2});
  f.controller.holdChanged({visible:true,available:true});
  assert.equal(f.controller.getStatus().mode,'hold');
  f.controller.suspend();assert.equal(f.controller.getStatus().visible,false);
  await assert.rejects(f.controller.call('ToggleOverlay',[]));
  f.controller.resume();assert.equal(f.controller.getStatus().mode,'hold');
  f.controller.close();
});

test('preview expires once per region/game and is canceled on Alt+Tab',async t=>{
  t.mock.timers.enable({apis:['Date','setTimeout'],now:Date.parse('2026-12-02T00:00:00Z')});
  const f=fixture({...cfg,previewEnabled:true});
  await f.controller.call('AuxiliaryReady',[]);
  f.controller.observe({...snapshot,phase:'InProgress',generation:2});
  const frame={supported:true,clientActive:false,gameActive:true,client:{x:0,y:0,width:0,height:0}};
  f.controller.frameChanged(frame);assert.equal(f.controller.getStatus().mode,'preview');
  t.mock.timers.tick(6000);assert.equal(f.controller.getStatus().visible,false);
  f.controller.frameChanged(frame);assert.equal(f.controller.getStatus().visible,false);
  f.controller.observe({...snapshot,gameId:8,phase:'InProgress',generation:3});assert.equal(f.controller.getStatus().mode,'preview');
  f.controller.frameChanged({...frame,gameActive:false});assert.equal(f.controller.getStatus().visible,false);
  f.controller.frameChanged(frame);assert.equal(f.controller.getStatus().visible,false);f.controller.close();
});

test('pregame sidebar actions do not consume the upcoming game preview',async()=>{
  const f=fixture({...cfg,previewEnabled:true});await f.controller.call('AuxiliaryReady',[]);
  f.controller.frameChanged({supported:true,clientActive:true,gameActive:false,client:{x:0,y:0,width:1200,height:800}});
  await f.controller.call('HideOverlay',[]);
  f.controller.observe({...snapshot,phase:'InProgress',generation:2});
  f.controller.frameChanged({supported:true,clientActive:false,gameActive:true,client:{x:0,y:0,width:0,height:0}});
  assert.equal(f.controller.getStatus().mode,'preview');f.controller.close();
});

test('late game ID and Reconnect cannot renew a dismissed entry preview',async()=>{
  for (const dismiss of ['manual','reconnect']) {
    const f=fixture({...cfg,previewEnabled:true});await f.controller.call('AuxiliaryReady',[]);
    f.controller.observe({...snapshot,gameId:0,phase:'GameStart',generation:2});
    if (dismiss==='manual') {await f.controller.call('ToggleOverlay',[]);await f.controller.call('HideOverlay',[]);}
    else f.controller.observe({...snapshot,gameId:0,phase:'Reconnect',generation:3});
    f.controller.observe({...snapshot,phase:'InProgress',generation:4});
    f.controller.frameChanged({supported:true,clientActive:false,gameActive:true,client:{x:0,y:0,width:0,height:0}});
    assert.equal(f.controller.getStatus().visible,false,dismiss);f.controller.close();
  }
});

test('client frames cannot cross connections and future frames survive event reordering',async()=>{
 const f=fixture();
 await f.controller.call('AuxiliaryReady',[]);
 f.controller.observe({...snapshot,connectionId:1});
 const frame={supported:true,clientActive:true,gameActive:false,client:{x:0,y:0,width:1200,height:800},connectionId:1};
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

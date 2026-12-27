import test from 'node:test';
import assert from 'node:assert/strict';
import type { Screen } from 'electron';
import { dock, panel, fit, gameHUD, separateDisplays } from './placement';

function display(workArea = {x:0,y:0,width:1920,height:1040}) {
  return {getDisplayMatching:()=>({workArea}),getDisplayNearestPoint:()=>({workArea}),getCursorScreenPoint:()=>({x:0,y:0}),screenToDipRect:(_:unknown,rect:unknown)=>rect} as unknown as Screen;
}
test('docking fits work area and recovers from forced rail on resize',()=>{
  const screen=display();
  const cramped=dock(screen,{x:0,y:0,width:1900,height:1080},320,false);
  assert.equal(cramped.collapsed,true);assert.equal(cramped.bounds.width,28);
  assert.equal(dock(screen,{x:400,y:0,width:1100,height:700},324,true,44).bounds.width,44);
  const normal=dock(screen,{x:400,y:300,width:1100,height:900},320,false);
  assert.equal(normal.side,'left');assert.equal(normal.collapsed,false);
  assert.equal(normal.bounds.y+normal.bounds.height,1040);
  assert.equal(dock(screen,{x:400,y:0,width:1100,height:800},320,true).bounds.width,28);
});
test('negative monitor coordinates and small displays remain visible',()=>{
  const screen=display({x:-1280,y:-100,width:1280,height:720});
  const placement=dock(screen,{x:-1000,y:500,width:900,height:500},320,false);
  assert.ok(placement.bounds.x>=-1280);
  assert.ok(placement.bounds.x+placement.bounds.width<=0);
  assert.ok(placement.bounds.y+placement.bounds.height<=620);
  assert.deepEqual(panel(display({x:-640,y:0,width:640,height:480})),{x:-640,y:0,width:640,height:480});
  assert.deepEqual(fit(display(),{x:-5000,y:3000,width:640,height:480},{width:880,height:640}),{x:0,y:400,width:880,height:640});
});

test('game HUD anchors use client pixels on the target display, including negative origins',()=>{
  const physical={x:-2400,y:150,width:1920,height:1080};
  const screen={
    screenToDipRect:(window:unknown,rect:unknown)=>{
      assert.equal(window,null);
      assert.deepEqual(rect,physical);
      return {x:-1600,y:100,width:1280,height:720};
    },
    getDisplayMatching:()=>({bounds:{x:-1700,y:0,width:1700,height:960}}),
  } as unknown as Screen;
  const quick=gameHUD(screen,physical,'hold')!;
  assert.equal(quick.width-40,Math.round(1280*.58));
  assert.equal(quick.x+quick.width/2,-960);
  assert.equal(quick.y+quick.height/2,460);
  const caption=gameHUD(screen,physical,'caption')!;
  assert.ok(Math.abs(caption.x+caption.width*.014-(-1600+1280*.014))<=.5);
  assert.ok(Math.abs(caption.y+caption.height*.19-(100+720*.19))<=.5);
});

test('game HUD skips absent, too small and split-display clients',()=>{
  const bounds={x:0,y:0,width:1280,height:720};
  const screen={screenToDipRect:(_:unknown,r:unknown)=>r,getDisplayMatching:()=>({bounds})} as unknown as Screen;
  for (const rect of [{...bounds,width:0},{...bounds,height:250},{...bounds,x:-40},{...bounds,y:30}]) {
    assert.equal(gameHUD(screen,rect,'hold'),undefined);
    assert.equal(gameHUD(screen,rect,'caption'),undefined);
  }
  assert.equal(gameHUD(screen,bounds,'caption')?.height,200);
});

test('retention requires separate unambiguous displays after physical to DIP conversion', () => {
  const game = {x:0,y:0,width:1920,height:1080};
  const second = {x:-1280,y:0,width:1280,height:800};
  const displays = [{id:1,bounds:game},{id:2,bounds:second}];
  const screen = {getAllDisplays:()=>displays,screenToDipRect:(_:unknown,r:typeof game)=>({...r,width:r.width/2})} as unknown as Screen;
  const physical = {...game,width:3840};
  assert.equal(separateDisplays(screen,second,physical),true);
  assert.equal(separateDisplays(screen,game,physical),false);
  assert.equal(separateDisplays(screen,{...second,x:-1000},physical),false);
  assert.equal(separateDisplays(screen,second,{...physical,width:0}),false);
  displays.pop();
  assert.equal(separateDisplays(screen,second,physical),false);
});

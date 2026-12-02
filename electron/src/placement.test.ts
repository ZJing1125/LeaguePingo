import test from 'node:test';
import assert from 'node:assert/strict';
import type { Screen } from 'electron';
import { dock, panel, fit } from './placement';

function display(workArea = {x:0,y:0,width:1920,height:1040}) {
  return {getDisplayMatching:()=>({workArea}),getDisplayNearestPoint:()=>({workArea}),getCursorScreenPoint:()=>({x:0,y:0}),screenToDipRect:(_:unknown,rect:unknown)=>rect} as unknown as Screen;
}
test('docking fits work area and recovers from forced rail on resize',()=>{
  const screen=display();
  const cramped=dock(screen,{x:0,y:0,width:1900,height:1080},320,false);
  assert.equal(cramped.collapsed,true);assert.equal(cramped.bounds.width,28);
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

import test from 'node:test';
import assert from 'node:assert/strict';
import { RendererMessages, type RendererEvent } from './rendererMessages';

test('sleeping windows coalesce snapshots while retaining bounded per-player recovery',()=>{
  const messages=new RendererMessages();
  for(let i=0;i<100;i++) {
    messages.add({name:'leaguepingo:snapshot',data:i});
    messages.add({name:'leaguepingo:player-updated',data:{key:String(i)}});
  }
  messages.add({name:'leaguepingo:player-updated',data:{key:'99',profile:'latest'}});
  const result:RendererEvent[]=[];messages.flush(event=>result.push(event));
  assert.equal(result.length,65);
  assert.equal(result[0].data,99);
  assert.deepEqual(result.at(-1)?.data,{key:'99',profile:'latest'});
  assert.equal((result[1].data as {key:string}).key,'36');
  messages.flush(()=>assert.fail('messages replayed twice'));
});

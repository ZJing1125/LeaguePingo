import test from 'node:test';
import assert from 'node:assert/strict';
import { externalGuideURL } from './externalURL';

test('only public OP.GG guide links can leave the application',()=>{
  const valid='https://op.gg/zh-cn/lol/champions/galio/build/mid?type=ranked&tier=all&region=global';
  assert.equal(externalGuideURL(valid),valid);
  assert.ok(externalGuideURL('https://op.gg/zh-cn/lol/modes/aram-mayhem/galio/build'));
  for (const value of ['file:///C:/Windows/cmd.exe','javascript:alert(1)','http://op.gg/zh-cn/lol/champions/galio/build','https://op.gg.evil.test/zh-cn/lol/champions/galio/build','https://op.gg@evil.test/zh-cn/lol/champions/galio/build','https://user:pass@op.gg/zh-cn/lol/champions/galio/build','https://op.gg:8443/zh-cn/lol/champions/galio/build','https://op.gg/not-a-guide','https://op.gg/zh-cn/lol/champions/../../../../redirect']) assert.equal(externalGuideURL(value),undefined,value);
});

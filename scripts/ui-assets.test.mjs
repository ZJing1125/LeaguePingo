import { catalogChanges } from './catalog-changes.mjs';
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';
import { createHash } from 'node:crypto';
test('official emblems and HD splash images retain source integrity within the UI asset budget', async () => {
  const root = new URL('../frontend/src/assets/game/', import.meta.url);
  const catalog = JSON.parse(await readFile(new URL('catalog.json', root)));
  let total = 0;
  for (const kind of ['splashes', 'ranks']) {
    const manifest = JSON.parse(await readFile(new URL(`${kind}/manifest.json`, root)));
    if (kind === 'splashes') { assert.equal(manifest.catalogVersion, catalog.version); assert.deepEqual(Object.keys(manifest.images).sort(), Object.keys(catalog.champions).sort()); }
    else assert.deepEqual(Object.keys(manifest.images).sort(), ['IRON','BRONZE','SILVER','GOLD','PLATINUM','EMERALD','DIAMOND','MASTER','GRANDMASTER','CHALLENGER'].sort());
    for (const [id, entry] of Object.entries(manifest.images)) {
      const b = await readFile(new URL(`${kind}/${id}.${kind === 'ranks' ? 'png' : 'jpg'}`, root));
      assert.equal(b.length, entry.bytes); assert.equal(createHash('sha256').update(b).digest('hex'), entry.sha256); total += b.length;
      if (kind === 'ranks') { assert(entry.url.startsWith('https://static.developer.riotgames.com/docs/lol/ranked-emblems-latest.zip#')); assert.equal(b.readUInt32BE(16),1000); assert.equal(b.readUInt32BE(20),1000); }
      else {
        assert.equal(entry.url, `https://ddragon.leagueoflegends.com/cdn/img/champion/splash/${catalog.champions[id].full.replace(/\.png$/, '')}_0.jpg`); assert.equal(b.readUInt16BE(0),0xffd8);
        let found = false;
        for (let at = 2; at + 9 < b.length;) {
          assert.equal(b[at++],0xff); while(b[at]===0xff) at++;
          const marker=b[at++]; if(marker===0xda||marker===0xd9) break;
          const size=b.readUInt16BE(at);
          if([0xc0,0xc1,0xc2].includes(marker)) { assert(b.readUInt16BE(at+5)>=1000 && b.readUInt16BE(at+3)>=600, 'banner source is not HD landscape art'); found=true;break; }
          at+=size;
        }
        assert(found,'JPEG dimensions unavailable');
      }
    }
  }
  assert(total < 50*1024*1024, 'UI art bundle exceeds 50 MiB');
});

test('analysis rune trees and minimap are local original official images with a bounded budget',async()=>{
 const root=new URL('../frontend/src/assets/game/analysis/',import.meta.url);
 const manifest=JSON.parse(await readFile(new URL('manifest.json',root)));
 const catalog=JSON.parse(await readFile(new URL('../catalog.json',root)));
 const styles=JSON.parse(await readFile(new URL('runes.json',root)));
 assert.equal(manifest.version,catalog.version);
 assert.equal(manifest.source,`https://ddragon.leagueoflegends.com/cdn/${catalog.version}/data/zh_CN/runesReforged.json`);
 const ids=styles.flatMap(style=>[style.id,...style.slots.flatMap(slot=>slot.runes.map(r=>r.id))]).map(String);
 assert.deepEqual(Object.keys(manifest.images).sort(),[...ids,'map11'].sort());let bytes=0;
 for(const [id,entry] of Object.entries(manifest.images)){
  const image=await readFile(new URL(`${id}.png`,root));assert.equal(image.length,entry.bytes);assert.equal(createHash('sha256').update(image).digest('hex'),entry.sha256);assert.equal(image.subarray(0,8).toString('hex'),'89504e470d0a1a0a');assert(entry.url.startsWith('https://ddragon.leagueoflegends.com/cdn/'));bytes+=image.length;
 }
 assert(bytes<3*1024*1024,'analysis assets exceed 3MiB');
});

test('stat shard icons preserve official source bytes', async () => {
 const root = new URL('../frontend/src/assets/game/shards/', import.meta.url);
 const manifest = JSON.parse(await readFile(new URL('manifest.json', root)));
 assert.equal(Object.keys(manifest).length, 9);
 for (const [id, source] of Object.entries(manifest)) {
  assert(source.url.startsWith('https://ddragon.leagueoflegends.com/cdn/img/perk-images/StatMods/'));
  const bytes = await readFile(new URL(`${id}.png`, root));
  assert.equal(bytes.length, source.bytes);
  assert.equal(createHash('sha256').update(bytes).digest('hex'), source.sha256);
 }
});

test('game catalogs agree on patch, rune names and sprite bounds', async () => {
  const root = new URL('../frontend/src/assets/game/', import.meta.url);
  const load = async path => JSON.parse(await readFile(new URL(path, root), 'utf8'));
  const catalog = await load('catalog.json');
  const runes = await load('rune-names.json');
  const live = await load('../../../../internal/livegame/items.json');
  assert.equal(live.version, catalog.version);
  assert.equal(runes.version, catalog.version);
  for (const tree of await load('analysis/runes.json')) {
    for (const rune of [tree, ...tree.slots.flatMap(slot => slot.runes)]) {
      assert.equal(runes.names[rune.id], rune.name);
    }
  }
  for (const group of ['items', 'champions', 'spells']) {
    for (const [id, entry] of Object.entries(catalog[group])) {
      const sheet = catalog.sheets[entry.sprite];
      const {x, y, w, h} = entry;
      assert(sheet && x >= 0 && y >= 0 && w > 0 && h > 0 &&
        x + w <= sheet.width && y + h <= sheet.height, group + '/' + id);
    }
  }
});

test('raw differences retain mechanism text, additions, removals and stats', () => {
  assert.deepEqual(catalogChanges('zh_CN/item',
    {6662:{description:'15'},2:{},3:{total:100}}, {6662:{description:'20'},4:{},3:{total:100}}),
    {6662:['description'],2:['removed'],4:['added']});
  assert.deepEqual(catalogChanges('en_US/champion',
    {A:{version:'old'},B:{stats:{hp:1}}}, {A:{version:'new'},B:{stats:{hp:2}}}),
    {B:['stats']});
});

test('image downloads recover transient errors only and stop after three attempts', async () => {
  const { download } = await import('./game-image-fetch.mjs');
  const waits = [], signals = new Set();
  const wait = async ms => { waits.push(ms); };
  const data = await download('test', 2, async (_, {signal}) => {
    signals.add(signal);
    if (signals.size === 1) throw new DOMException('timeout', 'TimeoutError');
    if (signals.size === 2) return new Response(null, {status:503});
    return new Response('ok');
  }, wait);
  assert.deepEqual(waits, [1000, 2000]);
  assert.equal(data.toString(), 'ok');
  for (const [status, expected] of [[503,3],[404,1],[200,1]]) {
    let calls = 0;
    await assert.rejects(download('test', 1, async () => {
      calls++;
      return new Response('too large', {status});
    }, wait), /Download failed|size limit/);
    assert.equal(calls, expected);
  }
});

// Offline only. Run after npm --prefix frontend run build:electron.
import { createRequire } from 'node:module';
import { readFile, writeFile, mkdir } from 'node:fs/promises';
import { resolve, sep } from 'node:path';
import { fileURLToPath } from 'node:url';
import assert from 'node:assert/strict';

const root = fileURLToPath(new URL('../../', import.meta.url));
const { chromium } = createRequire(resolve(root, 'frontend/package.json'))('playwright');
const dist = resolve(root, 'frontend/dist-electron');
const assets = resolve(root, 'frontend/src/assets/game');
const out = resolve(root, 'artifacts/design/hud-review');
await mkdir(out, { recursive: true });
const catalog = JSON.parse(await readFile(resolve(assets, 'catalog.json')));
const players = [
  [86,'山间听雨',12,3.1], [64,'青空',13,4.7], [103,'云上拾星',11,4.2],
  [222,'晴日放映室',14,5.3], [412,'北岛晚风',9,3.8],
  [122,'暮色旅人',9,2.6], [104,'沿岸灯塔',11,3.2], [238,'长夜行',13,4.8],
  [145,'星期天的海',10,3.7], [89,'半夏',8,2.9],
];
const data = await Promise.all(players.map(async ([id, name, wins, kda]) => ({
  id, name, wins, kda, hero: catalog.champions[id].title,
  image: 'data:image/jpeg;base64,' + (await readFile(resolve(assets, 'portraits/'+id+'.jpg'))).toString('base64'),
})));
function frame(queueId) {
  const participants = data.map(({id,name,wins,kda},i) => {
    const stats = {games:20, outcomeGames:20, wins, losses:20-wins, winRate:5*wins, kda, kdaGames:20};
    return {key:'seat'+i, team:i<5?'ally':'enemy', displayName:name, championId:id,
      identityState:'known', privacyState:'unknown', historyState:'ready', stats, history:[],
      scout:{state:'ready',complete:true,complete12:true,complete30:true,read:20,season:{name:'2026'},
        champions:[{championId:id,games:20,queues:[{queueId,stats}]}],
        queues:[{queueId,month:stats,positions:queueId===420?[{position:['TOP','JUNGLE','MIDDLE','BOTTOM','UTILITY'][i%5],games:20}]:[]}]}
    };
  });
  return {connected:true,gameId:42,connectionId:3,generation:2,phase:'InProgress',stage:'in-game',queueId,
    scoutQueue:queueId,participants,knownCount:10,readyCount:10,selfKey:'seat2',updatedAt:'2026-12-13T00:00:00Z'};
}
const browser = await chromium.launch({executablePath:process.env.CHROMIUM_PATH});
async function capture(queue) {
  const page = await browser.newPage({viewport:{width:960,height:640}});
  const errors = [];
  page.on('pageerror', error => errors.push(error.message));
  await page.route('**/*', async route => {
    const url = new URL(route.request().url());
    const file = resolve(dist, '.'+decodeURIComponent(url.pathname));
    if (url.origin !== 'http://localhost:43211' || !file.startsWith(dist+sep)) return route.abort();
    await route.fulfill({path:file});
  });
  await page.addInitScript(snapshot => {
    const listeners = new Set();
    const results = {Snapshot:snapshot, OverlayStatus:{revision:2,mode:'hold',visible:true,holdKey:'Backquote'},
      Info:{version:'review',guidesEnabled:false},GuideStatus:{revision:0,status:'idle',query:{}},AuxiliaryReady:null};
    window.leaguepingo = {
      subscribe(fn){listeners.add(fn);return ()=>listeners.delete(fn);},
      call:async key=>({ok:true,value:results[key]}),control:async()=>false,cancel:()=>{},
    };
    window.reviewFrame = () => {
      for (const listener of listeners) listener({name:"leaguepingo:sleep",data:false});
      for (const listener of listeners) listener({name:'leaguepingo:live',data:{
        status:'active',seq:1,capturedAtMs:Date.now(),gameTimeSec:800,gameId:42,connectionId:3,
        queueId:snapshot.queueId,modeKind:snapshot.queueId===420?'rift':'hextech_aram',
        playerGold:750,rulesStatus:'unverified',timers:[],buildAdvice:{status:'ready',reference:false,
          suggestions:[{itemId:3089,name:'灭世者的死亡之帽',remainingGold:1100,ownedCredit:2500}]}
      }});
    };
  },frame(queue));
  await page.goto('http://localhost:43211/hud.html?view=companion');
  await page.waitForFunction(()=>document.querySelectorAll('.overlay-player').length===10,null,{timeout:5000});
  await page.evaluate(()=>window.reviewFrame());
  await page.locator('.live-bar').waitFor({timeout:2000});
  assert.deepEqual(errors,[]);
  const shot = await page.screenshot();
  await page.close();
  return 'data:image/png;base64,'+shot.toString('base64');
}
try {
  const shots = [await capture(420),await capture(2400)];
  const template = await readFile(new URL('24-hud-review.html',import.meta.url),'utf8');
  const html = template.replace('/*FIXTURE*/null',()=>JSON.stringify({data,shots}));
  const file = resolve(out,'review.html');
  await writeFile(file,html);
  const page = await browser.newPage();
  const errors = [];
  page.on('pageerror', error => errors.push(error.message));
  page.on('request', request => { if (/^https?:/.test(request.url())) errors.push('external request'); });
  await page.setContent(html);
  for (const width of [1200, 960, 400]) {
    await page.setViewportSize({width,height:900});
    for (const mode of [0,1]) {
      await page.selectOption('select',{index:mode});
      for (const [index,key] of ['A','B','C'].entries()) {
        await page.locator('button').nth(index).click();
        const view=page.locator('#view');
        assert.equal(await view.locator('img').count(),index ? 10 : 1);
        if (index) {
          assert.equal(await view.locator('.mine').count(),1);
          assert.equal(await view.locator('.role').filter({hasText:/路|打野|辅助/}).count(),mode||index===2 ? 0 : 5);
          for (const p of data) {
            const row = view.locator('.row,.tile').filter({hasText:p.name});
            const labels = await row.locator('.num').allTextContents();
            const expected = [p.kda.toFixed(2)+'KDA',p.wins*5+'%胜率'];
            assert.deepEqual(labels,expected);
          }
          if(index===2) assert.ok(await view.locator('.tile .stat').evaluateAll(stats=>
            stats.every(s=>s.firstChild.getBoundingClientRect().left < s.lastChild.getBoundingClientRect().left)));
        }
        if (mode) assert.doesNotMatch(await view.innerText(),/中路|灭世者/);
        await view.evaluate(async root=>Promise.all([...root.querySelectorAll('img')].map(i=>i.decode())));
        assert.ok(await page.evaluate(()=>document.documentElement.scrollWidth <= innerWidth));
        assert.ok(await view.evaluate(root=>[...root.querySelectorAll('.row,.tile,.num')].every(el=>
          el.scrollHeight <= el.clientHeight+1 && el.scrollWidth <= el.clientWidth+1)));
        if(width===1200) await view.screenshot({path:resolve(out,key+'-'+mode+'.png')});
      }
    }
  }
  for (const key of ['a','b','c']) {
    await page.keyboard.press(key);
    assert.equal(await page.locator('[aria-pressed=true]').getAttribute('data-id'),String(key.charCodeAt(0)-97));
  }
  assert.deepEqual(errors,[]);
  console.log('18 review cases passed',file);
} finally {
  await browser.close();
}

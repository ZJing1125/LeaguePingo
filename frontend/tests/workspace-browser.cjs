const {checkLayouts}=require('./ui-artifacts.cjs');
const assert = require('node:assert/strict');

const roster = JSON.parse(require('node:child_process').execFileSync('go', ['run', './frontend/tests/testdata/roster.go'], {
  cwd: require('node:path').resolve(__dirname, '../..'), encoding: 'utf8',
}));
const reviewDetail = JSON.parse(require('node:child_process').execFileSync('go', ['run', './frontend/tests/testdata/review.go'], {
  cwd: require('node:path').resolve(__dirname, '../..'), encoding: 'utf8',
}));
const roles = ['上路', '打野', '中路', '下路', '辅助'];

module.exports = async function workspace(page, desktop, snapshot, overlay) {
  const emit = (event,data) => page.evaluate(([event,data])=>window.testEmit('leaguepingo:'+event,data),[event,data]);
  const players = roster.map((p,index)=>({
    ...p,
    key:'slot'+index,connectionId:3,displayName:index===5?'SECRET_ENEMY':index===1?'SECRET_ALLY':'模拟玩家 '+index,
    cellId:index,identityState:index===1?'unavailable':'known',privacyState:'unknown',
    historyState:'pending',history:[],stats:{},
  }));
  let generation=2;
  const draft={...snapshot,connected:true,connectionId:3,gameId:42,queueId:420,scoutQueue:420,selfKey:'slot2',
    phase:'ChampSelect',stage:'preparing',participants:players,draftBans:[103,55],draftPhase:'ban'};
  const push=(values={})=>emit('snapshot',{...draft,...values,generation:++generation});
  const shotPrefix=process.env.WORKSPACE_SCREENSHOT?process.env.WORKSPACE_SCREENSHOT.replace(/\.png$/i,''):'';
  const swap=async()=>{
    const selected=players.map(p=>p.key==='slot2'?{...p,championId:99,championState:'selected'}:p);
    await push({draftPhase:'lock',draftBans:[],participants:selected});
    const query={mode:'ranked',champion:99,position:'mid',opponent:0,patch:'synthetic'};
    const base={query,builds:[{label:'核心装备',options:[{ids:[3089,3157],games:15}]}],skills:[],runes:[],tips:[]};
    await emit('guide',{revision:103,scope:'3:slot2:42',query,base,status:'ready'});
    const icons=page.locator(desktop?'.match-stage .build .game-icon':'.draft .items .game-icon');
    assert.equal(await icons.count(),2);
    if(shotPrefix && desktop){
      await page.setViewportSize({width:1280,height:800});
      await page.evaluate(()=>document.documentElement.setAttribute('data-theme','dark'));
      await page.evaluate(()=>Promise.all([...document.querySelectorAll('.match-stage img')].map(i=>i.decode())));
      await page.screenshot({path:shotPrefix+'-stage.png'});
    }
    await push({draftPhase:'pick',draftBans:[],participants:players});
    assert.equal(await icons.count(),0);
  };
  if (desktop) {
    const stage=page.locator('.match-stage');
    await stage.waitFor({timeout:3000});
    await page.locator('.sessions>button').nth(4).click();
    await page.locator('.hextech-workspace').waitFor({timeout:2000});
    await page.locator('.scope-tabs button').nth(2).click();
    await checkLayouts(page,'.hextech-workspace','.hextech-body,.catalog-grid,.scope-tabs');
    await page.locator('.sessions>button').nth(1).click();
    await page.locator('.sessions>button').nth(3).click();
    await push();
    await stage.waitFor({timeout:3000});
    assert.doesNotMatch(await stage.innerText(),/SECRET_/);
    assert.equal(await stage.getAttribute('data-stage'),'lobby');
    assert.equal(await stage.locator('.stage-rail li').count(),3);
    assert.equal(await stage.locator('.stage-delegated').count(),0);
    await page.keyboard.press('Control+k');
    assert.equal(await page.locator('.inline-search').count(),0);
    await page.locator('.search-action').click();
    await page.locator('.inline-search input').waitFor({timeout:2000});
    await page.keyboard.press('Escape');
    assert.equal(await page.locator('.inline-search').count(),0);
    await page.locator('.auto-dock').click();
    assert.ok(await page.locator('.auto-popover').isVisible());
    await page.locator('.auto-dock').click();
    assert.equal(await page.locator('.auto-popover').count(),0);
    for (const [width,height,expected] of [[1280,800,218],[1081,720,218],[1080,720,62],[880,620,62]]) {
      await page.setViewportSize({width,height});
      assert.equal((await page.locator('.sessions').boundingBox()).width,expected);
      assert.ok((await stage.boundingBox()).height>400);
      const dock = page.locator('.auto-dock');
      await dock.click();
      await page.locator('.auto-manage').click({trial:true,timeout:2000});
      await dock.press('Escape');
      assert.equal(await dock.getAttribute('aria-expanded'),'false');
      assert.ok(await dock.evaluate(el=>el===document.activeElement));
      if(shotPrefix)await page.screenshot({path:shotPrefix+'-'+width+'.png'});
    }
    await page.locator('.auto-dock').click();
    await page.setViewportSize({width:1081,height:720});
    await page.locator('.auto-manage').click({trial:true,timeout:2000});
    await page.locator('.rail-toggle').click();
    await page.locator('.auto-dock').click();
    await page.locator('#assist-tab-overlay').waitFor({timeout:2000});
    await page.locator('.rail-toggle').click();
    await page.locator('.sessions>button').nth(1).click();
    await page.setViewportSize({width:880,height:620});
    let previous;
    for(const [phase,expected] of [['GameStart','lobby'],['InProgress','live'],['EndOfGame','review'],['Lobby','lobby']]) {
      const reviewPayload = phase === 'EndOfGame' ? {
        connectionId:3,gameId:42,region:'HN1',selfKey:'slot2',queueId:420,scoutQueue:420,capturedAt:'2026-12-17T00:00:00Z',state:'ready',
        participants:players,
        result:reviewDetail,
        liveJudgments:{allyPushChampions:[103],allySurpriseChampions:[103]},
      } : null;
      if (reviewPayload) {
        // Live evidence precedes settlement and survives a missing result.
        for (const state of ['waiting','unavailable']) {
          await push({phase,stage:'in-game',review:{...reviewPayload,state,result:undefined}});
          assert.equal(await stage.getAttribute('data-stage'),'review');
          assert.match(await stage.locator('.teams').innerText(),/黑马候选/);
        }
      }
      await push({phase,stage:phase==='Lobby'?'party':'in-game',review:reviewPayload});
      assert.equal(await stage.getAttribute('data-stage'),expected);
      if (phase === 'InProgress') {
        const frame={connectionId:3,gameId:42,queueId:420,gameTimeSec:361,status:'active',modeKind:'rift',capturedAtMs:Date.now(),
          playerGold:750,buildAdvice:{status:'ready',reference:false,suggestions:[{itemId:3089,name:'灭世者的死亡之帽',remainingGold:1100,ownedCredit:2500}]}};
        const gap={known:true,comparable:true,start:-2,end:1};
        const focus={generation:1,start:241,end:361,push:{start:14,end:140,continuing:'103',routes:[{championId:103,structures:1,objectives:1},{championId:222,structures:0,objectives:2}]},expiresAtMs:frame.capturedAtMs+4000,role:'adc',feedback:'clean',
          allies:'push:103sb,222',evidence:{levels:{...gap,movement:'overtook'},kills:{...gap,start:-5,end:-1,movement:'closing'},
          spread:{known:true,allies:4,opponents:2},resource:'BaronKill',resourceSide:'opponents',resourceAt:335,
          structure:'TurretKilled',structureAt:347}};
        await emit('live',{...frame,seq:1,buildAdvice:{...frame.buildAdvice,pivot:{
          itemId:3157,name:'中娅沙漏',remainingGold:2050,context:'敌方核心新成装 · 补护甲保输出 · 沿用无用大棒，少抵 1200 · 合成多花 950'}},focus:{...focus,
          opponents:'push:238',spikes:'238:3031',impact:'103,238',situation:{phase:'early',state:'lead',meta:'allies',patchPairs:2,priorPatch:'16.24'},
          progress:{start:0,end:240,opponents:'238,7'},
          push:{...focus.push,routes:[{...focus.push.routes[0],afterEpic:1},focus.push.routes[1],{championId:238,structures:2,objectives:0}]},
          signals:{gearKnown:true,allyDelta:2,enemyDelta:1,allyRisk:0,enemyRisk:238}}});
        assert.match(await stage.locator('.build').innerText(),/灭世者的死亡之帽.*还差 350 金/s);
        assert.match(await stage.locator('.build').innerText(),/中娅沙漏.*还差 1300 金.*沿用无用大棒.*多花 950/s);
        const panel=stage.locator('.ranked-evidence');
        assert.equal(await panel.locator('dl>div').count(),6);
        assert.equal(await panel.locator('.camps .game-icon').count(),3);
        assert.ok(await panel.evaluate(e=>e.open));
        assert.match(await panel.innerText(),/黑马候选/);
        assert.match(await panel.innerText(),/劫\s*新出无尽之刃/);
        assert.match(await panel.innerText(),/2 名实证核心/);
        assert.match(await panel.innerText(),/成装净变化/);
        assert.match(await panel.innerText(),/基准 16\.24 · 对照 2 路 · 我方略优/);
        assert.match(await panel.innerText(),/连续参战突出.*阿狸/);
        assert.match(await panel.innerText(),/连续两段参与拿资源后推进/);
        assert.match(await panel.innerText(),/本段多次阵亡/);
        assert.deepEqual(await panel.locator('.conversion').allTextContents(),['拿资源后推进 ×1 · 史诗资源 ×1','史诗资源 ×2','建筑 ×2']);
        assert.doesNotMatch(await panel.innerText(),/转化次数领先/);
        assert.match(await panel.innerText(),/团战转化.*0?0:14.*0?2:20/);
        assert.equal(await panel.getByText('连续入选',{exact:true}).count(),1);
        assert.match(await panel.innerText(),/敌方 · 大龙/);
        assert.match(await panel.innerText(),/归属未知 · 防御塔/);
        assert.match(await panel.innerText(),/我方反超/);
        assert.match(await panel.innerText(),/正在追回/);
        assert.match(await panel.innerText(),/我方 4 人 · 敌方 2 人/);
        assert.match(await panel.innerText(),/-2 至 \+1/);
        assert.ok(await panel.evaluate(e=>e.scrollWidth<=e.clientWidth));
        await emit('live',{...frame,seq:2,focus:{...focus,role:'jungle',feedback:'objectiveClean',
          situation:{phase:'early',state:'lead',meta:'opponents',patchPairs:3,priorPatch:'16.24',shortfalls:'scaling'},
          evidence:{...focus.evidence,resourceSide:'self'}}});
        assert.doesNotMatch(await stage.locator('.build').innerText(),/中娅沙漏/);
        assert.match(await panel.innerText(),/韩服翡翠\+ 单双排为主 · 基准 16\.24 · 对照 3 路 · 敌方略优/);
        assert.match(await panel.innerText(),/版本分路参考/);
        assert.match(await panel.innerText(),/阵容发力期（定性）/);
        assert.doesNotMatch(await panel.innerText(),/新出无尽之刃|成装净变化|本段多次阵亡|拿资源后推进|连续参战突出|韩服同阶段|缺少版本依据/);
        assert.deepEqual(await panel.locator('.conversion').allTextContents(),['建筑 ×1 · 史诗资源 ×1','史诗资源 ×2']);
        assert.match(await panel.innerText(),/打野.*拿下史诗野怪，保持零阵亡/);
        assert.match(await panel.innerText(),/本人 · 大龙/);
        assert.ok(await panel.evaluate(e=>e.scrollWidth<=e.clientWidth));
        await checkLayouts(page,'.ranked-evidence','.camp-row,dl');
        await emit('live',{...frame,seq:3,focus:{...focus,allies:undefined,push:undefined,evidence:{levels:gap,kills:gap}}});
        assert.ok(await panel.evaluate(e=>e.open));
        assert.doesNotMatch(await panel.innerText(),/打野|拿下史诗野怪|黑马候选|大龙|连续入选|团战转化|史诗资源 ×|正在追回|我方反超|我方 4 人/);
        await emit('live',{...frame,seq:4});
        assert.equal(await panel.count(),0);
        await push({phase,stage:'in-game',queueId:2400});
        await emit('live',{...frame,seq:5,queueId:2400,modeKind:'hextech_aram',capturedAtMs:Date.now(),mayhem:JSON.stringify({hero:84,region:'global',top:[1056,1112,1329].map(id=>({id,name:'终极不可阻挡'})),enemy:136,item:3089,streak:12,kills:[20,10]})});
        await page.locator('.mayhem-brief').waitFor({timeout:2000});
        await checkLayouts(page,'.mayhem-brief','.choices span,.choices b,.threat span');
        await page.setViewportSize({width:880,height:680});
        const query={mode:'aram-mayhem',champion:players[2].championId,position:'mid'};
        const augments=[{id:1329,name:'史上最大雪球',rarity:8,tier:2,description:'长描述'.repeat(100)}];
        const cards={revision:106,scope:'3:slot2:42',query,status:'ready',base:{query,augments,builds:[],skills:[],runes:[]}};
        await page.evaluate(s=>window.testCards=s,cards);
        await emit('guide',cards);
        const tools=page.locator('.compare-tools');
        await tools.locator('summary').click({timeout:2500});
        await tools.locator('input[type=search]').fill('xq');
        await tools.locator('.augment-row input').first().check();
        const confirm=tools.locator('.confirm');
        await confirm.waitFor({timeout:2500});
        assert.ok(await confirm.evaluate(el=>{const b=el.getBoundingClientRect();return document.elementFromPoint(b.x+b.width/2,b.y+b.height/2)===el}));
        await confirm.click();
        await tools.locator('.recorded button').waitFor({timeout:2500});
        assert.equal(await tools.locator('.compare-augment').count(),0);
        const offline={...cards,revision:110,status:'failed',base:null,picked:[1329]};
        await page.evaluate(s=>window.testCards=s,offline);
        await emit('guide',offline);
        assert.match(await tools.innerText(),/本地图鉴/);
        assert.doesNotMatch(await tools.innerText(),/OP.GG|全球参考/);
        await tools.locator('.recorded button').click();
        await tools.locator('input[type=search]').fill('ylbd');
        await tools.locator('.record').click();
        await tools.locator('.recorded button').filter({hasText:'屹立不倒'}).waitFor({timeout:2500});
        assert.match(await tools.locator('.recorded').innerText(),/屹立不倒/);
        await emit('guide',{...offline,revision:120,query:{...query,champion:999999}});
        assert.equal(await tools.count(),0);
      }
      if (phase === 'EndOfGame') {
        previous=reviewPayload;
        const revText = await stage.locator('.review-summary').innerText();
        assert.match(revText,/胜利/);
        assert.match(revText,/8 \/ 4 \/ 11/);
        assert.match(revText,/伤害占比 31%/);
        assert.match(revText,/参团 79%/);
        assert.doesNotMatch(revText,/\d{3,}%/);
        assert.match(revText,/小龙 2 · 大龙 1 · 防御塔 7/);
        assert.match(await stage.locator('.teams').innerText(),/黑马候选/);
        assert.equal(await stage.locator('.team-compare-grid .cmp-cell').count(), 6);
        assert.ok((await stage.locator('.review-highlights li').count()) >= 1);
        await page.evaluate(() => {
          const orig = window.leaguepingo.call;
          window.leaguepingo.call = (method, ...args) => method === 'MatchTimeline'
            ? Promise.resolve({ ok: true, value: {
                connectionId: 3, gameId: 42, partial: false, fetchedAt: '2026-12-17T00:32:18Z',
                frames: [
                  { timestamp: 0, players: [1,2,3,4,5,6,7,8,9,10].map(id => ({ participantId: id, gold: 500 })) },
                  { timestamp: 600000, players: [1,2,3,4,5,6,7,8,9,10].map(id => ({ participantId: id, gold: id <= 5 ? 2500 : 2240 })) },
                  { timestamp: 1200000, players: [1,2,3,4,5,6,7,8,9,10].map(id => ({ participantId: id, gold: id <= 5 ? 4420 : 4000 })) },
                ],
                events: [
                  { timestamp: 600000, type: 'ELITE_MONSTER_KILL', participantId: 0, killerId: 3, victimId: 0, teamId: 100, itemId: 0, beforeId: 0, afterId: 0, skillSlot: 0, monster: 'DRAGON', building: '' },
                ],
              } })
            : orig(method, ...args);
        });
        await stage.locator('.load-curve').click();
        await stage.locator('.gold-curve svg polyline').waitFor({ timeout: 2000 });
        assert.match(await stage.locator('.gold-curve').innerText(), /\+2,100/);
        assert.match(await stage.locator('.gold-curve').innerText(), /不直接等同于胜负原因/);
        await stage.locator('.milestone-chip').first().click();
        assert.match(await stage.locator('.curve-head b').innerText(), /10:00 · \+1,300/);
      }
    }
    const reviewButton=page.locator('.open-review');
    assert.equal(await reviewButton.count(),0);
    await push({phase:'Lobby',gameId:0,review:{...previous,result:null,state:'unavailable'}});
    await reviewButton.click({timeout:2000});
    assert.ok(await page.locator('.review-room .review-status button').isEnabled());
    await page.evaluate(() => {
      const orig=window.leaguepingo.call;
      window.leaguepingo.call=(method,...args)=>method==='RefreshReview'
        ? new Promise(resolve=>{window.finishRefresh=resolve;}) : orig(method,...args);
    });
    await page.locator('.review-room .review-status button').click();
    await page.waitForFunction(()=>!!window.finishRefresh);
    await page.locator('.review-back').click();
    await push({phase:'Lobby',gameId:0,review:{...previous,state:'waiting',result:null}});
    await reviewButton.click();
    assert.ok(await page.locator('.review-room .review-status button').isDisabled());
    const status=page.locator('.review-status');
    const waiting=await status.locator('span').innerText();
    await push({phase:'Lobby',gameId:0,review:{...previous,state:'partial',result:{...previous.result,partial:true}}});
    const partial=await status.locator('span').innerText();
    assert.notEqual(partial,waiting);
    assert.ok(await status.locator('button').isEnabled());
    await page.locator('.review-scope-switch button').nth(1).click();
    assert.ok(await page.locator('.review-room .review-result').isHidden());
    await page.locator('.review-scope-switch button').first().click();
    await push({phase:'Lobby',gameId:0,review:previous});
    assert.notEqual(await status.locator('span').innerText(),partial);
    await push({phase:'Lobby',gameId:0,review:{...previous,connectionId:2}});
    assert.equal(await page.locator('.review-back,.open-review').count(),0);
    await push({phase:'Lobby',gameId:0,review:previous});
    await reviewButton.click();
    await push({phase:'Lobby',gameId:0,selfKey:'other',review:previous});
    assert.equal(await page.locator('.review-back,.open-review').count(),0);
    await page.evaluate(value=>window.finishRefresh({ok:true,value}),{...draft,generation:999,phase:'EndOfGame',review:previous});
    assert.equal(await page.locator('.open-review').count(),0);
    await push({phase:'InProgress',gameId:43,review:previous});
    assert.equal(await reviewButton.count(),0);
    await push({phase:'Lobby',gameId:0,review:null});
    await page.locator('.sessions>button').nth(3).click();
    await page.locator('#assist-tab-overlay').click();
    const save=page.locator('.assist-form .automation-actions .primary');
    const key='leaguepingo.coaching.prefs.v1';
    const other=await page.context().newPage();
    await other.route('**/*',route=>route.fulfill({contentType:'text/html',body:'<body></body>'}));
    await other.goto(new URL('/settings-peer',page.url()).href);
    await other.evaluate(k=>localStorage.setItem(k,'01'),key);
    await page.waitForFunction(()=>!document.querySelector('.assist-form article:last-of-type .automation-rows input').checked);
    await page.locator('.caption-preferences input').nth(1).uncheck();
    await save.click();
    assert.equal(await page.evaluate(()=>localStorage.getItem('leaguepingo.caption.rows.v1')),'10');
    assert.ok(await save.isDisabled());
    assert.equal(await other.evaluate(k=>localStorage.getItem(k),key),'01');
    await other.close();
    await page.locator('.sessions>button').nth(1).click();

    // A result started in lobby must not navigate away from the new draft.
    await page.evaluate(()=>{
      const original=window.leaguepingo.call;
      window.leaguepingo.call=(method,...args)=>method==='Lookup'
        ?new Promise(resolve=>{window.finishLookup=value=>resolve({ok:true,value});})
        :original(method,...args);
    });
    await page.locator('.search-action').click();
    const input=page.locator('.inline-search input');
    await input.fill('模拟玩家#1234');
    await input.press('Enter');
    await page.waitForFunction(()=>!!window.finishLookup,null,{timeout:3000});
    await push();
    await page.evaluate(p=>window.finishLookup(p),{...players[0],key:'lookup',historyState:'ready'});
    await page.setViewportSize({width:1280,height:800});
    const tab=page.locator('.sessions section button').first();
    await tab.waitFor({timeout:3000});
    assert.ok(await stage.isVisible());
    await tab.click();
    await page.getByRole('button',{name:'固定查询',exact:true}).click();
    await push({phase:'Lobby',stage:'party'});
    await push();
    assert.ok(await page.locator('.query-context').isVisible());
    await page.locator('.query-context .return-stage').click();
    assert.ok(await stage.isVisible());
    await tab.click();
    await page.getByRole('button',{name:'取消固定',exact:true}).click();
    await push({phase:'Lobby',stage:'party'});
    await push();
    assert.ok(await stage.isVisible());

    // R4.02: back-stack via Alt+Left (ignored while typing in input) and mouse side button (button 3).
    await page.locator('.sessions>button').first().click(); // home
    await tab.click(); // home -> lookup player
    assert.ok(await page.locator('.query-context').isVisible());
    await page.locator('.search-action').click();
    await page.locator('.inline-search input').focus();
    await page.keyboard.press('Alt+ArrowLeft');
    assert.ok(await page.locator('.query-context').isVisible(), 'Alt+Left inside search input must not navigate back');
    await page.locator('.query-context').click();
    await page.keyboard.press('Alt+ArrowLeft');
    assert.ok(await page.locator('.query-context').isHidden(), 'Alt+Left must pop back stack to home');
    await tab.click();
    assert.ok(await page.locator('.query-context').isVisible());
    await page.evaluate(() => window.dispatchEvent(new MouseEvent('mouseup', { button: 3, bubbles: true, cancelable: true })));
    assert.ok(await page.locator('.query-context').isHidden(), 'mouse side button 3 must pop back stack to home');
    // Use only the player's current snapshot until a match is explicitly opened.
    const detail=require('./analysis-fixture.cjs').makeDetail(70001);
    detail.connectionId=3;detail.mapId=12;
    for(const p of detail.players) Object.assign(p.summary,{queueId:2400,mapId:12,augmentIds:[3049,1353]});
    const game=detail.players[0].summary;
    const history=[game,{...game,gameId:70002,championId:99,augmentIds:[1041,999999],win:null}];
    await page.evaluate(result=>{
      const call=window.leaguepingo.call;
      window.hexReads=[];
      window.leaguepingo.call=(method,...args)=>{
        if(method!=='RecordUIResponse') window.hexReads.push(method);
        return method==='MatchDetail'?Promise.resolve({ok:true,value:result}):call(method,...args);
      };
    },detail);
    await push({stage:'party',phase:'Lobby',gameId:0,participants:[{...players[2],historyState:'ready',history}]});
    const query={mode:'aram-mayhem',champion:game.championId};
    await emit('guide',{revision:9999,status:'ready',query,base:{query,augments:[{id:3049,name:'装甲冲击',description:'测试效果',tier:1,rarity:1}]}});
    await page.locator('.sessions button[title="海克斯大乱斗"]').click();
    const hex=page.locator('.hextech-workspace');
    await hex.locator('.combo-card').nth(1).waitFor({timeout:3000});
    assert.equal(await hex.locator('.cooccur-row .sprite').count(),3);
    assert.equal(await hex.locator('.aug-stat-card .augment-icon:not(.sprite)').innerText(),'?');
    await hex.locator('.aug-stat-card:has([title="装甲冲击"])').click();
    assert.equal(await hex.locator('.combo-card').count(),1);
    await hex.getByRole('tab').nth(2).click();
    assert(await hex.locator('.catalog-chip .sprite').count()>0);
    await hex.locator('.hero-chip').filter({hasText:'光辉女郎'}).click();
    assert.equal(await hex.locator('.catalog-chip.selected').count(),0);
    assert.equal(await hex.locator('.combo-card .aug-pill .sprite').count(),1);
    await hex.getByRole('tab').nth(1).click();
    assert.equal(await hex.locator('.guide-aug-card').count(),0);
    await hex.locator('.hero-chip').filter({hasText:'蛮族之王'}).click();
    assert.equal(await hex.locator('.guide-aug-card .sprite').count(),1);
    await hex.getByRole('tab').first().click();
    assert.equal(await hex.locator('.aug-stat-card').count(),2);
    await hex.locator('.hero-chip[aria-pressed=true]').click();
    assert.equal(await hex.locator('.combo-card').count(),2);
    assert.deepEqual(await page.evaluate(()=>window.hexReads),[]);
    await hex.locator('.combo-top').first().click();
    await page.locator('.player-drawer .match-scoreboard, .player-drawer tr.target').first().waitFor({timeout:3000});
    assert.deepEqual(await page.evaluate(()=>window.hexReads),['MatchDetail']);
    await push({connected:false,participants:[]});
    await page.locator('.player-drawer').waitFor({state:'detached',timeout:3000});
    return;
  }
  await page.setViewportSize({width:324,height:640});
  await emit('overlay',{...overlay,revision:2,visible:true,mode:'sidebar'});
  await push();
  const panel=page.locator('.draft');
  await panel.waitFor({timeout:3000});
  assert.doesNotMatch(await panel.innerText(),/SECRET_/);
  assert.match(await panel.innerText(),/预选被禁/);
  assert.equal(await panel.locator('article').count(),5);
  assert.deepEqual((await panel.locator('.who span').allTextContents()).map(text=>text.split(' · ')[0]),roles);
  await push({
    draftBans:[103,55,22,21,7,16,17,18,19,20],
    draftAllyBans:[103,55,22,21,7],
    draftEnemyBans:[16,17,18,19,20],
    participants:[
      ...players,
      {key:'enemy-cell-5',team:'enemy',cellId:5,identityState:'unavailable',displayName:'身份暂不可用',championId:238,championState:'selected',position:''},
      {key:'enemy-cell-6',team:'enemy',cellId:6,identityState:'unavailable',displayName:'身份暂不可用',championId:99,championState:'intent',position:''},
    ],
  });
  assert.equal(await panel.locator('.bans .game-icon').count(),10);
  assert.equal(await panel.locator('.ban-group.ally .game-icon').count(),5);
  assert.equal(await panel.locator('.ban-group.enemy .game-icon').count(),5);
  assert.equal(await panel.locator('.enemy-picks .game-icon').count(),players.filter(p=>p.team==='enemy'&&p.championState==='selected'&&(p.championId||0)>0).length+1);
  assert.ok(await panel.locator('header').evaluate(e=>e.scrollWidth<=e.clientWidth));
  const initial=await panel.locator('footer').boundingBox();
  for(const draftPhase of ['hover','pick','lock','last10']) {
    await push({draftPhase,currentRunes:{primaryStyleId:8200,subStyleId:8100,keystoneId:8229},draftBans:[],participants:players.map(p=>p.key==='slot2'?{...p,championId:99}:p)});
    assert.equal(await panel.getAttribute('data-phase'),draftPhase);
    assert.deepEqual(await panel.locator('footer').boundingBox(),initial);
    assert.doesNotMatch(await panel.innerText(),/预选被禁/);
    if(shotPrefix && draftPhase==='lock')await page.screenshot({path:shotPrefix+'-draft.png'});
  }
  assert.match(await panel.innerText(),/手查符文、技能与召唤师技能/);
  assert.equal(await panel.locator('.prep-badge.manual').count(),1);
  const last10Query={mode:'ranked',champion:99,position:'mid',opponent:0,patch:'16.24.1'};
  await emit('guide',{revision:101,scope:'3:slot2:42',query:last10Query,status:'ready',
    base:{query:last10Query,builds:[{label:'核心装备',options:[{ids:[3089,3157],games:80}]}],runes:[8229],runeNames:['奥术彗星'],skills:['E','Q','W'],tips:[]}});
  assert.equal(await panel.locator('.prep-badge.verified').count(),1);
  assert.match(await panel.locator('footer').innerText(),/奥术彗星 · 主 E 副 Q/);
  assert.deepEqual(await panel.locator('footer').boundingBox(),initial);
  const apply=panel.locator('footer .apply-runes');
  assert.equal(await apply.count(),0,'incomplete rune page');
  await emit('guide',{revision:102,scope:'3:slot2:42',query:last10Query,status:'ready',
    base:{query:last10Query,runes:[8229,8226,8210,8237,8444,8451,5008,5008,5001],runeNames:['奥术彗星'],skills:['E','Q','W']}});
  assert.equal(initial.height,76);
  assert.equal(await apply.innerText(),'应用符文');
  const buttonBox=await apply.boundingBox();
  const stress=players.map((p,i)=>({...p,championId:[84,105,99,40,1,51,119,222,236,67][i],championState:i===2?'intent':'selected',
    ...(i===2?{spell1Id:11,spell2Id:4,position:'mid',history:[14,54,12].map(championId=>({championId,queueId:420,position:'mid',duration:1600}))}:{})}));
  for(const height of [540,380]){
    await page.setViewportSize({width:324,height});
    await push({draftPhase:'last10',draftAllyBans:[103,55,22,21,7],draftEnemyBans:[16,17,18,19,20],
      currentRunes:{primaryStyleId:8000,keystoneId:8005},participants:stress});
    assert.equal(await panel.locator('.fill .game-icon').count(),3);
    if(process.env.LAYOUT_SHOTS) await page.screenshot({path:process.env.LAYOUT_SHOTS+"-draft"+height+".png"});
    assert.ok(await panel.evaluate(el=>Math.abs(el.querySelector("footer").getBoundingClientRect().bottom-el.getBoundingClientRect().bottom)<=2));
    assert.equal(await panel.locator('.bans .game-icon').count(),10);
    assert.match(await panel.innerText(),/偏全 AP[\s\S]*符文未匹配[\s\S]*应用符文[\s\S]*非打野带了惩戒/);
    assert.equal((await panel.locator('footer').boundingBox()).height,76);
    assert.equal((await panel.locator('header').boundingBox()).height,44);
    assert.ok(await panel.locator('footer button,.rune-failure,.prep-badge,.foot-title,header').evaluateAll(els=>els.every(e=>e.scrollWidth<=e.clientWidth+1 && e.scrollHeight<=e.clientHeight+1)));
  }
  await page.setViewportSize({width:324,height:640});
  const apTeam=players.map((p,i)=>p.team==='ally'
    ? {...p,championId:[84,105,99,40,0][i],championState:i===3?'intent':'selected'} : p);
  const gap=panel.locator('.composition');
  await push({draftPhase:'last10',draftBans:[],participants:apTeam});
  assert.match(await gap.innerText(),/偏全 AP · 缺前排/);
  assert.match(await gap.getAttribute('title'),/4 名英雄 · 含未锁定预选/);
  assert.ok(await gap.evaluate(e=>e.scrollWidth<=e.clientWidth));
  assert.deepEqual(await panel.locator('footer').boundingBox(),initial);
  assert.deepEqual(await apply.boundingBox(),buttonBox);
  await push({draftPhase:'last10',draftBans:[40],participants:apTeam});
  assert.equal(await gap.count(),0);
  assert.deepEqual(await apply.boundingBox(),buttonBox);
  await apply.click();
  await panel.getByText('客户端符文页已满，请先手动删除一页后重试').waitFor({timeout:3000});
  assert.deepEqual(await panel.locator('footer').boundingBox(),initial);
  assert.ok(await panel.locator('footer').evaluate(e=>e.scrollWidth<=e.clientWidth && e.scrollHeight<=e.clientHeight));
  await apply.click();
  await panel.getByText('已应用符文',{exact:true}).waitFor({timeout:3000});
  assert.deepEqual(await panel.locator('footer').boundingBox(),initial);
  await push({draftPhase:'last10',draftBans:[],participants:players.map(p=>p.key==='slot2'?{...p,championId:3}:p)});
  assert.equal(await apply.count(),0);
  await push({draftPhase:'last10',draftBans:[],participants:players.map(p=>p.key==='slot2'?{...p,championId:99}:p)});
  assert.equal(await apply.innerText(),'应用符文');
  // Late-second role swap withdraws stale mid-lane rune/skill prep back to manual check
  await push({draftPhase:'last10',draftBans:[],participants:players.map(p=>p.key==='slot2'?{...p,championId:99,position:'top'}:p)});
  assert.equal(await panel.locator('.prep-badge.manual').count(),1);
  assert.doesNotMatch(await panel.locator('footer').innerText(),/奥术彗星/);
  assert.deepEqual(await panel.locator('footer').boundingBox(),initial);
  await swap();
  await panel.locator('footer button').first().click();
  await page.waitForSelector('.sidebar-player',{timeout:2000});
  await page.locator('.sidebar-tab').first().click();
  assert.equal(await panel.count(),1);

  // Swiftplay goes straight from the party to the game. The first choice
  // must never survive a different assignment, even with delayed guides.
  const swift={queueId:480,scoutQueue:480,gameId:0,stage:'party',draftBans:[],
    participants:players.filter(p=>p.team==='ally').map(p=>p.key==='slot2'
      ?{...p,championId:99,position:'mid',championState:'intent'}:p)};
  await push({...swift,phase:'Lobby'});
  await emit('guide',{revision:500,scope:'3:slot2:0',query:last10Query,reference:true,status:'ready',
    base:{query:last10Query,builds:[],skills:[],runes:[],tips:[]}});
  await page.locator('.guide-tab').click();
  const guidePanel=page.locator('.guide-panel');
  for(const phase of ['Lobby','Matchmaking','ReadyCheck']) {
    await push({...swift,phase});
    assert.equal(await panel.count(),0);
    assert.match(await guidePanel.innerText({timeout:2000}),/第一预选/);
    assert.equal(await guidePanel.locator('.guide-filters select').count(),0);
  }
  await push({...swift,gameId:48,phase:'GameStart',stage:'in-game',
    participants:swift.participants.map(p=>p.key==='slot2'?{...p,championId:22,position:'adc',championState:'selected'}:p)});
  assert.equal(await panel.count(),0);
  await page.locator('.guide-tab').click();
  assert.doesNotMatch(await guidePanel.innerText({timeout:2000}),/第一预选/);
};

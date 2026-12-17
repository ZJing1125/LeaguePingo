const assert = require('node:assert/strict');

module.exports = async function workspace(page, desktop, snapshot, overlay) {
  const emit = (event,data) => page.evaluate(([event,data])=>window.testEmit('leaguepingo:'+event,data),[event,data]);
  const players = [23,64,103,51,117,81].map((id,index)=>({
    key:'slot'+index,connectionId:3,displayName:index===5?'SECRET_ENEMY':index===1?'SECRET_ALLY':'模拟玩家 '+index,
    team:index===5?'enemy':'ally',cellId:index,identityState:index===1?'unavailable':'known',privacyState:'unknown',
    historyState:'pending',history:[],stats:{},championId:id,championState:index===2?'intent':'selected',
    position:['TOP','JUNGLE','MIDDLE','BOTTOM','UTILITY',''][index],
  }));
  let generation=2;
  const draft={...snapshot,connected:true,connectionId:3,gameId:42,queueId:420,scoutQueue:420,selfKey:'slot2',
    phase:'ChampSelect',stage:'preparing',participants:players,draftBans:[103,55],draftPhase:'ban'};
  const push=(values={})=>emit('snapshot',{...draft,...values,generation:++generation});
  const swap=async()=>{
    const selected=players.map(p=>p.key==='slot2'?{...p,championId:99,championState:'selected'}:p);
    await push({draftPhase:'lock',draftBans:[],participants:selected});
    const query={mode:'ranked',champion:99,position:'mid',opponent:0,patch:'synthetic'};
    const base={query,builds:[{label:'核心装备',options:[{ids:[3089,3157],games:15}]}],skills:[],runes:[],tips:[]};
    await emit('guide',{revision:99,scope:'3:slot2:42',query,base,status:'ready'});
    const icons=page.locator(desktop?'.match-stage .build .game-icon':'.draft .items .game-icon');
    assert.equal(await icons.count(),2);
    if(process.env.WORKSPACE_SCREENSHOT && desktop){
      await page.setViewportSize({width:1280,height:800});
      await page.locator('.theme-select').selectOption('dark');
      await page.evaluate(()=>Promise.all([...document.querySelectorAll('.match-stage img')].map(i=>i.decode())));
      await page.screenshot({path:process.env.WORKSPACE_SCREENSHOT+'-stage.png'});
    }
    await push({draftPhase:'pick',draftBans:[],participants:players});
    assert.equal(await icons.count(),0);
  };
  if (desktop) {
    const stage=page.locator('.match-stage');
    await stage.waitFor({timeout:3000});
    await page.locator('.sessions>button').nth(3).click();
    await push();
    await stage.waitFor({timeout:3000});
    assert.doesNotMatch(await stage.innerText(),/SECRET_/);
    assert.match(await stage.innerText(),/预选被禁/);
    await page.keyboard.press('Control+k');
    await page.locator('dialog[open] input').waitFor({timeout:2000});
    await page.keyboard.press('Escape');
    assert.equal(await page.locator('dialog[open]').count(),0);
    for (const [width,height,expected] of [[1280,800,218],[1081,720,218],[1080,720,62],[880,620,62]]) {
      await page.setViewportSize({width,height});
      assert.equal((await page.locator('.sessions').boundingBox()).width,expected);
      assert.ok((await stage.boundingBox()).height>400);
      if(process.env.WORKSPACE_SCREENSHOT)await page.screenshot({path:process.env.WORKSPACE_SCREENSHOT+'-'+width+'.png'});
    }
    await swap();
    for(const [phase,expected] of [['GameStart','loading'],['InProgress','live'],['EndOfGame','review'],['Lobby','lobby']]) {
      await push({phase,stage:phase==='Lobby'?'party':'in-game'});
      assert.equal(await stage.getAttribute('data-stage'),expected);
    }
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
  const initial=await panel.locator('footer').boundingBox();
  for(const draftPhase of ['hover','pick','lock','last10']) {
    await push({draftPhase,draftBans:[],participants:players.map(p=>p.key==='slot2'?{...p,championId:99}:p)});
    assert.equal(await panel.getAttribute('data-phase'),draftPhase);
    assert.deepEqual(await panel.locator('footer').boundingBox(),initial);
    assert.doesNotMatch(await panel.innerText(),/预选被禁/);
    if(process.env.WORKSPACE_SCREENSHOT && draftPhase==='lock')await page.screenshot({path:process.env.WORKSPACE_SCREENSHOT+'-draft.png'});
  }
  assert.match(await panel.innerText(),/确认符文/);
  await swap();
  await panel.locator('footer button').first().click();
  await page.waitForSelector('.sidebar-player',{timeout:2000});
  await page.locator('.sidebar-tab').first().click();
  assert.equal(await panel.count(),1);
};

const {checkLayouts}=require('./ui-artifacts.cjs');
// Real compiled Vue entries with the sandbox bridge contract, no Wails runtime
// and no network/API calls. Native window behaviour has a separate smoke test.
const assert=require('node:assert/strict');
const fs=require('node:fs/promises');
const path=require('node:path');
const {chromium}=require('playwright');

async function run() {
  const browser=await chromium.launch({headless:true,executablePath:process.env.BROWSER_EXECUTABLE});
  try {
    for(const entry of ['index.html?workspace=1&resident=1','hud.html?view=companion&workspace=1','hud.html?view=companion&caption=1','index.html','hud.html?view=companion']) {
      const context=await browser.newContext({viewport:{width:1280,height:800}});
      const page=await context.newPage(),errors=[],calls=[],urls=[];
      const snapshot={connected:false,connectionId:0,generation:1,selfKey:'',phase:'None',stage:'idle',gameId:0,region:'',updatedAt:'2026-12-02T00:00:00Z',participants:[]};
      const overlay={revision:1,visible:false,mode:'hidden',pinned:true,shortcut:'Ctrl+Shift+P',sidebarEnabled:true,previewEnabled:true,sidebarWidth:320};
      let nativeStatus={state:'observed',stage:'game',clientAvailable:true,gameAvailable:true,holdAvailable:true,access:{self:'standard',client:'elevated',game:'unknown',elevationMismatch:true}};
      let controls=[],delayHost=false,finishHost;
      const info={version:'0.2.0-dev',commit:'synthetic',shortcut:'Ctrl+Shift+P',holdKey:'Backquote',holdEnabled:true,sidebarEnabled:true,previewEnabled:true,sidebarWidth:320,guidesEnabled:false,requests:{}};
      info.voice={enabled:false,muted:false,volume:65,...Object.fromEntries(
        ['resource','personal','item','situation','positive','mayhem'].map(k=>[k,{enabled:k==='resource',unknown:k==='resource',combat:false}]))};
      page.on('pageerror',error=>errors.push(error.message));
      await page.exposeFunction('testCall',async(method,args)=>{
        calls.push({method,args});
        if(method==='PreviewVoice') return {ok:false,error:{code:'VoiceUnavailable'}};
        if(method==='ConfigureVoice' || method==='MuteVoice'){
          info.voice=method==='ConfigureVoice'?args[0]:{...info.voice,muted:args[0]};
          return {ok:true,value:info.voice};
        }
        if(method==='GuideCandidates'||method==='GuidePickedAugments'){
          const state=await page.evaluate(()=>window.testCards);
          if(method==='GuideCandidates')state.candidates=args[2];
          else {state.candidates=[];state.picked=args[3]?[args[2]]:[]}
          state.revision++;
          await page.evaluate(s=>{window.testCards=s;window.testEmit('leaguepingo:guide',s)},state);
          return {ok:true,value:state};
        }
        if(method==='ApplyGuideRunes'){
          assert.deepEqual(args,[99,[8229,8226,8210,8237,8444,8451,5008,5008,5001]]);
          if(calls.filter(c=>c.method===method).length===1)return {ok:false,error:{code:'RunePagesFull'}};
          return {ok:true,value:'LeaguePingo · 拉克丝'};
        }
        const results={LiveSnapshot:{seq:0,status:"idle"},RefreshCurrentRunes:null,Snapshot:snapshot,OverlayStatus:overlay,Info:info,GuideStatus:{revision:0,status:'idle',query:{}},AutoAcceptStatus:{revision:0,status:'off'},PostGameStatus:{revision:0,status:'off'},UpdateStatus:{status:'unavailable',currentVersion:info.version},AuxiliaryReady:null};
        assert.ok(Object.hasOwn(results,method),'unexpected method '+method);
        return {ok:true,value:results[method]};
      });
      await page.exposeFunction('testControl',async action=>{controls.push(action);if(action==='HostStatus'&&delayHost){delayHost=false;const captured=nativeStatus;return new Promise(resolve=>{finishHost=()=>resolve(captured);});}return action==='HostStatus'?nativeStatus:['IsFocused','IsMaximised'].includes(action)?false:undefined;});
      await page.addInitScript(()=>{
        const listeners=new Set();
        window.testCalls=[];window.testControlDone=0;
        window.quickAcks=[];window.empty=[];window.leaguepingo={captionEmpty:id=>window.empty.push(id),quickReady:id=>window.quickAcks.push(id),call:(method,args)=>{window.testCalls.push(method);return window.testCall(method,args);},cancel:()=>{},control:action=>window.testControl(action).finally(()=>{window.testControlDone++;}),subscribe:fn=>{listeners.add(fn);return()=>listeners.delete(fn);}};
        window.testEmit=(name,data)=>{for(const listener of listeners)listener({name,data});};
      });
      await page.route('**/*',async route=>{
        const url=new URL(route.request().url());urls.push(url.href);
        assert.equal(url.origin,'http://127.0.0.1:43211');
        assert.equal(url.pathname.includes('wails'),false);
        const file=path.resolve(__dirname,'../dist-electron','.'+decodeURIComponent(url.pathname));
        assert.ok(file.startsWith(path.resolve(__dirname,'../dist-electron')+path.sep));
        const contentType=file.endsWith('.woff2')?'font/woff2':file.endsWith('.js')?'text/javascript':file.endsWith('.css')?'text/css':file.endsWith('.png')?'image/png':file.endsWith('.jpg')?'image/jpeg':'text/html';
        await route.fulfill({body:await fs.readFile(file),contentType});
      });
      if (entry === 'hud.html?view=companion') await page.addInitScript(() => {
        const decode = HTMLImageElement.prototype.decode;
        const gate = new Promise(resolve => { window.finishDecode = resolve; });
        window.pendingDecodes = [];
        HTMLImageElement.prototype.decode = function () {
          const pending = gate.then(() => decode.call(this));
          window.pendingDecodes.push(pending);
          return pending;
        };
      });
      await page.goto('http://127.0.0.1:43211/'+entry);
      await page.waitForSelector(entry.startsWith('index')?'.desktop-app':'.overlay-shell');
      assert.ok(await page.evaluate(async()=> (await Promise.all(['400 14px Barlow','700 16px Rajdhani','400 14px "HarmonyOS Sans SC"','700 14px "HarmonyOS Sans SC"'].map(f=>document.fonts.load(f,'胜率 123')))).every(faces=>faces.length && faces.every(f=>f.status==='loaded'))));
      if(entry.includes('workspace=1')) {
        await require('./workspace-browser.cjs')(page,entry.startsWith('index'),snapshot,overlay);
        assert.deepEqual(errors,[]);
        await context.close();
        continue;
      }
      if(entry.startsWith('index')) {
        await page.evaluate(()=>window.testEmit('leaguepingo:sleep',true));
        assert.equal(await page.locator('html').getAttribute('data-sleep'),'true');
        await page.evaluate(()=>window.testEmit('leaguepingo:sleep',false));
        assert.equal(await page.locator('html').getAttribute('data-sleep'),'false');
        assert.ok(calls.some(value=>value.method==='Snapshot'));
        await page.getByRole('button',{name:'设置与诊断',exact:true}).click();
        await page.waitForSelector('.host-diagnostics');
        const voice=page.locator('.voice');
        assert.match(await page.locator(".settings-panel").innerText(),/Riot Games.*HarmonyOS Sans/s);
        assert.equal(await page.locator(".licenses pre").filter({hasText:"SIL OPEN FONT LICENSE"}).count(),2);
        await voice.waitFor();
        await checkLayouts(page,'.voice','.rules,.tools,.rules > *');
        assert.equal(await voice.locator('.rules input').count(),18);
        assert.ok(!calls.some(c=>c.method==='PreviewVoice'));
        await voice.getByRole('button',{name:'试听'}).click();
        await voice.getByRole('status').waitFor();
        assert.match(await voice.getByRole('status').innerText(),/本地中文语音/);
        assert.equal(info.voice.enabled,false);
        await voice.getByLabel('启用',{exact:true}).check();
        await voice.getByLabel('资源时间近期交战').check();
        await voice.getByLabel('静音',{exact:true}).check();
        await voice.locator('button:disabled').waitFor();
        assert.ok(info.voice.enabled && info.voice.resource.combat && info.voice.muted);
        assert.equal(info.voice.personal.combat,false);
        await page.getByText('客户端或游戏以管理员权限运行。若快捷键异常，可手动以管理员方式重启助手。',{exact:true}).waitFor();
        assert.ok(controls.includes('HostStatus'));
        assert.equal(await page.locator('.host-diagnostics').getByText('已确认 · 权限未知',{exact:true}).count(),1);
        for(const [width,height,theme] of [[1280,800,'light'],[880,640,'dark']]) {
          await page.setViewportSize({width,height});
          await page.locator('html').evaluate((el,theme)=>{el.dataset.theme=theme;},theme);
          await page.locator('.host-diagnostics').scrollIntoViewIfNeeded();
          assert.ok(await page.locator('.settings-area').evaluate(el=>el.scrollWidth<=el.clientWidth+1),'diagnostic panel must not overflow');
          if(process.env.HOST_DIAGNOSTICS_SCREENSHOT) await page.locator('.settings-panel').screenshot({path:process.env.HOST_DIAGNOSTICS_SCREENSHOT+'-'+theme+'.png'});
        }
        nativeStatus={...nativeStatus,state:'pending',clientAvailable:false,gameAvailable:false};
        await page.getByRole('button',{name:'刷新诊断',exact:true}).click();
        await page.waitForFunction(()=>!document.querySelector('.host-diagnostics .quality-warning'));
        assert.equal(await page.locator('.host-diagnostics').getByText('已确认 · 管理员权限',{exact:true}).count(),0);
        nativeStatus={...nativeStatus,state:'inactive',stage:'inactive'};
        await page.getByRole('button',{name:'刷新诊断',exact:true}).click();
        await page.waitForFunction(()=>document.querySelectorAll('.host-diagnostics dd')[2]?.textContent==='未采样');
        nativeStatus={...nativeStatus,state:'observed',stage:'game',clientAvailable:true,gameAvailable:true};
        delayHost=true;
        await page.getByRole('button',{name:'刷新诊断',exact:true}).click();
        const deadline=Date.now()+3000;
        while(!finishHost&&Date.now()<deadline) await new Promise(resolve=>setTimeout(resolve,10));
        assert.ok(finishHost,'delayed diagnostic request must start');
        const completed=await page.evaluate(()=>window.testControlDone);
        await page.evaluate(state=>window.testEmit('leaguepingo:snapshot',{...state,connectionId:2,generation:2}),snapshot);
        finishHost();
        await page.waitForFunction(count=>window.testControlDone>count,completed);
        assert.equal(await page.locator('.host-diagnostics .quality-warning').count(),0,'old permission conflict must not return after context change');
        nativeStatus={...nativeStatus,state:'pending',clientAvailable:false,gameAvailable:false};
        await page.evaluate(()=>window.testEmit('leaguepingo:sleep',true));
        await page.waitForTimeout(100);
        const dormant=controls.filter(action=>action==='HostStatus').length;
        await page.waitForTimeout(5200);
        assert.equal(controls.filter(action=>action==='HostStatus').length,dormant,'sleep must stop diagnostic polling');
        nativeStatus={...nativeStatus,state:'observed'};
        await page.evaluate(()=>window.testEmit('leaguepingo:sleep',false));
        await page.waitForFunction(()=>document.querySelector('.host-diagnostics')?.textContent.includes('尚未确认当前游戏窗口'));
        await page.getByRole('button',{name:'关闭设置',exact:true}).click();
        const closed=controls.filter(action=>action==='HostStatus').length;
        await page.waitForTimeout(5200);
        assert.equal(controls.filter(action=>action==='HostStatus').length,closed,'unmount must stop diagnostic polling');
      } else {
        await page.waitForFunction(()=>window.testCalls.includes('AuxiliaryReady'));
        assert.equal(await page.locator('.overlay-head').evaluate(el=>getComputedStyle(el).getPropertyValue('--wails-draggable').trim()),'drag');
        assert.equal(await page.locator('body').evaluate(el=>getComputedStyle(el).backgroundColor),'rgba(0, 0, 0, 0)');
        assert.ok(calls.some(value=>value.method==='AuxiliaryReady'));
        const playing={...snapshot,connected:true,gameId:42,connectionId:3,generation:2,phase:'InProgress',stage:'in-game',queueId:420};
        const live={status:'active',seq:2,modeKind:'rift',gameTimeSec:800,gameId:42,connectionId:3,queueId:420,
          playerGold:750,rulesStatus:'unverified',timers:[{key:'d',label:'小龙',state:'respawning',remainingSec:26,urgent:true}],
          buildAdvice:{status:'ready',reference:false,suggestions:[{itemId:3089,name:'灭世者的死亡之帽',remainingGold:1100,ownedCredit:2500}]}};
        const push=frame=>page.evaluate(data=>window.testEmit('leaguepingo:live',{...data,capturedAtMs:Date.now()}),frame);
        if (entry.includes('caption=1')) {
          await page.evaluate(({playing,overlay})=>{
            window.testEmit('leaguepingo:snapshot',playing);
            window.testEmit('leaguepingo:sleep',false);
            window.testEmit('leaguepingo:overlay',{...overlay,mode:'preview',visible:true,revision:2});
          },{playing,overlay});
          const caption=page.locator('.u3-caption');
          assert.equal(await page.locator('.overlay-shell').count(),0);
          await push(live);
          assert.match(await caption.innerText(),/还差 350 金/);
          assert.doesNotMatch(await caption.innerText(),/小龙/);
          await push({...live,seq:3,rulesStatus:'configured',timers:[
            {...live.timers[0],key:'other',label:'先锋',urgent:false}, ...live.timers
          ]});
          assert.match(await caption.innerText(),/小龙.*00:26/s);
          assert.doesNotMatch(await caption.innerText(),/先锋/);
          const box=await caption.boundingBox();
          assert.ok(Math.abs(box.x-1280*.014)<1 && Math.abs(box.y-800*.19)<1);
          assert.deepEqual(await caption.evaluate(el=>[getComputedStyle(el).pointerEvents,getComputedStyle(el).backdropFilter]),['none','none']);
          await push({...live,seq:4,modeKind:'hextech_aram'});
          assert.equal(await caption.count(),0);
          await push({...live,seq:5,playerGold:undefined});
          assert.doesNotMatch(await caption.innerText(),/还差|金币足够/);
          await page.evaluate(()=>window.testEmit('leaguepingo:sleep',true));
          assert.equal(await caption.count(),0);
          await page.evaluate(()=>window.testEmit('leaguepingo:sleep',false));
          await push({...live,seq:6,rulesStatus:'configured'});
          await page.evaluate(o=>window.testEmit('leaguepingo:overlay',{...o,mode:'caption',visible:true,revision:3}),overlay);
          assert.match(await caption.innerText(),/小龙/);
          const y=(await caption.locator('.item').boundingBox()).y;
          await push({...live,seq:7,playerGold:1500,timers:[]});
          assert.match(await caption.innerText(),/金币足够/);
          assert.equal((await caption.locator('.item').boundingBox()).y,y);
          await push({...live,seq:8,rulesStatus:'configured',buildAdvice:{status:'complete',suggestions:[]}});
          assert.equal(await caption.count(),0);
          assert.deepEqual(await page.evaluate(()=>window.empty),[3]);
          await push({...live,seq:9,rulesStatus:'configured'});
          assert.equal(await caption.count(),0);
          await page.evaluate(o=>{
            window.testEmit('leaguepingo:overlay',{...o,mode:'hidden',visible:false,revision:4});
            localStorage.setItem('leaguepingo.caption.rows.v1','10');
          },overlay);
          await page.evaluate(o=>window.testEmit('leaguepingo:overlay',{...o,mode:'caption',visible:true,revision:5}),overlay);
          assert.match(await caption.innerText(),/小龙/);
          assert.equal(await caption.locator('.item').count(),0);
          await page.evaluate(()=>localStorage.setItem('leaguepingo.caption.rows.v1','11'));
          await push({...live,seq:10,rulesStatus:'configured'});
          assert.equal(await caption.locator('.item').count(),0);
          await page.evaluate(o=>{
            window.testEmit('leaguepingo:overlay',{...o,mode:'hidden',visible:false,revision:6});
            localStorage.setItem('leaguepingo.caption.rows.v1','00');
          },overlay);
          await page.evaluate(o=>window.testEmit('leaguepingo:overlay',{...o,mode:'caption',visible:true,revision:7}),overlay);
          assert.equal(await caption.count(),0);
          assert.deepEqual(await page.evaluate(()=>window.empty),[3,7]);
          // R2.02: verify role-aware resource + threat coexistence & independent pin expiry
          await page.evaluate(o=>{
            window.testEmit('leaguepingo:overlay',{...o,mode:'hidden',visible:false,revision:8});
            localStorage.setItem('leaguepingo.caption.rows.v1','11');
            localStorage.setItem('leaguepingo.caption.pins.v1','auto,auto');
          },overlay);
          await push({...live,seq:11,rulesStatus:'configured',focus:{
            generation:1,start:840,end:960,expiresAtMs:Date.now()+4000,role:'mid',repeatedKiller:238
          }});
          await page.evaluate(o=>window.testEmit('leaguepingo:overlay',{...o,mode:'caption',visible:true,revision:9}),overlay);
          assert.equal(await caption.locator('[data-kind="resource"]').count(),1);
          assert.equal(await caption.locator('[data-kind="threat"]').count(),1);
          assert.equal(await caption.locator('[data-kind="item"]').count(),0);
          // P1-01: disabling matchup coaching must NOT silence personal survival threat;
          // disabling dedicated personalRisk withdraws threat immediately & frozen re-enable never pops back.
          const peer = await context.newPage();
          await peer.route('**/*', r => r.fulfill({ contentType: 'text/html', body: '<body></body>' }));
          await peer.goto('http://127.0.0.1:43211/coaching-peer');
          await peer.evaluate(() => localStorage.setItem('leaguepingo.coaching.prefs.v1', '00'));
          await page.waitForTimeout(80);
          assert.equal(await caption.locator('[data-kind="threat"]').count(), 1);
          await peer.evaluate(() => localStorage.setItem('leaguepingo.caption.risk.v1', '0'));
          await page.waitForFunction(() => document.querySelectorAll('.u3-caption [data-kind="threat"]').length === 0);
          assert.equal(await caption.locator('[data-kind="resource"]').count(),1);
          await peer.evaluate(() => localStorage.setItem('leaguepingo.caption.risk.v1', '1'));
          await push({...live,seq:12,rulesStatus:'configured',focus:{
            generation:1,start:840,end:960,expiresAtMs:Date.now()+4000,role:'mid',repeatedKiller:238
          }});
          assert.equal(await caption.locator('[data-kind="threat"]').count(),0);
          // Cross-window pin changes retire the slot, even if immediately undone.
          await page.evaluate(() => {
            window.riskOff = new Promise(resolve => window.addEventListener('storage', e => {
              if (e.key==='leaguepingo.caption.risk.v1' && e.newValue==='0') resolve();
            }));
          });
          await peer.evaluate(() => {
            localStorage.setItem('leaguepingo.caption.pins.v1','off,auto');
            localStorage.setItem('leaguepingo.caption.pins.v1','auto,auto');
            localStorage.setItem('leaguepingo.caption.risk.v1','0');

          });
          await page.evaluate(() => window.riskOff);
          await page.waitForFunction(() => window.empty.includes(9));
          assert.equal(await caption.count(),0);
          const resident = (revision,visible) => page.evaluate(({o,revision,visible}) =>
            window.testEmit('leaguepingo:overlay',{...o,revision,visible,mode:visible?'caption':'hidden'}),
            {o:overlay,revision,visible});
          await resident(10,false);
          const fresh = () => ({...live,rulesStatus:'configured',focus:{
            generation:1,start:680,end:800,expiresAtMs:Date.now()+4000,role:'mid',repeatedKiller:238
          }});
          await push({...fresh(),seq:13,playerGold:undefined});
          await resident(11,true);
          assert.equal(await caption.locator('[data-kind="item"]').count(),1);
          await push({...fresh(),seq:14});
          assert.equal(await caption.locator('.item b').count(),0);
          const itemY = (await caption.locator('.item').boundingBox()).y;
          await peer.evaluate(() => localStorage.setItem('leaguepingo.caption.rows.v1','01'));
          await page.waitForFunction(() => !document.querySelector('.u3-caption [data-kind="resource"]'));
          assert.equal((await caption.locator('.item').boundingBox()).y,itemY);
          await push({...fresh(),seq:15,gameTimeSec:790});
          assert.equal(await caption.count(),0);
          await push({...fresh(),seq:16});
          assert.equal(await caption.count(),0);
          await resident(12,false);
          await page.evaluate(()=>window.testEmit('leaguepingo:live',null));
          await resident(13,true);
          await push({...fresh(),seq:17});
          assert.equal(await caption.count(),0);
          assert.deepEqual(await page.evaluate(()=>window.empty),[3,7,9,11,13]);
          await peer.close();
          assert.deepEqual(errors,[]);
          await context.close();
          continue;
        }
        await push(live);
        await page.evaluate(s=>{window.testEmit('leaguepingo:snapshot',s);window.testEmit('leaguepingo:sleep',false);},playing);
        const bar=page.locator('.live-bar');
        await bar.waitFor({timeout:3000});
        assert.match(await bar.innerText(),/还差 350 金/);
        assert.doesNotMatch(await bar.innerText(),/小龙/);
        await push({...live,seq:3,playerGold:1200,rulesStatus:'configured'});
        assert.match(await bar.innerText(),/金币足够/);
        assert.match(await bar.innerText(),/00:26/);
        await push({...live,seq:4,playerGold:undefined});
        assert.doesNotMatch(await bar.innerText(),/金币足够|还差|持有/);
        await push({...live,seq:5,modeKind:'hextech_aram',rulesStatus:'configured'});
        assert.doesNotMatch(await bar.innerText(),/小龙|死亡之帽/);
        await page.evaluate(()=>{
          const frame={press:1,start:180,end:300,expires:Date.now()+4000,rows:{self:'4 / 1',share:'75%',impact:'103,0'}};
          window.testQuick=token=>window.testEmit('leaguepingo:quick',{token,frame});
          window.testQuick(1);
          window.testEmit('leaguepingo:quick',null);
          window.testQuick(2);
        });
        await page.waitForFunction(()=>window.quickAcks.length===1,{},{timeout:3000});
        assert.deepEqual(await page.evaluate(()=>window.quickAcks),[2]);
        const quick=page.locator('.quick-frame');
        const bounds=await quick.boundingBox();
        assert.ok(Math.abs(bounds.width-1280*.58)<1 && Math.abs(bounds.y+bounds.height/2-400)<1);
        assert.deepEqual(await quick.evaluate(el=>[getComputedStyle(el).pointerEvents,getComputedStyle(el).backdropFilter]),['none','none']);
        const frozen=await quick.innerText();
        assert.doesNotMatch(frozen,/4 \/ 1|75%/);
        assert.match(frozen,/连续参战突出.*阿狸/s);
        let heldSeq=60;
        await push({...live,seq:heldSeq,playerGold:9999});
        assert.equal(await quick.innerText(),frozen);
        assert.equal(await bar.count(),0);
        await page.evaluate(()=>window.testEmit('leaguepingo:quick',null));
        await quick.waitFor({state:'detached'});
        await page.setViewportSize({width:400,height:360});
        await page.evaluate(()=>window.testEmit('leaguepingo:quick',{token:4,anchored:true,frame:{
          press:2,start:180,end:300,expires:Date.now()+3000,rows:{share:'75%',build:'很长的装备名称'.repeat(7)}
        }}));
        await page.waitForFunction(()=>window.quickAcks.includes(4));
        const original=await quick.boundingBox();
        assert.equal(original.width,360);
        await push({...live,seq:++heldSeq,playerGold:752});
        assert.deepEqual(await quick.boundingBox(),original);
        assert.match(await quick.textContent(),/装备名称/);
        await page.evaluate(()=>window.testEmit('leaguepingo:quick',null));
        await page.evaluate(()=>window.testEmit('leaguepingo:quick',{token:5,anchored:true,frame:{
          press:3,start:180,end:300,expires:Date.now()+4000,rows:{
            mayhem:JSON.stringify({top:[{id:1,name:'珠光护手'},{id:2,name:'虚幻武器'},{id:3,name:'坦克引擎'}],kills:[6,4],takedowns:4,enemy:103,streak:3,item:3089}),
            reference:'灭世者的死亡之帽 · 已抵扣 1200 · 合成需 2400',gold:'持有 750 · 还差 1650'}
        }}));
        await page.waitForFunction(()=>window.quickAcks.includes(5));
        assert.equal(await quick.locator('.augment-icon').count(),3);
        assert.match(await quick.innerText(),/3 杀未阵亡/);
        assert.match(await quick.innerText(),/还差 1650/);
        assert.ok(await quick.locator('.route small').evaluate(el=>el.clientHeight<22));
        assert.ok(await quick.evaluate(el=>el.scrollWidth<=el.clientWidth && el.getBoundingClientRect().bottom<=innerHeight));
        await page.evaluate(()=>window.testEmit('leaguepingo:quick',null));
        await page.setViewportSize({width:1280,height:800});
        const focus={situation:'strongLead:worsening',allies:'push:103sb,99',opponents:'push:22',spikes:'22:3031',self:'4 / 0',feedback:'objectiveClean',share:'75%',kills:'gap:closing:-5:-1',levels:'gap:overtook:-2:1',build:'灭世者的死亡之帽 · 已抵扣 1200 · 合成需 2400',gold:'持有 750 · 还差 1650'};
        for (const [token,width,height] of [[6,400,320],[7,780,480],[8,400,320]]) {
          await page.setViewportSize({width,height});
          const emit=(rows,n)=>page.evaluate(({token,rows,press})=>window.testEmit('leaguepingo:quick',{token,anchored:true,frame:{press,start:120,end:240,expires:Date.now()+4000,rows,...(rows.allies?{pushStart:14,pushEnd:140}:{})}}),{token:n,rows,press:token});
          const callsBefore = await page.evaluate(() => window.testCalls.length);
          await emit(token===8?{...focus,growth:'accelerate',spikes:'1:3031,2:3036',impact:'103,1',allies:'push:103sb,99b,222b,22b,64',opponents:'push:1b,2b,3b,4b,5'}:focus,token);
          await page.waitForFunction(t=>window.quickAcks.includes(t),token,{timeout:2000});
          assert.equal(await page.evaluate(() => window.testCalls.length), callsBefore);
          if (token===6) {
            assert.equal(await quick.locator('.portrait-fallback').count(),3);
            await page.evaluate(async () => {
              window.finishDecode();
              await Promise.all(window.pendingDecodes);
            });
            assert.equal(await quick.locator('.portrait-fallback').count(),3);
          }
          if (token===7) assert.equal(await quick.locator('.candidate > .game-icon').count(),3);
          const box=await quick.boundingBox();
          assert.ok(box.y>=0 && box.y+box.height<=height);
          assert.match(await quick.locator('header').innerText(),token===8?/领先但偏前期，注意控资源提速/:/我方明显优势.*拿下史诗野怪/s);
          assert.doesNotMatch(await quick.innerText(),/0:14|2:20|正在追回|我方反超/);
          if (token===8) {
            assert.equal(await quick.locator('.candidate').count(),10);
            assert.match(await quick.locator('[data-fact="opponents"] h3').innerText(),/多核/);
            assert.equal(await quick.locator('.spike-tag').count(),2);
          } else {
            assert.match(await quick.locator('[data-fact="allies"] h3').innerText(),/双核/);
            assert.match(await quick.locator('[data-fact="opponents"]').innerText(),/单核.*新出无尽之刃/s);
          }
          assert.match(await quick.innerText(),/(阿狸|九尾妖狐).*我 · 黑马候选/s);
          if(token!==8) assert.match(await quick.innerText(),/拿下史诗野怪，保持零阵亡/);


          const atPress=await quick.innerText();
          await push({...live,seq:++heldSeq,gameTimeSec:live.gameTimeSec+1,playerGold:752});
          assert.equal(await quick.innerText(),atPress);
          assert.deepEqual(await quick.boundingBox(),box);
          if(token!==8 && process.env.QUICK_FOCUS_SCREENSHOT)await page.screenshot({path:process.env.QUICK_FOCUS_SCREENSHOT+'-'+width+'.png'});
          await page.evaluate(()=>window.testEmit('leaguepingo:quick',null));
        }
        // R2.04: merged core+threat badge, dual-core, self darkhorse, unknown/no-history, long Chinese names at 400x320 & 780x480
        const r204Cases = [
          {
            token: 19, width: 400, height: 320,
            rows: { allies:'push:103s,51e',opponents:'push:238b,136e',spikes:'238:3031',self:'1 / 0' },
            expectThreat: false,
          },
          {
            token: 20, width: 400, height: 320,
            rows: {
              allies: 'push:103sb,51', opponents: 'push:238b,136',
              kills: 'gap:closing:-5:-1', levels: 'gap:overtook:-2:1',
              feedback: 'repeat:238', self: '4 / 1', share: '75%',
              build: '灭世者的死亡之帽 · 已抵扣 1200 · 合成需 2300',
              gold: '持有 2400 · 原路线够买 · 备选够买',
              alt: '中娅沙漏 · 补护甲 · 沿用无用大棒 · 合成少花 250',
            },
            expectThreat: true,
            expectAlt: true,
          },
          {
            token: 21, width: 780, height: 480,
            rows: {
              allies: 'push:136sb,164,266,429,888', opponents: 'push:238b,136,164,266,429',
              kills: 'gap:closing:-5:-1', levels: 'gap:overtook:-2:1',
              feedback: 'repeat:238', self: '5 / 2', share: '80%',
            },
            expectThreat: true,
          },
          {
            token: 22, width: 400, height: 320,
            rows: { self: '1 / 0', share: '50%' }, // no history / even unknown
            expectThreat: false,
          },
          {
            token: 23, width: 400, height: 320,
            start: 1320, end: 1440,
            pushStart: 1200, pushEnd: 1440,
            exposureStart: 1200, exposureEnd: 1440,
            rows: {
              situation: 'strongDeficit:improving', allies: 'push:103sb,51b', opponents: 'push:136b,238b',
              kills: 'gap:closing:-5:-1', levels: 'gap:overtook:-2:1',
              feedback: 'repeat:136', self: '3 / 2', share: '75%',
              build: '灭世者的死亡之帽 · 已抵扣 1200 · 合成需 2300',
              gold: '持有 750 · 还差 1550',
              alt: '中娅沙漏 · 补护甲保输出 · 沿用无用大棒 · 合成少花 250',
            },
            expectThreat: true,
            expectAlt: true,
            expectSpans: true,
          },
        ];
        for(const [width,height,token] of [[400,320,24],[780,480,26]]) {
          const mayhem=JSON.stringify({region:'global',version:'16.24',hero:84,
            top:[[1029,1112,1329],[1079,1181,1211],[1051,1388,1406]].flatMap((ids,j)=>ids.map((id,i)=>({
              name:require('../src/assets/game/match-augments.json')['aram-mayhem'][id],id,rarity:[8,4,1][j],linked:i===0}))),
            flow:'barrage',picked:[1022,1225,1047,1068],risks:[{id:1056,name:'由心及物'},{id:1060,name:'海洋龙魂'}],
            kills:[25,22],takedowns:19,enemy:136,streak:12,item:3089});
          r204Cases.push({token,width,height,rows:{mayhem,alt:'鬼索的狂暴之刃',build:'灭世者的死亡之帽 · 已抵扣 1200 · 合成需 2300',gold:'持有 1234 · 还差 1066 金'}},
            {token:token+1,width,height,rows:{...r204Cases[1].rows,situation:'lead',allies:'push:136sb,888',opponents:'push:238b,164',growth:'accelerate',decision:width===400?'连续参战控图，节奏稳定':undefined,spikes:'238:3089',impact:'136,238'}});
        }
        for (const tc of r204Cases) {
          await page.setViewportSize({ width: tc.width, height: tc.height });
          await page.evaluate(({ token, rows, start, end, pushStart, pushEnd, exposureStart, exposureEnd }) => window.testEmit('leaguepingo:quick', {
            token, anchored: true, frame: { press: token,
              ...(rows.mayhem ? {buildItemId:3089,buildGap:1066,altItemId:3124,altReason:'契合特效流 · 沿用散件',altGap:1999}:{}),
              ...(rows.alt && !rows.mayhem ? {phase:'early',buildItemId:3089,buildGap:1550,altItemId:3157,altGap:0,altReason:'补护甲 · 沿用无用大棒',altSaving:250,resource:'小龙（龙魂点）',resourceSeconds:29}:{}),
              start: start ?? 120, end: end ?? 240, pushStart, pushEnd, exposureStart, exposureEnd, expires: Date.now() + 4000, rows },
          }), tc);
          await page.waitForFunction((t) => window.quickAcks.includes(t), tc.token, { timeout: 2000 });
          const box = await quick.boundingBox();
          assert.ok(box.x >= 0 && box.y >= 0 && box.x + box.width <= tc.width && box.y + box.height <= tc.height, `R2.04 overflow at ${tc.width}x${tc.height}: ${JSON.stringify(box)}`);
          assert.ok(await quick.evaluate((el) => el.scrollWidth <= el.clientWidth + 1), `R2.04 horizontal clip at ${tc.width}x${tc.height}`);
          if(tc.token>=24){
            if(process.env.LAYOUT_SHOTS) await page.screenshot({path:process.env.LAYOUT_SHOTS+"-quick"+tc.token+".png"});
            if(tc.rows.mayhem) {
              assert.match(await quick.innerText(),/棱彩[\s\S]+金[\s\S]+银[\s\S]+收益受限[\s\S]+1066/);
              assert.equal(await quick.locator('.flow-badge').innerText(),'暴击风暴');
              assert.match(await quick.locator('[data-fact="alt"]').innerText(),/联动备选[\s\S]+1999[\s\S]+契合特效流/);
              assert.equal(await quick.locator('.choices .augment-icon').count(),9);
              assert.equal(await quick.locator('.linked').count(),3);
              assert.equal(await quick.locator('.picked .augment-icon').count(),4);
            }
            else assert.match(await quick.innerText(),tc.width===400?/连续参战控图/:/领先但偏前期/);
            if(!tc.rows.mayhem) {
              assert.match(await quick.locator('.status').innerText(),/前期 · 我方小优/);
              assert.equal(await quick.locator('.camps').evaluate(el=>getComputedStyle(el).gridTemplateColumns.split(' ').length),tc.width<440?1:2);
              assert.match(await quick.locator('time').evaluate(el=>getComputedStyle(el).fontFamily),/^Rajdhani/);
            }
            const clipped=await quick.locator('time,strong,footer section,.route,.camps article,.choices span,.choices b,.choices em,.threat span,.candidate').evaluateAll(els=>els.filter(e=>e.scrollWidth>e.clientWidth+1).map(e=>e.textContent));
            assert.deepEqual(clipped,[],String(tc.token)+JSON.stringify(clipped));
          }
          if (!tc.rows.alt) assert.equal(await quick.locator('.resource').count(),0);
          if (tc.token===19) {
            const enemy=quick.locator('[data-fact="opponents"]');
            assert.match(await enemy.innerText(),/单核.*劫.*新出无尽之刃.*预期/s);
            assert.match(await quick.locator('[data-fact="allies"] h3').innerText(),/单核/);
            const self=quick.locator('[data-fact="allies"]');
            const before=await self.boundingBox();
            await push({...live,seq:++heldSeq,focus:undefined});
            assert.equal(await enemy.locator('.spike-tag').count(),1);
            assert.deepEqual(await self.boundingBox(),before);
            await page.evaluate(({ token, rows, start, end }) => window.testEmit('leaguepingo:quick', {
              token: token + 100, anchored: true, frame: { press: token, start: start ?? 120, end: end ?? 240, expires: Date.now() + 4000, rows: { allies: rows.allies } },
            }), tc);
            await page.waitForFunction((t) => window.quickAcks.includes(t), tc.token + 100, { timeout: 2000 });
            assert.equal(await enemy.evaluate(e=>getComputedStyle(e).visibility),'hidden');
            assert.deepEqual(await self.boundingBox(),before);
          }
          if (tc.expectThreat) {
            const threatCandidate = quick.locator('[data-fact="opponents"] .candidate.threat');
            assert.equal(await threatCandidate.count(), 1, 'core+threat must merge on the same opponent candidate');
            assert.match(await quick.locator('[data-fact="opponents"] h3').innerText(),/头号威胁 · 连杀你/);
            assert.equal(await threatCandidate.locator('.badge').count(),1);
          }
          if (tc.expectAlt) {
            const altRow = quick.locator('[data-fact="alt"]');
            assert.equal(await altRow.count(), 1, 'R3.03 situational alt row must render');
            assert.match(await altRow.innerText(), /建议转装.*中娅沙漏.*够买.*补护甲.*沿用无用大棒.*省 250 金/s);
            assert.equal(await quick.locator('footer .game-icon').count(),2);
            assert.match(await quick.innerText(),/差 1550 金/);
            assert.equal(await quick.locator('time').innerText(),'00:29');
          }
          if (tc.expectSpans) {
            assert.doesNotMatch(await quick.innerText(),/20:00|24:00|持有|参团率/);
            const original=await quick.innerText();
            await push({...live,seq:++heldSeq,playerGold:752,gameTimeSec:1441});
            assert.equal(await quick.innerText(),original);
            assert.deepEqual(await quick.boundingBox(),box);
          }
          await page.evaluate(() => window.testEmit('leaguepingo:quick', null));
        }
        await page.setViewportSize({width:1280,height:800});
        const last=await require('./hud-layout.cjs')(page,playing,overlay,{...live,seq:heldSeq},push);
        await page.evaluate(s=>window.testEmit('leaguepingo:snapshot',s),{...snapshot,generation:last.generation+1});
        await bar.waitFor({state:'detached',timeout:1000});
        await page.evaluate(state=>window.testEmit('leaguepingo:overlay',state),{...overlay,revision:last.revision+1,mode:'sidebar'});
        await page.waitForSelector('.client-sidebar');
        await page.evaluate(({s,o})=>{
          window.testEmit('leaguepingo:snapshot',{...s,queueId:2400,connected:true,gameId:5,connectionId:3,selfKey:'self',phase:'ChampSelect',stage:'champ-select',participants:[{key:'self',team:'ally',championId:67,history:[]}]});
          const query={mode:'aram-mayhem',champion:67,position:'mid'};
          const augments=[1022,1225].map((id,i)=>({id,rarity:4,tier:1,name:['灵巧','双刀流'][i],description:'长描述'.repeat(100)}));
          window.testCards={scope:'3:self:5',revision:90000,status:'ready',query,base:{query,augments,skills:[],builds:[],runes:[],fetchedAt:new Date().toISOString()}};
          window.testEmit('leaguepingo:guide',window.testCards);
          window.testEmit('leaguepingo:overlay',o);
        },{s:{...snapshot,generation:last.generation+2},o:{...overlay,revision:last.revision+2,mode:'sidebar'}});
        await page.locator('.guide-tab').click({timeout:3000});
        const search=page.locator('.augment-filters input');
        for(const [q,name] of [['xq','史上最大雪球'],['ylbd','屹立不倒'],['lljs','老练狙神'],['yxjw','由心及物']]){
          const start=await page.evaluate(()=>performance.now());
          await search.fill(q,{timeout:3000});
          assert.ok((await page.locator('.augment-list').innerText()).includes(name));
          const elapsed=await page.evaluate(t=>performance.now()-t,start);
          console.log(`Offline search ${q} to rendered match: ${Math.round(elapsed)}ms`);
        }
        const qualities=page.locator('.rarities button');
        await qualities.nth(1).click();
        assert.match(await page.locator('.augment-list').innerText(),/由心及物/);
        await qualities.nth(2).click();
        assert.equal(await page.locator('.augment-row').count(),0);
        await qualities.first().click();
        await search.fill('');
        await page.locator('.augment-row input').first().check();
        await page.locator('.augment-row input').nth(1).check();
        await page.locator('.compare-augment').nth(1).waitFor();
        assert.doesNotMatch(await page.locator('.augment-comparison').innerText(),/攻速特效流/);
        const confirm=page.locator('.confirm').last();
        assert.ok(await confirm.evaluate(el=>{const b=el.getBoundingClientRect();return document.elementFromPoint(b.x+b.width/2,b.y+b.height/2)===el}));
        await page.locator('.confirm').first().click();
        await page.locator('.recorded button').waitFor();
        assert.equal(await page.locator('.compare-augment').count(),0);
        assert.match(await page.locator('.augment-row').first().innerText(),/攻速特效流/);
        await page.locator('.recorded button').click();
        await page.locator('.recorded button').waitFor({state:'detached'});
      }
      assert.deepEqual(errors,[]);assert.ok(urls.length>1);await context.close();
    }
    console.log('PASS: compiled Electron main/HUD and sidebar, bridge-only calls, sleep and CSP.');
  } finally {await browser.close();}
}
run().catch(error=>{console.error(error);process.exitCode=1;});

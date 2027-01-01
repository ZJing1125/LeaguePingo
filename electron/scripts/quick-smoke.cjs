const assert=require('node:assert/strict');

// Inject validated events at the existing sidecar boundary in Playwright's
// main-process realm. No test channel or synthetic input in the shipped app.
module.exports=async function quickSmoke(desktop,main,hud){
  const probe=await desktop.evaluateHandle(({app,BrowserWindow,ipcMain,screen},packets)=>{
    if(process.env.LEAGUEPINGO_OFFLINE_SMOKE!=='1') throw Error('Offline smoke only');
    const path=process.getBuiltinModule('path');
    const load=process.getBuiltinModule('module').createRequire(
      path.join(app.getAppPath(),app.isPackaged?'application.js':'dist/application.js'));
    const {Sidecar}=load('./sidecar.js');
    const {readEvent}=load('./contracts.js');
    const find=name=>BrowserWindow.getAllWindows().find(w=>w.webContents.getURL().includes('/'+name+'.html'));
    const overlay=find('hud'), owner=find('index');
    const events=[],focusTrace=[];
    const trace=kind=>focusTrace.push([kind,events.length,overlay.isVisible(),owner.isFocused()]);
    const lost=()=>trace('owner-blur'), gained=()=>trace('owner-focus'), hidden=()=>trace('hud-hide');
    const ready=(event,token)=>{
      if(event.sender===overlay.webContents) events.push([token,overlay.isVisible()]);
    };
    let initialPaint;
    const focus=()=>events.push('focus');
    const show=()=>{
      events.push('show');
      // Read the first available Chromium surface without persisting pixels.
      initialPaint ??= overlay.webContents.capturePage().then(image=>{
        const pixels=image.toBitmap();
        let ink=0,background=0;
        for(let i=0;i<pixels.length;i+=4){
          if(pixels[i+3]<200) continue;
          if(Math.min(pixels[i],pixels[i+1],pixels[i+2])>180) ink++;
          if(Math.max(pixels[i],pixels[i+1],pixels[i+2])<80) background++;
        }
        return ink>10 && background>1000;
      },()=>false);
    };
    ipcMain.prependListener('hud:ready',ready);
    overlay.on('show',show).on('focus',focus);
    let publish,seq=0;
    const original=Sidecar.prototype.call;
    Sidecar.prototype.call=function(...args){
      Sidecar.prototype.call=original;
      publish=(topic,payload)=>this.emit('snapshot',readEvent({seq:++seq,topic,payload}));
      return original.apply(this,args);
    };
    const scope={connectionId:777,gameId:99,gameRevision:222};
    const area=screen.getPrimaryDisplay().workArea;
    const gameClient=process.platform==='win32' ? screen.dipToScreenRect(null,area) : area;
    const frame=gameActive=>publish('window.frame',{...scope,supported:true,clientActive:false,
      gameAvailable:true,gameActive,gameClient:gameActive?gameClient:undefined,client:{x:0,y:0,width:0,height:0},
      access:{self:'standard',game:'standard',client:'unknown',elevationMismatch:false}});
    return {
      painted(){return initialPaint;},
      geometry(){return {area,bounds:overlay.getBounds()};},
      start(){
        publish('engine.snapshot',{...scope,connected:true,phase:'InProgress',region:'test',queueId:420,
          generation:900000,updatedAt:new Date().toISOString(),participants:[]});
        frame(true);
        owner.show();owner.focus();
        owner.on('blur',lost).on('focus',gained);
        overlay.on('hide',hidden);
      },
      press(press,ttl=3900){
        publish('hold.state',{...scope,visible:true,available:true,warning:'',
          quick:{...packets[press-1],expires:Date.now()+ttl}});
      },
      live(active){
        publish('live.snapshot',{...scope,queueId:420,seq:active?900001:900002,capturedAtMs:Date.now(),
          status:active?'active':'idle',modeKind:'rift',gameTimeSec:810,playerGold:100,
          timers:[{key:'d',label:'小龙',state:'respawning',urgent:true,remainingSec:17}],
          rulesStatus:'configured',buildAdvice:{status:'complete',reference:false,suggestions:[]}});
      },
      release(){publish('hold.state',{...scope,visible:false,available:true,warning:''});},
      trim(){publish('hold.trim',{press:2,keys:['allies']});},
      blur(){frame(false);},
      status(){return {events,focusTrace,visible:overlay.isVisible(),focused:owner.isFocused()};},
      cleanup(){
        Sidecar.prototype.call=original;
        ipcMain.off('hud:ready',ready);
        owner.off('blur',lost).off('focus',gained);
        overlay.off('hide',hidden).off('show',show).off('focus',focus);
      }
    };
  },quickPackets());
  const status=()=>probe.evaluate(p=>p.status());
  async function until(check){
    const deadline=Date.now()+3000;
    let state;
    do {
      state=await status();
      if(check(state)) return state;
      await new Promise(resolve=>setTimeout(resolve,20));
    } while(Date.now()<deadline);
    assert.fail('Unexpected quick window state '+JSON.stringify(state));
  }
  try {
    await main.evaluate(()=>window.leaguepingo.call('Info',[],crypto.randomUUID()));
    await probe.evaluate(p=>p.start());
    await until(s=>s.focused && !s.visible);
    await probe.evaluate(p=>{p.press(1);p.release();});
    await hud.evaluate(()=>window.leaguepingo.quickReady(1));
    await until(s=>s.events.length>0);
    await probe.evaluate(p=>p.press(2));
    const shown=count=>until(s=>s.visible && s.events.filter(e=>e==='show').length===count);
    const first=await shown(1);
    assert.deepEqual(first.events.slice(-2),[[2,false],'show']);
    for(const stale of first.events.slice(0,-2)) assert.deepEqual(stale,[1,false]);
    assert.ok(first.focused,JSON.stringify(first));
    assert.ok(await probe.evaluate(p=>p.painted()),'Blank first HUD capture');
    const {area,bounds}=await probe.evaluate(p=>p.geometry());
    assert.ok(Math.abs(bounds.x+bounds.width/2-area.x-area.width/2)<=2);
    assert.ok(Math.abs(bounds.y+bounds.height/2-area.y-area.height/2)<=2);
    const card=await hud.locator('.quick-frame.anchored').boundingBox();
    assert.ok(Math.abs(card.width-Math.max(360,area.width*.58))<=2);
    const facts=()=>hud.locator('.quick-frame [data-fact]:not(.withdrawn)').evaluateAll(els=>els.map(e=>e.dataset.fact));
    assert.deepEqual(await facts(),['allies','opponents']);
    assert.equal(await hud.locator('.overlay-shell').count(),0);
    await probe.evaluate(p=>p.trim());
    await until(s=>s.events.some(e=>e[0]===3));
    assert.deepEqual(await facts(),['allies']);
    assert.equal(await hud.locator('.quick-frame [data-fact="opponents"]').evaluate(e=>getComputedStyle(e).visibility),'hidden');
    if(process.env.LEAGUEPINGO_U3_CAPTION==='resident'){
      // Check file-origin storage sharing without touching user preferences.
      const key='caption-smoke-'+Date.now();
      try {
        await main.evaluate(k=>localStorage.setItem(k,'10'),key);
        assert.equal(await hud.evaluate(k=>localStorage.getItem(k),key),'10');
      } finally {
        await main.evaluate(k=>localStorage.removeItem(k),key);
      }
      await probe.evaluate(p=>{p.live(true);p.release();});
      const caption=hud.locator('.u3-caption');
      await caption.waitFor({timeout:2000});
      assert.match(await caption.innerText(),/00:17/);
      const anchored=await probe.evaluate(p=>p.geometry());
      const text=await caption.boundingBox();
      assert.ok(Math.abs(anchored.bounds.x+text.x-area.x-area.width*.014)<=2);
      assert.ok(Math.abs(anchored.bounds.y+text.y-area.y-area.height*.19)<=2);
      assert.ok((await status()).focused);
      await probe.evaluate(p=>p.live(false));
    } else await probe.evaluate(p=>p.release());
    await until(s=>!s.visible);
    await probe.evaluate(p=>p.press(3,1200));
    await shown(2);
    await until(s=>!s.visible);
    await probe.evaluate(p=>{p.release();p.press(4);});
    await shown(3);
    const focus=await hud.locator('.quick-frame').innerText();
    assert.match(focus,/阿狸.*黑马候选/s);
    assert.match(focus,/保持零阵亡/);
    assert.ok((await status()).focused);
    await probe.evaluate(p=>p.blur());
    const last=await until(s=>!s.visible);
    assert.ok(last.focused,JSON.stringify(last));
    assert.deepEqual(last.events.filter(e=>typeof e==='string'),['show','show','show']);
    console.log('PASS: hidden Vue ACK before show, stale release, trim, expiry, focus and target loss.');
  } finally {
    await probe.evaluate(p=>p.cleanup());
    await probe.dispose();
  }
};

// Pass the same fixture through the host validator on non-Windows CI.
// Later presses follow live snapshots 900001 and 900002 above.
function quickPackets(){
  return [1,2,3,4].map(press=>({
    generation:1,liveSeq:press<=2?900000:900002+press,press,buildUntil:0,start:121,end:241,
    rows:press===4?{allies:'push:103sb,99',opponents:'push:22',feedback:'clean',self:'4 / 0',share:'75%',levels:'+4 : +1',kills:'6 : 2'}:{allies:'push:103sb',opponents:'push:22'}
  }));
}
module.exports.quickPackets=quickPackets;

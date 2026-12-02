// Real compiled Vue entries with the sandbox bridge contract, no Wails runtime
// and no network/API calls. Native window behaviour has a separate smoke test.
const assert=require('node:assert/strict');
const fs=require('node:fs/promises');
const path=require('node:path');
const {chromium}=require('playwright');

async function run() {
  const browser=await chromium.launch({headless:true,executablePath:process.env.BROWSER_EXECUTABLE});
  try {
    for(const entry of ['index.html','hud.html?view=companion']) {
      const context=await browser.newContext({viewport:{width:1280,height:800}});
      const page=await context.newPage(),errors=[],calls=[],urls=[];
      const snapshot={connected:false,connectionId:0,generation:1,selfKey:'',phase:'None',stage:'idle',gameId:0,region:'',updatedAt:'2026-12-02T00:00:00Z',participants:[]};
      const overlay={revision:1,visible:false,mode:'hidden',pinned:true,shortcut:'Ctrl+Shift+P',sidebarEnabled:true,previewEnabled:true,sidebarWidth:320};
      const info={version:'0.2.0-dev',commit:'synthetic',shortcut:'Ctrl+Shift+P',holdKey:'Backquote',holdEnabled:true,sidebarEnabled:true,previewEnabled:true,sidebarWidth:320,guidesEnabled:false,requests:{}};
      page.on('pageerror',error=>errors.push(error.message));
      await page.exposeFunction('testCall',async(method,args)=>{
        calls.push({method,args});
        const results={Snapshot:snapshot,OverlayStatus:overlay,Info:info,GuideStatus:{revision:0,status:'idle',query:{}},AutoAcceptStatus:{revision:0,status:'off'},PostGameStatus:{revision:0,status:'off'},UpdateStatus:{status:'unavailable',currentVersion:info.version},AuxiliaryReady:null};
        assert.ok(Object.hasOwn(results,method),'unexpected method '+method);
        return {ok:true,value:results[method]};
      });
      await page.addInitScript(()=>{
        const listeners=new Set();
        window.testCalls=[];
        window.leaguepingo={call:(method,args)=>{window.testCalls.push(method);return window.testCall(method,args);},cancel:()=>{},control:async action=>['IsFocused','IsMaximised'].includes(action)?false:undefined,subscribe:fn=>{listeners.add(fn);return()=>listeners.delete(fn);}};
        window.testEmit=(name,data)=>{for(const listener of listeners)listener({name,data});};
      });
      await page.route('**/*',async route=>{
        const url=new URL(route.request().url());urls.push(url.href);
        assert.equal(url.origin,'http://127.0.0.1:43211');
        assert.equal(url.pathname.includes('wails'),false);
        const file=path.resolve(__dirname,'../dist-electron','.'+decodeURIComponent(url.pathname));
        assert.ok(file.startsWith(path.resolve(__dirname,'../dist-electron')+path.sep));
        const contentType=file.endsWith('.js')?'text/javascript':file.endsWith('.css')?'text/css':file.endsWith('.png')?'image/png':file.endsWith('.jpg')?'image/jpeg':'text/html';
        await route.fulfill({body:await fs.readFile(file),contentType});
      });
      await page.goto('http://127.0.0.1:43211/'+entry);
      await page.waitForSelector(entry.startsWith('index')?'.desktop-app':'.overlay-shell');
      if(entry.startsWith('index')) {
        await page.evaluate(()=>window.testEmit('leaguepingo:sleep',true));
        assert.equal(await page.locator('html').getAttribute('data-sleep'),'true');
        await page.evaluate(()=>window.testEmit('leaguepingo:sleep',false));
        assert.equal(await page.locator('html').getAttribute('data-sleep'),'false');
        assert.ok(calls.some(value=>value.method==='Snapshot'));
      } else {
        await page.waitForFunction(()=>window.testCalls.includes('AuxiliaryReady'));
        assert.equal(await page.locator('.overlay-head').evaluate(el=>getComputedStyle(el).getPropertyValue('--wails-draggable').trim()),'drag');
        assert.equal(await page.locator('body').evaluate(el=>getComputedStyle(el).backgroundColor),'rgba(0, 0, 0, 0)');
        assert.ok(calls.some(value=>value.method==='AuxiliaryReady'));
        await page.evaluate(state=>window.testEmit('leaguepingo:overlay',{...state,revision:2,mode:'sidebar'}),overlay);
        await page.waitForSelector('.client-sidebar');
      }
      assert.deepEqual(errors,[]);assert.ok(urls.length>1);await context.close();
    }
    console.log('PASS: compiled Electron main/HUD and sidebar, bridge-only calls, sleep and CSP.');
  } finally {await browser.close();}
}
run().catch(error=>{console.error(error);process.exitCode=1;});

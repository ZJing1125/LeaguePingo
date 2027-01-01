// Optional local evidence only; callers provide synthetic bridges, never accounts.
const fs=require('node:fs/promises');
async function saveUIArtifact(page,prefix,name,freeze=false){
 if(!prefix)return;
 await page.screenshot({path:`${prefix}-${name}.png`});
 if(!freeze)return;
 const html=await page.evaluate(()=>{
  const css=[...document.styleSheets].map(sheet=>{try{return [...sheet.cssRules].map(rule=>rule.cssText).join('\n');}catch{return '';}}).join('\n');
  const root=document.documentElement.cloneNode(true);
  root.querySelectorAll('script,link[rel="stylesheet"],link[rel="modulepreload"]').forEach(el=>el.remove());
  const style=document.createElement('style');style.textContent=css;root.querySelector('head').append(style);
  return '<!doctype html>'+root.outerHTML;
 });
 await fs.writeFile(`${prefix}-${name}.html`,html.replace(/https?:\/\/127\.0\.0\.1:\d+/g,'').replaceAll('/assets/','/frontend/dist/assets/').replaceAll('/brand/','/frontend/public/brand/'));
}
module.exports={saveUIArtifact};

// Exercise the actual compiled host tree at each desktop breakpoint.
module.exports.checkLayouts=async function(page,selector,children=''){
 const assert=require('node:assert/strict');
 const size=page.viewportSize();
 const previous=await page.evaluate(()=>[document.documentElement.dataset.theme,document.querySelector('.workbench')?.dataset.lpTheme,matchMedia('(prefers-reduced-motion: reduce)').matches]);
 await page.emulateMedia({reducedMotion:'reduce'});
 for(const theme of ['dark','light']) {
  await page.evaluate(t=>{
   document.documentElement.dataset.theme=t;
   const shell=document.querySelector('.workbench');
   if(shell)shell.dataset.lpTheme=t;
  },theme);
  for(const [width,height] of [[1280,800],[1000,720],[880,680]]){
   await page.setViewportSize({width,height});
   const metrics=await page.locator(selector).first().evaluate((root,children)=>{
    const boxes=[root,...(children?root.querySelectorAll(children):[])];
    const style=getComputedStyle(root);
    const luminance=key=>{
     const hex=style.getPropertyValue(key).trim().slice(1);
     const rgb=(hex.length===3?hex.replace(/./g,'$&$&'):hex).match(/../g).map(x=>parseInt(x,16)/255);
     return rgb.reduce((y,c,i)=>y+[.2126,.7152,.0722][i]*(c<=.04045?c/12.92:((c+.055)/1.055)**2.4),0);
    };
    const bg=luminance('--lp-solid');
    const faint=['--lp-brand','--lp-gold','--lp-enemy','--lp-muted'].filter(key=>{
     const fg=luminance(key);
     return (Math.max(bg,fg)+.05)/(Math.min(bg,fg)+.05)<4.5;
    });
    const moving=[...root.querySelectorAll('button')].some(button=>{
     const css=getComputedStyle(button);
     return css.transitionProperty.split(', ').some((p,i)=>['transform','all'].includes(p) && parseFloat(css.transitionDuration.split(', ')[i]||css.transitionDuration)>0);
    });
    return {visible:root.clientWidth>0,faint,moving,missing:['--lp-gold','--lp-brand','--panel','--border','--accent'].filter(k=>!style.getPropertyValue(k)),
     clipped:boxes.filter(e=>e.clientWidth && e.scrollWidth>e.clientWidth+1).map(e=>[e.className,e.clientWidth,e.scrollWidth])};
   },children);
   assert.deepEqual(metrics,{visible:true,faint:[],moving:false,missing:[],clipped:[]},selector+' '+theme+' '+width+' '+JSON.stringify(metrics));
   if(process.env.LAYOUT_SHOTS){
    await page.locator(selector).first().evaluate(el=>el.scrollIntoView({block:'center',behavior:'instant'}));
    await page.screenshot({path:process.env.LAYOUT_SHOTS+'-'+selector.split(' ').at(-1)+'-'+theme+width+'.png'});
   }
  }
 }
 await page.setViewportSize(size);
 await page.evaluate(([theme,lp])=>{
  if(theme)document.documentElement.dataset.theme=theme;else delete document.documentElement.dataset.theme;
  const shell=document.querySelector('.workbench');
  if(shell)shell.dataset.lpTheme=lp;
 },previous);
 await page.emulateMedia({reducedMotion:previous[2]?'reduce':'no-preference'});
};

import {createRequire} from 'node:module'
import {readFile} from 'node:fs/promises'
import assert from 'node:assert/strict'

const {chromium}=createRequire(new URL('../../frontend/package.json',import.meta.url))('playwright')
const browser=await chromium.launch({executablePath:process.env.CHROMIUM_PATH||undefined})
const html=await readFile(new URL('13-layout.html',import.meta.url),'utf8')
let count=0
try {
 for(const scale of [1,1.25,1.5]){
  const page=await browser.newPage({deviceScaleFactor:scale})
  await page.setContent(html)
  const card=page.locator('#field button').first()
  const bounds=()=>page.evaluate(()=>{
   const rect=el=>el.getBoundingClientRect()
   const base=rect(document.querySelector('#field'))
   const cards=[...document.querySelectorAll('#field button')]
   const others=[...document.querySelectorAll('.mark')]
   const overlap=(a,b)=>a.left<b.right&&a.right>b.left&&a.top<b.bottom&&a.bottom>b.top
   return cards.every(el=>{
    const b=rect(el)
    return b.left>=base.left&&b.top>=base.top&&b.right<=base.right&&b.bottom<=base.bottom&&
      getComputedStyle(el).visibility==='visible'&&el.scrollWidth<=el.clientWidth&&
      [...cards,...others].every(other=>other===el||!overlap(b,rect(other)))
   })
  })
  assert.ok(await card.isDisabled())
  await page.click('#lock')
  for(const [width,height] of [[1280,720],[1920,1080],[2560,1080]]){
   await page.setViewportSize({width,height})
   for(const index of [0,1,2]){
    await page.selectOption('#preset',{index})
    for(const zoom of [80,100,130]){
     await page.locator('#zoom').evaluate((el,value)=>{
      el.value=value
      el.dispatchEvent(new Event('input'))
     },zoom)
     assert.ok(await bounds(),JSON.stringify({scale,width,index,zoom}))
     count++
    }
   }
  }
  await page.click('#reset')
  const before=await card.boundingBox()
  await page.mouse.move(before.x+10,before.y+10)
  await page.mouse.down()
  await page.mouse.move(0,0,{steps:5})
  await page.mouse.up()
  const field=await page.locator('#field').boundingBox()
  const moved=await card.boundingBox()
  assert.equal(moved.x,field.x)
  assert.equal(moved.y,field.y)
  await card.press('ArrowRight')
  assert.equal((await card.boundingBox()).x,field.x+1)
  await page.keyboard.press('Escape')
  assert.ok(await card.isDisabled())
  assert.equal(await card.evaluate(el=>getComputedStyle(el).pointerEvents),'none')
  await page.setViewportSize({width:1280,height:720})
  await page.evaluate(()=>new Promise(resolve=>requestAnimationFrame(()=>requestAnimationFrame(resolve))))
  assert.ok(await bounds())
  await page.click('#lock')
  await page.evaluate(()=>window.dispatchEvent(new Event('blur')))
  assert.ok(await card.isDisabled())
  await page.close()
 }
 // Use a mock origin for browser storage. No network requests.
 const page=await browser.newPage({viewport:{width:1280,height:720}})
 await page.route('**/*',route=>route.fulfill({contentType:'text/html',body:html}))
 await page.goto('https://layout.invalid/')
 const first=page.locator('#field button').first()
 const warning=page.locator('#warning')
 const moveTo=async target=>{
  const from=await first.boundingBox()
  const to=await page.locator(target).boundingBox()
  await page.mouse.move(from.x+5,from.y+5)
  await page.mouse.down()
  await page.mouse.move(to.x+6,to.y+6,{steps:4})
  await page.mouse.up()
 }
 await page.click('#lock')
 await moveTo('.map')
 assert.match(await warning.innerText(),/小地图/)
 await moveTo('#field button:nth-of-type(2)')
 assert.match(await warning.innerText(),/组件重叠/)
 const custom=await first.boundingBox()
 await page.click('#game')
 assert.ok(await first.isDisabled())
 assert.ok(await page.isDisabled('#lock'))
 assert.ok(await page.isDisabled('#mode'))
 assert.equal(await warning.innerText(),'')
 assert.deepEqual(await first.boundingBox(),custom)
 await page.click('#game')
 await page.selectOption('#mode','hex')
 assert.ok(await page.locator('#field button').nth(1).isHidden())
 assert.doesNotMatch(await page.locator('#field').innerText(),/小龙|中娅/)
 await page.click('#lock')
 await page.selectOption('#preset',{index:2})
 await page.locator('#zoom').press('ArrowRight')
 await page.selectOption('#mode','rift')
 assert.deepEqual(await first.boundingBox(),custom)
 await page.reload()
 assert.ok(await first.isDisabled())
 assert.deepEqual(await first.boundingBox(),custom)
 await page.selectOption('#mode','hex')
 assert.equal(await page.locator('#zoom').inputValue(),'105')
 assert.equal(await page.locator('#preset').evaluate(el=>el.selectedIndex),2)
 await page.evaluate(()=>localStorage.setItem('leaguepingo.layout-demo.v1.rift','{"positions":null}'))
 await page.reload()
 assert.equal(await page.locator('#preset').evaluate(el=>el.selectedIndex),0)
 assert.equal(await page.locator('#zoom').inputValue(),'100')
 await page.close()
 console.log('warnings, game lock, per-mode storage, reload and invalid data fallback passed')
 console.log(count,'preset combinations passed; drag, keyboard, lock, resize and blur passed')
} finally {await browser.close()}

// Offline geometry experiment. The fixed strip is a test fixture, not a product layout.
import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import { createRequire } from 'node:module'

const { chromium } = createRequire(new URL('../../frontend/package.json', import.meta.url))('playwright')
const browser = await chromium.launch({ executablePath: process.env.CHROMIUM_PATH || undefined })
try {
  for (const scale of [1, 1.25, 1.5]) {
    const page = await browser.newPage({
      viewport: { width: 1280, height: 800 }, deviceScaleFactor: scale, reducedMotion: 'no-preference'
    })
    await page.setContent(await readFile(new URL('05-hud-prototype.html', import.meta.url), 'utf8'))
    for (const narrow of [true, false]) {
      const result = await page.evaluate(narrow => {
        const byId = id => document.getElementById(id)
        const hud = byId('hud')
        byId('size').selectedIndex = narrow ? 1 : 0
        const target = byId('item').options[0]
        const original = target.text
        const heights = []
        for (const label of [original, original.repeat(12)]) {
          target.text = label
          byId('size').dispatchEvent(new Event('change'))
          heights.push(hud.querySelector('.line').getBoundingClientRect().height)
        }
        target.text = original
        return { width: hud.clientWidth, heights }
      }, narrow)
      console.log('M2 quick view', scale, result)

      // Isolate a compact, already visible area from the manual roster.
      const changes = await page.evaluate(narrow => {
        const root = document.createElement('div')
        root.style.cssText = 'position:fixed;top:12px;left:12px;width:360px;height:32px;display:grid;grid-template-columns:100px 1fr 64px;overflow:clip;contain:paint;pointer-events:none;background:#101523'
        root.style.width = narrow ? '320px' : '400px'
        document.body.append(root)
        document.getElementById('hold').focus()
        const cells = Array.from({length: 3}, () => {
          const cell = document.createElement('span')
          cell.style.cssText = 'min-width:0;white-space:nowrap;overflow:hidden;text-overflow:ellipsis;line-height:32px'
          root.append(cell)
          return cell
        })
        const before = document.activeElement
        const geometry = () => JSON.stringify([root,...cells].map(el => el.getBoundingClientRect().toJSON()))
        const bounds = geometry()
        const states = [
          ['均势','中娅沙漏','00:48'],
          ['小幅优势','灭世者的死亡之帽'.repeat(12),'00:47'],
          ['明显劣势','重大事件'.repeat(24),'00:46'],
          ['未知','','—'],
          ['均势','自身状态',''],
          ['均势','急速与移速'.repeat(10),'']
        ]
        let clipped = 0
        for (const values of states) {
          cells.forEach((cell,i) => { cell.textContent = values[i] })
          if (geometry() !== bounds || document.activeElement !== before ||
              root.getAnimations({subtree:true}).length || getComputedStyle(root).pointerEvents !== 'none')
            throw new Error('automatic update moved, focused, animated or intercepted input')
          if (root.contains(document.elementFromPoint(25,25)) ||
              [cells[0], cells[2]].some(cell => cell.scrollWidth > cell.clientWidth))
            throw new Error('input intercepted or primary text clipped')
          if (cells[1].scrollWidth > cells[1].clientWidth) clipped++
        }
        root.remove()
        return { width: root.style.width, clipped, total: states.length }
      }, narrow)
      assert.ok(changes.clipped >= 3)
      console.log('reserved strip', scale, changes)
    }
    await page.close()
  }
} finally {
  await browser.close()
}

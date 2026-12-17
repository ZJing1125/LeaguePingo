import { createApp } from 'vue'
import './companion.css'
import './host.css'
import { hostBridge } from './hostBridge'
import { hostSleeping } from './hostActivity'

// Auxiliary windows do not initialise home queries, player tabs or browsers.
const params = new URLSearchParams(location.search)
const auxiliary = location.pathname.endsWith('/hud.html') || ['companion', 'overlay'].includes(params.get('view') || '')
const v2 = params.get('v2') === '1'
if (v2) document.documentElement.dataset.ui = 'v2'
if (hostBridge()) {
  document.documentElement.dataset.host = 'electron'
  document.documentElement.dataset.window = auxiliary ? 'hud' : 'main'
  hostSleeping.value = auxiliary
  document.documentElement.dataset.sleep = hostSleeping.value ? 'true' : 'false'
  hostBridge()!.subscribe(event => {
    if (event.name === 'leaguepingo:sleep') {
      hostSleeping.value = event.data === true
      document.documentElement.dataset.sleep = hostSleeping.value ? 'true' : 'false'
    }
  })
}
// Keep each import in its own loader. A conditional import expression can be
// merged by Rolldown before Vite associates the two different CSS bundles.
const screens = Object.freeze({
  main: () => import('./App.vue'),
  hud: () => import('./AuxiliaryApp.vue'),
  v2Main: () => import('./v2/DesktopWorkbenchApp.vue'),
  v2Hud: () => import('./v2/HudCompanionApp.vue'),
})
const target = v2 ? (auxiliary ? 'v2Hud' : 'v2Main') : (auxiliary ? 'hud' : 'main')
screens[target]().then(({ default: component }) => createApp(component).mount('#app'))

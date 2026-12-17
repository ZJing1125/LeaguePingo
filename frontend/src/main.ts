import { createApp } from 'vue'
import './companion.css'
import './host.css'
import { hostBridge } from './hostBridge'
import { hostSleeping } from './hostActivity'

// Auxiliary windows do not initialise home queries, player tabs or browsers.
const auxiliary = location.pathname.endsWith('/hud.html') || ['companion', 'overlay'].includes(new URLSearchParams(location.search).get('view') || '')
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
})
screens[auxiliary ? 'hud' : 'main']().then(({ default: component }) => createApp(component).mount('#app'))

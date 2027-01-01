<script setup lang="ts">
import { ref } from "vue";
import type { Voice } from "../../bindings/leaguepingo/internal/settings/models";
import { ConfigureVoice, MuteVoice, PreviewVoice } from "../apiClient";
import { errorMessage } from "../presentation";
import { canPreview, categories, permissions, togglePermission } from "../voiceSettings";
import { uiText } from "../uiText";

const props = defineProps<{ config: Voice }>();
const emit = defineEmits<{ saved: [config: Voice] }>();
const copy = uiText.voice;
const busy = ref(false), playing = ref(false), error = ref("");
let revision = 0;

async function save(next: Voice) {
  if (busy.value) return;
  revision++;
  busy.value = true;
  error.value = "";
  try {
    const result = await (next.muted !== props.config.muted ? MuteVoice(next.muted) : ConfigureVoice(next));
    emit("saved", result);
  } catch (cause) { error.value = errorMessage(cause); }
  finally { busy.value = false; }
}
async function preview() {
  const current = ++revision;
  playing.value = true;
  error.value = "";
  try { await PreviewVoice(); }
  catch (cause) { if (revision === current) error.value = errorMessage(cause); }
  finally { playing.value = false; }
}
</script>
<template>
  <section class="voice" :aria-label="copy.title">
    <h2>{{ copy.title }}</h2>
    <div class="tools">
      <label><input type="checkbox" :checked="config.enabled" :disabled="busy" @change="save({...config,enabled:!config.enabled})" />{{ copy.enabled }}</label>
      <label><input type="checkbox" :checked="config.muted" :disabled="busy" @change="save({...config,muted:!config.muted})" />{{ copy.muted }}</label>
      <label>{{ copy.volume }} {{ config.volume }}
        <input type="range" min="0" max="100" :value="config.volume" :disabled="busy"
          @change="save({...config,volume:($event.target as HTMLInputElement).valueAsNumber})" />
      </label>
      <button class="secondary" type="button" :disabled="busy || playing || !canPreview(config)" @click="preview">{{ playing ? copy.playing : copy.preview }}</button>
    </div>
    <p class="muted">{{ copy.help }}</p>
    <div class="rules">
      <span>{{ copy.category }}</span><span v-for="key in permissions" :key="key">{{ copy[key] }}</span>
      <template v-for="key in categories" :key="key">
        <span>{{ copy[key] }}</span>
        <label v-for="flag in permissions" :key="flag">
          <input type="checkbox" :checked="config[key][flag]" :aria-label="copy[key]+copy[flag]"
            :disabled="busy || (flag !== 'enabled' && !config[key].enabled)" @change="save(togglePermission(config,key,flag))" />
        </label>
      </template>
    </div>
    <p v-if="error" class="error-banner" role="status">{{ error }}</p>
  </section>
</template>
<style scoped>
.voice { margin-block:16px; border-block:1px solid var(--border); padding-bottom:12px; }
.tools, .tools label { display:flex; align-items:center; gap:8px; flex-wrap:wrap; }
.tools { gap:12px; }
.voice input { accent-color:var(--accent); margin:0; }
.voice input[type=range] { width:90px; }
.rules { display:grid; align-items:center; text-align:center; font-size:12px; }
.rules span:first-child,.rules label + span { text-align:left; }
.rules label { display:grid; place-items:center; min-height:30px; }
.voice p { font-size:12px; line-height:1.6; }
.rules {grid-template-columns:minmax(76px,1.2fr) minmax(44px,.7fr) repeat(2,minmax(58px,1fr));border:1px solid var(--border);border-radius:8px}
.rules > * {padding:5px;min-width:0;box-sizing:border-box}
.rules > :nth-child(-n+4) {background:var(--raised);color:var(--text);font-weight:600}
.rules > :nth-child(n+5) {border-top:1px solid var(--border);height:100%;align-content:center}
.rules label:has(input:enabled) {cursor:pointer}
.rules label:has(input:enabled):hover {background:var(--hover)}
.tools label {flex-wrap:nowrap;white-space:nowrap}
</style>

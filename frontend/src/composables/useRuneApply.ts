import { computed, ref, watch } from 'vue';
import type { Snapshot } from '../../bindings/leaguepingo/internal/core/models';
import type { Guide } from '../../bindings/leaguepingo/internal/guides/models';
import { ApplyGuideRunes } from '../apiClient';
import { errorMessage } from '../errors';
import { matchMode } from '../matchMode';
import { uiText } from '../uiText';

export function useRuneApply(snapshot: () => Snapshot | null, guide: () => Guide | null | undefined) {
  const target = computed(() => {
    const s = snapshot(), g = guide();
    if (!s?.connected || !s.selfKey || s.phase !== 'ChampSelect' || !matchMode(s).runes || g?.runes?.length !== 9) return;
    const self = s.participants?.find(p => p.key === s.selfKey);
    const champion = self?.championId;
    if (!champion || champion !== g.query.champion || (self.championState === 'intent' && s.draftBans?.includes(champion))) return;
    return { champion, runes: g.runes, key: [s.connectionId, s.selfKey, s.gameId, s.queueId, champion, ...g.runes].join(':') };
  });
  const busy = ref(false), applied = ref(false), failure = ref('');
  const label = computed(() => busy.value ? uiText.runeApply.busy : applied.value ? uiText.runeApply.done : uiText.runeApply.apply);
  let active: ReturnType<typeof ApplyGuideRunes> | undefined;
  watch(() => target.value?.key, () => {
    void active?.cancel();
    active = undefined;
    busy.value = applied.value = false;
    failure.value = '';
  }, { flush: 'sync' });

  async function apply() {
    if (busy.value || !target.value) return;
    busy.value = true;
    applied.value = false;
    failure.value = '';
    const call = active = ApplyGuideRunes(target.value.champion, [...target.value.runes]);
    try {
      await call;
      if (active === call) applied.value = true;
    } catch (err) {
      if (active === call) failure.value = errorMessage(err);
    } finally {
      if (active === call) {
        active = undefined;
        busy.value = false;
      }
    }
  }
  return { target, busy, label, failure, apply };
}

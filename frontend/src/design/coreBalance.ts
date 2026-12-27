import type { LiveSnapshot } from '../composables/useLiveGame';

type Focus = NonNullable<LiveSnapshot['focus']>;

// Compare verified conversions within a single team. A tie is not a lead.
// Opening candidates never enter the count, even next to confirmed cores.
export function coreBalance(focus: Focus, side: 'allies' | 'opponents') {
  const row = focus[side];
  const ids = row?.startsWith('push:')
    ? row.slice(5).split(',').filter(t => !t.includes('e')).map(t => parseInt(t,10)) : [];
  const routes = focus.push?.routes;
  let high = 0, leader = 0, own = false;
  for (const id of ids) {
    const route = routes?.find(r => r.championId === id);
    if (!route || route.structures + route.objectives < 2) return { count:0, leader:0, own:false };
    const n = route.structures + route.objectives;
    if (n > high) { high = n; leader = id; }
    else if (n === high) leader = 0;
  }
  if (ids.length && side==='allies') own = !!row?.slice(5).split(',').some(t => t.includes('s') && !t.includes('e'));
  return {count:ids.length,leader,own};
}

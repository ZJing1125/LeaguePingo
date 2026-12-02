// Explicit maintenance command; never fetches metadata during a match/build.
import { createHash } from 'node:crypto';
import { writeFile } from 'node:fs/promises';

const version = process.argv[2];
if (!/^\d{1,3}\.\d{1,3}\.\d{1,3}$/.test(version ?? '')) {
  throw new Error('Usage: node scripts/live-item-catalog.mjs <Data Dragon version>');
}
const source = `https://ddragon.leagueoflegends.com/cdn/${version}/data/zh_CN/item.json`;
const response = await fetch(source, { redirect: 'error', signal: AbortSignal.timeout(20_000) });
if (!response.ok) throw new Error(`Item catalog HTTP ${response.status}`);
const bytes = new Uint8Array(await response.arrayBuffer());
if (bytes.length > 4 << 20) throw new Error('Item catalog too large');
const raw = JSON.parse(new TextDecoder().decode(bytes));
if (raw.version !== version || !raw.data || Object.keys(raw.data).length < 100) {
  throw new Error('Unexpected item catalog');
}
const items = {};
for (const [id, item] of Object.entries(raw.data)) {
  if (!/^\d+$/.test(id) || !Number.isSafeInteger(item.gold?.total) || item.gold.total < 0 || typeof item.name !== 'string') {
    throw new Error('Invalid item');
  }
  items[id] = {
    name: item.name, total: item.gold.total,
    purchasable: !!item.name && item.gold.purchasable === true && item.inStore !== false,
    from: (item.from ?? []).map(Number),
    into: (item.into ?? []).map(Number),
    maps: Object.entries(item.maps ?? {}).filter(([, enabled]) => enabled).map(([map]) => Number(map)),
    ...(item.requiredChampion ? { requiredChampion: item.requiredChampion } : {}),
    ...(item.requiredAlly ? { requiredAlly: item.requiredAlly } : {}),
    ...(item.specialRecipe ? { specialRecipe: item.specialRecipe } : {}),
  };
}
// OP.GG slugs differ from Riot keys (WUKONG vs MonkeyKing, NUNU vs Nunu).
// Keep a versioned Riot mapping for the local API join instead of guessing.
const championSource = `https://ddragon.leagueoflegends.com/cdn/${version}/data/en_US/champion.json`;
const championResponse = await fetch(championSource, { redirect: 'error', signal: AbortSignal.timeout(20_000) });
if (!championResponse.ok) throw new Error(`Champion catalog HTTP ${championResponse.status}`);
const championBytes = new Uint8Array(await championResponse.arrayBuffer());
if (championBytes.length > 4 << 20) throw new Error('Champion catalog too large');
const championRaw = JSON.parse(new TextDecoder().decode(championBytes));
if (championRaw.version !== version || Object.keys(championRaw.data ?? {}).length < 150) throw new Error('Unexpected champions');
const champions = {};
for (const champion of Object.values(championRaw.data)) {
  if (!/^\d+$/.test(champion.key) || !/^[A-Za-z0-9]+$/.test(champion.id)) throw new Error('Invalid champion key');
  champions[champion.key] = champion.id;
}
const output = {
  version, source, sourceSha256: createHash('sha256').update(bytes).digest('hex'),
  championSource, championSourceSha256: createHash('sha256').update(championBytes).digest('hex'), champions, items,
};
await writeFile(new URL('../internal/livegame/items.json', import.meta.url), `${JSON.stringify(output)}\n`);
console.log(`Item catalog ${version}: ${Object.keys(items).length} public items`);

// Read-only maintenance tool. No downloads in builds or during games.
import { createHash } from 'node:crypto';
import { readFile } from 'node:fs/promises';
import { catalogChanges } from './catalog-changes.mjs';

const bundled = JSON.parse(await readFile(new URL('../internal/livegame/items.json', import.meta.url)));
const base = 'https://ddragon.leagueoflegends.com/';
async function get(path, expected) {
  const response = await fetch(base + path, { redirect: 'error', signal: AbortSignal.timeout(20000) });
  if (!response.ok) throw Error(path + ' HTTP ' + response.status);
  const bytes = await response.arrayBuffer();
  if (bytes.byteLength > 4 * 1024 * 1024) throw Error('Oversized catalog');
  const digest = createHash('sha256').update(new Uint8Array(bytes)).digest('hex');
  if (expected && digest !== expected) throw Error('Source drift: ' + path);
  return JSON.parse(new TextDecoder().decode(bytes));
}
async function catalog(version, file, expected) {
  if (!/^\d{1,3}\.\d{1,3}\.\d{1,3}$/.test(version)) throw Error('Invalid version');
  const raw = await get('cdn/' + version + '/data/' + file + '.json', expected);
  if (raw.version !== version || Object.keys(raw.data ?? {}).length < 100) throw Error('Invalid catalog');
  return raw.data;
}
const target = process.argv[2] ?? (await get('api/versions.json'))[0];
const report = { from: bundled.version, to: target };
for (const [file, hash] of [['zh_CN/item', bundled.sourceSha256], ['en_US/champion', bundled.championSourceSha256]]) {
  const before = await catalog(bundled.version, file, hash);
  const after = target === bundled.version ? before : await catalog(target, file);
  report[file] = catalogChanges(file, before, after);
}
console.log(JSON.stringify(report, null, 2));
if (target !== bundled.version) process.exitCode = 2;

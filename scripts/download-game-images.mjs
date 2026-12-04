// Download the game artwork listed in the repo's manifests, verifying SHA-256.
//
// Explicit maintenance / build step. Never run at application startup or in a
// match. The Riot artwork itself is NOT committed to the repo; only the
// manifests (JSON, with URLs + SHA-256) live in the repo. Run this before a
// build (CI does it as a pre-build step) so Vite can bundle the images.
//
// Idempotent: a file already present with a matching SHA-256 is skipped.
// Portraits have no committed manifest yet, so this script builds one
// (portraits/manifest.json) from catalog.json on first run.
//
// Usage: node scripts/download-game-images.mjs
import { mkdir, readFile, writeFile } from 'node:fs/promises'
import { createHash } from 'node:crypto'
import { fileURLToPath } from 'node:url'

const root = new URL('../frontend/src/assets/game/', import.meta.url)
const readJson = async (path) => JSON.parse(await readFile(new URL(path, root), 'utf8'))
const sha256 = (bytes) => createHash('sha256').update(bytes).digest('hex')

async function download(url, limitBytes) {
  const response = await fetch(url, { signal: AbortSignal.timeout(60000) })
  if (!response.ok) throw Error(`Download failed ${response.status}: ${url}`)
  const bytes = Buffer.from(await response.arrayBuffer())
  if (bytes.length > limitBytes) throw Error(`Resource size limit exceeded: ${url}`)
  return bytes
}

async function fetchImage(url, dest, expectedSha, limitBytes, magic) {
  const bytes = await download(url, limitBytes)
  if (magic && !bytes.subarray(0, magic.length).equals(magic)) throw Error(`Unexpected file type: ${url}`)
  const actual = sha256(bytes)
  if (expectedSha && actual !== expectedSha) throw Error(`SHA-256 mismatch: ${url}\n  expected ${expectedSha}\n  actual   ${actual}`)
  await mkdir(new URL('.', dest), { recursive: true })
  await writeFile(dest, bytes)
  return { bytes: bytes.length, sha256: actual }
}

const PNG = Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a])
const JPG = Buffer.from([0xff, 0xd8])

let total = 0
const counts = {}

// 1. Sprite sheets (from catalog.json; URLs are versioned Data Dragon paths).
const catalog = await readJson('catalog.json')
const sprites = Object.keys(catalog.sheets)
for (const sprite of sprites) {
  const dest = new URL(sprite, root)
  const expected = catalog.sheets[sprite].sha256
  const file = await readFile(dest).catch(() => null)
  if (file && sha256(file) === expected) continue
  const url = `https://ddragon.leagueoflegends.com/cdn/${catalog.version}/img/sprite/${sprite}`
  await fetchImage(url, dest, expected, 8 * 1024 * 1024, PNG)
  total++
}
counts.sprites = sprites.length

// 2. Analysis rune art + minimap (analysis/manifest.json, direct URLs).
const analysis = await readJson('analysis/manifest.json')
for (const [id, entry] of Object.entries(analysis.images)) {
  const dest = new URL(`analysis/${id}.png`, root)
  const file = await readFile(dest).catch(() => null)
  if (file && sha256(file) === entry.sha256) continue
  await fetchImage(entry.url, dest, entry.sha256, 2 * 1024 * 1024, PNG)
  total++
}
counts.analysis = Object.keys(analysis.images).length

// 3. Champion splashes (splashes/manifest.json, direct URLs).
const splashes = await readJson('splashes/manifest.json')
for (const [id, entry] of Object.entries(splashes.images)) {
  const dest = new URL(`splashes/${id}.jpg`, root)
  const file = await readFile(dest).catch(() => null)
  if (file && sha256(file) === entry.sha256) continue
  await fetchImage(entry.url, dest, entry.sha256, 2 * 1024 * 1024, JPG)
  total++
}
counts.splashes = Object.keys(splashes.images).length

// 4. Ranked emblems (ranks/manifest.json; source is a ZIP archive, members
// are addressed with a #fragment). Download the ZIP once, extract with
// Python's stdlib zipfile (the repo already uses Python for the sync
// scripts), verify each member's SHA-256.
const ranks = await readJson('ranks/manifest.json')
const rankEntries = Object.entries(ranks.images)
const rankZipUrl = rankEntries[0][1].url.split('#')[0]
const needRanks = []
for (const [tier, entry] of rankEntries) {
  const dest = new URL(`ranks/${tier}.png`, root)
  const file = await readFile(dest).catch(() => null)
  if (file && sha256(file) === entry.sha256) continue
  needRanks.push([tier, entry, dest])
}
if (needRanks.length > 0) {
  const zipBytes = await download(rankZipUrl, 80 * 1024 * 1024)
  const zipPath = new URL('ranks/.download.zip', root)
  await mkdir(new URL('ranks/', root), { recursive: true })
  await writeFile(zipPath, zipBytes)
  const { execFile } = await import('node:child_process')
  const { promisify } = await import('node:util')
  const execFileAsync = promisify(execFile)
  const wanted = JSON.stringify(Object.fromEntries(needRanks.map(([tier, entry]) => [tier, { member: entry.url.split('#')[1], sha256: entry.sha256 }])))
  const py = [
    'import json,sys,hashlib,zipfile',
    'from pathlib import Path',
    'wanted=json.loads(sys.argv[1])',
    'root=Path(sys.argv[2])',
    'z=zipfile.ZipFile(root/".download.zip")',
    'for tier,info in wanted.items():',
    '    data=z.read(info["member"])',
    '    assert data[:8]==bytes.fromhex("89504e470d0a1a0a"), "not PNG: "+info["member"]',
    '    assert hashlib.sha256(data).hexdigest()==info["sha256"], "SHA-256 mismatch: "+info["member"]',
    '    (root/(tier+".png")).write_bytes(data)',
    'print("extracted", len(wanted), "ranked emblems")',
  ].join('\n')
  // python3 on Linux/macOS, python on Windows runners.
  const runPython = async (args) => {
    try {
      return await execFileAsync('python3', args, { timeout: 60000 })
    } catch (err) {
      if (err?.code === 'ENOENT') return await execFileAsync('python', args, { timeout: 60000 })
      throw err
    }
  }
  await runPython(['-c', py, wanted, fileURLToPath(root) + 'ranks/'])
  const { rm } = await import('node:fs/promises')
  await rm(zipPath, { force: true })
  total += needRanks.length
}
counts.ranks = rankEntries.length

// 5. Stat shards (shards/manifest.json is flat: { id: { url, bytes, sha256 } }).
const shards = await readJson('shards/manifest.json')
for (const [id, entry] of Object.entries(shards)) {
  const dest = new URL(`shards/${id}.png`, root)
  const file = await readFile(dest).catch(() => null)
  if (file && sha256(file) === entry.sha256) continue
  await fetchImage(entry.url, dest, entry.sha256, 2 * 1024 * 1024, PNG)
  total++
}
counts.shards = Object.keys(shards).length

// 6. Champion portraits (no committed manifest; derive from catalog.json).
// Data Dragon loading art: cdn/img/champion/loading/<Name>_0.jpg, where
// <Name> is the champion "full" name without ".png". Build the manifest.
const portraitImages = {}
for (const [id, champion] of Object.entries(catalog.champions)) {
  const name = champion.full.replace(/\.png$/, '')
  if (!/^[A-Za-z0-9]+$/.test(name)) throw Error(`Invalid champion asset name: ${name}`)
  const url = `https://ddragon.leagueoflegends.com/cdn/img/champion/loading/${name}_0.jpg`
  const dest = new URL(`portraits/${id}.jpg`, root)
  const file = await readFile(dest).catch(() => null)
  let entry = null
  const existing = await readJson('portraits/manifest.json').catch(() => null)
  if (existing?.images?.[id]) entry = existing.images[id]
  if (file && entry && sha256(file) === entry.sha256) {
    portraitImages[id] = entry
    continue
  }
  const got = await fetchImage(url, dest, entry?.sha256 ?? null, 2 * 1024 * 1024, JPG)
  portraitImages[id] = { url, ...got }
  total++
}
await writeFile(
  new URL('portraits/manifest.json', root),
  JSON.stringify({ catalogVersion: catalog.version, source: 'Riot Games Data Dragon classic loading art', images: portraitImages }, null, 2) + '\n',
)
counts.portraits = Object.keys(portraitImages).length

console.log(`Downloaded/verified game images (downloaded ${total} new):`, JSON.stringify(counts))

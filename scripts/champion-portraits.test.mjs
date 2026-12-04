import { test } from "node:test";
import assert from "node:assert/strict";
import { readFile, readdir } from "node:fs/promises";
import { createHash } from "node:crypto";
import fs from 'node:fs';
import path from 'node:path';
import os from 'node:os';
import { execFileSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';

test('fresh clone ignores downloaded artwork but retains metadata/source visibility', t => {
  const directory = fs.mkdtempSync(path.join(os.tmpdir(),'leaguepingo-art-ignore-'));
  t.after(() => fs.rmSync(directory,{recursive:true,force:true}));
  const root = fileURLToPath(new URL('../',import.meta.url));
  fs.copyFileSync(path.join(root,'.gitignore'),path.join(directory,'.gitignore'));
  execFileSync('git',['init','-q'],{cwd:directory});
  const artwork=['champion0.png','analysis/8005.png','ranks/IRON.png','shards/5008.png','splashes/1.jpg','portraits/1.jpg'];
  const visible=['catalog.json','portraits/manifest.json','new-feature.ts'];
  for (const name of [...artwork,...visible]) {
    const file=path.join(directory,'frontend/src/assets/game',name);
    fs.mkdirSync(path.dirname(file),{recursive:true});fs.writeFileSync(file,'synthetic');
  }
  const status=execFileSync('git',['ls-files','--others','--exclude-standard'],{cwd:directory,encoding:'utf8'}).split(/\r?\n/);
  for (const name of artwork) assert.ok(!status.includes('frontend/src/assets/game/'+name),name);
  for (const name of visible) assert.ok(status.includes('frontend/src/assets/game/'+name),name);
});
test("packaged portraits match the supported champion catalog and integrity manifest", async () => {
  const root = new URL("../frontend/src/assets/game/", import.meta.url);
  const catalog = JSON.parse(await readFile(new URL("catalog.json", root)));
  const manifest = JSON.parse(
    await readFile(new URL("portraits/manifest.json", root)),
  );
  assert.equal(manifest.catalogVersion, catalog.version);
  assert.deepEqual(
    Object.keys(manifest.images).sort(),
    Object.keys(catalog.champions).sort(),
  );
  assert.equal(
    (await readdir(new URL("portraits/", root))).length,
    Object.keys(manifest.images).length + 1,
  );
  let total = 0;
  for (const [id, entry] of Object.entries(manifest.images)) {
    const bytes = await readFile(new URL(`portraits/${id}.jpg`, root));
    assert.equal(bytes.length, entry.bytes);
    assert.equal(bytes.readUInt16BE(0), 0xffd8);
    assert.equal(
      createHash("sha256").update(bytes).digest("hex"),
      entry.sha256,
    );
    assert.equal(
      entry.url,
      `https://ddragon.leagueoflegends.com/cdn/img/champion/loading/${catalog.champions[id].full.replace(/\.png$/, "")}_0.jpg`,
    );
    total += bytes.length;
  }
  assert(total < 12 * 1024 * 1024, "portrait bundle exceeds its size budget");
});

import { test } from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { checkHandoff, projectHandoff } from './check-handoff.mjs';

const block = `<!-- handoff:start -->
|优先级|任务|等级|依据|下一步|
|---|---|---|---|---|
|P0|R3.02 主流路线比较|L2|offline|test|
|P1|R3.03 动态出装|L3|ci|review|
<!-- handoff:end -->`;
const plan = block + '\n- [ ] **R3.02**\n- [ ] **R3.03**\n';
const home = 'intro\n' + block + '\nhistory L5\n';

test('handoff checks are read-only and explicit sync preserves surrounding history', t => {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'handoff-'));
  t.after(() => fs.rmSync(dir, { recursive: true, force: true }));
  fs.mkdirSync(path.join(dir, 'plans'));
  const file = path.join(dir, 'README.md');
  const stale = home.replace('L3', 'L4');
  fs.writeFileSync(file, stale);
  fs.writeFileSync(path.join(dir, 'plans/35-review-actions.md'), plan.replaceAll('\n','\r\n'));
  for (const name of ['PRODUCT_INTENT.md','ACCEPTANCE_CRITERIA.md']) fs.writeFileSync(path.join(dir,name), '# guide');
  assert.throws(() => checkHandoff(dir), /Stale/);
  assert.equal(fs.readFileSync(file, 'utf8'), stale);
  checkHandoff(dir, true);
  assert.equal(fs.readFileSync(file, 'utf8'), home);
  checkHandoff(dir);
});

test('reject missing, duplicate or out-of-order markers and malformed or inconsistent task rows', () => {
  for (const bad of [plan.replace('handoff:end','removed'), plan + block,
    plan.replace('handoff:start','handoff:end'), plan.replace('P0','P2'),
    plan.replace('R3.03','R3.02'), plan.replace('R3.02','R9.01'), plan + '- [ ] **R3.03**',
    plan.replace('L2','L6'), plan.replace('offline',' '), plan.replace('|test|','||'),
    plan.replace('[ ]','[x]'), plan.replace('L3','L4'), plan.replace('L2','L5')]) {
    assert.throws(() => projectHandoff(bad, home));
  }
  assert.throws(() => projectHandoff(plan, home + block));
  assert.throws(() => projectHandoff(plan, 'no destination'));
});

test('allow stage changes with the matching product acceptance checkbox', () => {
  for (const level of ['L0','L1','L2','L3','L4','L5']) {
    const updated = plan.replace('L2', level).replace('[ ]', level >= 'L4' ? '[x]' : '[ ]');
    assert.equal(projectHandoff(updated, home), home.replace('L2', level));
  }
});

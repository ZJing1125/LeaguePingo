// Only the current handoff table is mirrored. Historical records keep their original scope.
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const begin = '<!-- handoff:start -->';
const end = '<!-- handoff:end -->';

function section(text, name) {
  const start = text.indexOf(begin);
  const stop = text.indexOf(end);
  if (start < 0 || stop < start || text.lastIndexOf(begin) !== start || text.lastIndexOf(end) !== stop) {
    throw new Error(name + ': expected one ordered handoff:start / handoff:end pair');
  }
  return { start: start + begin.length, stop, body: text.slice(start + begin.length, stop) };
}

export function projectHandoff(plan, home) {
  const source = section(plan, '35-review-actions.md');
  const target = section(home, 'README.md');
  const [header, separator, ...rows] = source.body.trim().split(/\r?\n/);
  if (header !== '|优先级|任务|等级|依据|下一步|' || separator !== '|---|---|---|---|---|' || !rows.length) {
    throw new Error('Expected a nonempty five-column handoff table');
  }
  const tasks = [...plan.matchAll(/^- \[([ x])\] \*\*(R\d+\.\d+)\*\*/gm)];
  const seen = new Set();
  let last = 'P0';
  for (const row of rows) {
    const cells = row.split('|').map(v => v.trim());
    const [, priority, task, level, evidence, next] = cells;
    const id = task?.split(' ', 1)[0];
    if (cells.length !== 7 || cells[0] || cells[6] || !/^P[012]$/.test(priority) ||
        !/^L[0-5]$/.test(level) || !evidence || !next) throw new Error('Invalid handoff row: ' + row);
    if (priority < last) throw new Error('Priority out of order: ' + id);
    last = priority;
    const matches = tasks.filter(m => m[2] === id);
    if (matches.length !== 1 || seen.has(id)) throw new Error('Missing or duplicate task: ' + id);
    seen.add(id);
    if ((matches[0][1] === 'x') !== (level === 'L4' || level === 'L5')) {
      throw new Error(id + ': checkbox and acceptance level disagree');
    }
  }
  return home.slice(0, target.start) + source.body + home.slice(target.stop);
}

export function checkHandoff(dir, sync = false) {
  const file = path.join(dir, 'README.md');
  const read = name => fs.readFileSync(path.join(dir, name), 'utf8').replaceAll('\r\n', '\n');
  for (const name of ['PRODUCT_INTENT.md', 'ACCEPTANCE_CRITERIA.md']) {
    if (!read(name).trim()) throw new Error('Empty guide: ' + name);
  }
  const home = read('README.md');
  const expected = projectHandoff(read('plans/35-review-actions.md'), home);
  if (expected === home) return;
  if (!sync) throw new Error('Stale collab/README.md. Run node scripts/check-handoff.mjs --sync');
  fs.writeFileSync(file, expected);
}

if (process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  try {
    if (process.argv.length > 3 || (process.argv[2] && process.argv[2] !== '--sync')) {
      throw new Error('Usage: node scripts/check-handoff.mjs [--sync]');
    }
    checkHandoff(fileURLToPath(new URL('../collab/', import.meta.url)), process.argv[2] === '--sync');
    console.log('Handoff tables and acceptance checkboxes agree.');
  } catch (err) {
    console.error(err.message);
    process.exitCode = 1;
  }
}

import { spawnSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';
import path from 'node:path';
import { setTimeout as sleep } from 'node:timers/promises';

// Run only the locked installer's download. Never retry a partial extraction,
// failed checksum, native smoke test, packaging operation or publication.
export async function installRuntime(run, wait) {
  for (const delay of [0, 2000, 8000]) {
    if (delay) await wait(delay);
    const result = run();
    if (result.error) throw result.error;
    if (result.status === 0) return;
    if (result.status !== 1 || result.signal ||
        !/^TypeError: fetch failed\r?\n/.test(result.stderr) ||
        !result.stderr.includes('at async FetchDownloader.download (')) break;
  }
  throw new Error('Locked Electron runtime installation failed');
}

if (process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  await installRuntime(() => {
    const result = spawnSync(process.execPath, ['electron/node_modules/electron/install.js'], {
      encoding: 'utf8', stdio: ['ignore', 'inherit', 'pipe'],
    });
    if (result.stderr) process.stderr.write(result.stderr);
    return result;
  }, async delay => {
    console.warn('Electron download failed. Retrying in %d seconds.', delay / 1000);
    await sleep(delay);
  });
}

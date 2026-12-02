const { execFileSync } = require('node:child_process');
const { mkdtempSync, rmSync } = require('node:fs');
const { tmpdir } = require('node:os');
const { join, resolve } = require('node:path');

const directory = mkdtempSync(join(tmpdir(), 'leaguepingo-core-test-'));
try {
  const binary = join(directory, process.platform === 'win32' ? 'core.exe' : 'core');
  execFileSync('go', ['build', '-o', binary, './cmd/sidecar'], {
    cwd: resolve(__dirname, '..', '..'), stdio: 'inherit',
  });
  execFileSync(process.execPath, ['--test', resolve(__dirname, '..', 'dist', 'sidecar.test.js')], {
    stdio: 'inherit', env: { ...process.env, LP_TEST_CORE: binary },
  });
} finally {
  rmSync(directory, { recursive: true, force: true });
}

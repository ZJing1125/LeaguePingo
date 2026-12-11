const { execFileSync } = require('node:child_process');
const { mkdtempSync, rmSync, readdirSync } = require('node:fs');
const { tmpdir } = require('node:os');
const { join, resolve } = require('node:path');

const directory = mkdtempSync(join(tmpdir(), 'leaguepingo-core-test-'));
try {
  // Verify the profile prerequisite before launching a child whose stderr is
  // deliberately private. Full/race checks still run later via verify.sh.
  execFileSync('go',['test','./internal/profilelease','./internal/settingsmigration'],{
    cwd:resolve(__dirname,'..','..'),stdio:'inherit',
  });
  const binary = join(directory, process.platform === 'win32' ? 'core.exe' : 'core');
  execFileSync('go', ['build', '-o', binary, './cmd/sidecar'], {
    cwd: resolve(__dirname, '..', '..'), stdio: 'inherit',
  });
  const tests = readdirSync(resolve(__dirname, '..', 'dist')).filter(name => name.endsWith('.test.js')).map(name => resolve(__dirname, '..', 'dist', name));
  tests.push(resolve(__dirname,'package.test.cjs'),resolve(__dirname,'installer.test.cjs'),resolve(__dirname,'candidate-workspace.test.cjs'),resolve(__dirname,'update.test.cjs'));
  execFileSync(process.execPath, ['--test', ...tests], {
    stdio: 'inherit', env: { ...process.env, LP_TEST_CORE: binary, LEAGUEPINGO_OFFLINE_SMOKE: '1' },
  });
} finally {
  rmSync(directory, { recursive: true, force: true });
}

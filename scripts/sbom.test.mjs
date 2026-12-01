import { test } from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import os from 'node:os';
import { buildSBOM, generateSBOM, goPurl, npmPurl, parseGoMod, parsePackageLock } from './sbom.mjs';

test('go.mod require blocks parse to modules, replace blocks ignored', () => {
  const modules = parseGoMod(`module leaguepingo

go 1.26.11

require (
\tgithub.com/coder/websocket v1.8.15
\tgithub.com/wailsapp/wails/v3 v3.0.0-beta.29
\tgolang.org/x/sys v0.50.0 // indirect
)

replace github.com/example/old => github.com/example/new v2.0.0
`);
  assert.deepEqual(modules, [
    { name: 'github.com/coder/websocket', version: 'v1.8.15' },
    { name: 'github.com/wailsapp/wails/v3', version: 'v3.0.0-beta.29' },
    { name: 'golang.org/x/sys', version: 'v0.50.0' },
  ]);
  assert.deepEqual(parseGoMod('module x\n\nrequire github.com/single/mod v0.1.0\n'), [
    { name: 'github.com/single/mod', version: 'v0.1.0' },
  ]);
});

test('purls encode scoped npm names and uppercase Go modules', () => {
  assert.equal(npmPurl('@esbuild/darwin-arm64', '0.28.2'), 'pkg:npm/%40esbuild/darwin-arm64@0.28.2');
  assert.equal(npmPurl('vue', '3.5.0'), 'pkg:npm/vue@3.5.0');
  assert.equal(goPurl('github.com/Azure/go-ntlmssp', 'v1.0.0'), 'pkg:golang/github.com/%41zure/go-ntlmssp@v1.0.0');
  assert.equal(goPurl('github.com/wailsapp/wails/v3', 'v3.0.0-beta.29'), 'pkg:golang/github.com/wailsapp/wails/v3@v3.0.0-beta.29');
});

test('lockfile packages skip the root and entries without a version', () => {
  const packages = parsePackageLock({ lockfileVersion: 3, packages: {
    '': { name: 'leaguepingo-frontend', version: '0.2.0-dev' },
    'node_modules/vue': { version: '3.5.0', integrity: 'sha512-AAA=' },
    'node_modules/vite': { version: '8.0.0', dev: true },
    'node_modules/@esbuild/darwin-arm64': { version: '0.28.2', dev: true, optional: true },
    'node_modules/foo/node_modules/bar': { version: '1.0.0' },
    'node_modules/linked': { resolved: 'file:../linked' },
  } });
  assert.deepEqual(packages, [
    { name: 'vue', version: '3.5.0', dev: false, integrity: 'sha512-AAA=' },
    { name: 'vite', version: '8.0.0', dev: true, integrity: null },
    { name: '@esbuild/darwin-arm64', version: '0.28.2', dev: true, integrity: null },
    { name: 'bar', version: '1.0.0', dev: false, integrity: null },
  ]);
});

test('bom sorts by purl, dedupes, splits dev scope and keeps integrity hashes', () => {
  const bom = buildSBOM({ version: '0.2.0-dev', commit: 'a'.repeat(40), generatedAt: '2026-12-02T00:00:00.000Z',
    goModules: [{ name: 'github.com/wailsapp/wails/v3', version: 'v3.0.0-beta.29' }],
    npmPackages: [
      { name: 'vue', version: '3.5.0', dev: false, integrity: 'sha512-AAA=' },
      { name: 'vue', version: '3.5.0', dev: false, integrity: 'sha512-AAA=' },
      { name: 'vite', version: '8.0.0', dev: true, integrity: null },
    ] });
  assert.equal(bom.bomFormat, 'CycloneDX');
  assert.equal(bom.specVersion, '1.6');
  assert.equal(bom.metadata.component.name, 'leaguepingo');
  assert.equal(bom.metadata.component.properties[0].value, 'a'.repeat(40));
  assert.deepEqual(bom.components.map(c => c.purl), [
    'pkg:golang/github.com/wailsapp/wails/v3@v3.0.0-beta.29',
    'pkg:npm/vite@8.0.0',
    'pkg:npm/vue@3.5.0',
  ]);
  const vue = bom.components.find(c => c.name === 'vue');
  assert.equal(vue.scope, 'required');
  assert.deepEqual(vue.hashes, [{ alg: 'SHA-512', content: 'AAA=' }]);
  assert.equal(bom.components.find(c => c.name === 'vite').scope, 'optional');
});

test('generateSBOM reads the real repo inputs end to end', t => {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), 'leaguepingo-sbom-'));
  t.after(() => fs.rmSync(root, { recursive: true, force: true }));
  fs.writeFileSync(path.join(root, 'go.mod'), 'module leaguepingo\n\ngo 1.26.11\n\nrequire (\n\tgithub.com/example/mod v1.2.3\n)\n');
  fs.mkdirSync(path.join(root, 'frontend'), { recursive: true });
  fs.writeFileSync(path.join(root, 'frontend/package-lock.json'), JSON.stringify({ lockfileVersion: 3, packages: {
    '': { name: 'leaguepingo-frontend', version: '0.2.0-dev' },
    'node_modules/vue': { version: '3.5.0', integrity: 'sha512-AAA=' },
  } }));
  const bom = generateSBOM(root, { version: '0.2.0-dev', commit: 'b'.repeat(40) });
  assert.deepEqual(bom.components.map(c => c.purl), [
    'pkg:golang/github.com/example/mod@v1.2.3',
    'pkg:npm/vue@3.5.0',
  ]);
  assert.throws(() => generateSBOM(path.join(root, 'missing'), { version: '0.2.0-dev', commit: 'b'.repeat(40) }), /ENOENT/);
});

// Generates a CycloneDX 1.6 SBOM for the LeaguePingo release bundle.
//
// Scope: the shipped application, not the whole repository.
// - Go: go.mod's pruned require list, which is exactly the set of modules
//   providing packages imported by the binary (verified against the O1
//   go-licenses audit: 8 modules, 7 of them on Windows; godbus/dbus is
//   Linux-only). The full `go list -m all` graph (158 modules) is NOT used:
//   it includes test-only dependencies of dependencies that never ship.
// - npm: frontend/package-lock.json, the packages the exe is built from.
//   Entries flagged dev in the lockfile are marked scope optional; the
//   website (website/package-lock.json) is NOT in the exe and is excluded.
// Pure file reads; no Go or Node toolchain needed, deterministic output
// apart from the metadata timestamp.
import fs from 'node:fs';
import path from 'node:path';
import { spawnSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');

// Percent-encode uppercase letters, as the purl spec requires.
const encodePurlSegment = value => value.replace(/[A-Z]/g, c => '%' + c.charCodeAt(0).toString(16).toUpperCase().padStart(2, '0'));

export function goPurl(name, version) {
  return `pkg:golang/${encodePurlSegment(name)}@${version}`;
}

export function npmPurl(name, version) {
  return `pkg:npm/${name.replace(/^@/, '%40')}@${version}`;
}

export function parseGoMod(text) {
  const modules = [];
  let inRequire = false;
  for (const line of text.split('\n')) {
    const trimmed = line.trim();
    if (trimmed.startsWith('require (')) { inRequire = true; continue; }
    if (inRequire && trimmed === ')') { inRequire = false; continue; }
    if (!inRequire && trimmed.startsWith('require ') && !trimmed.endsWith('(')) {
      const single = /^require\s+(\S+)\s+(v\S+)/.exec(trimmed);
      if (single) modules.push({ name: single[1], version: single[2] });
      continue;
    }
    if (!inRequire) continue;
    const entry = /^(\S+)\s+(v\S+)(\s+\/\/.*)?$/.exec(trimmed);
    if (entry) modules.push({ name: entry[1], version: entry[2] });
  }
  return modules;
}

export function parsePackageLock(json) {
  const packages = [];
  for (const [key, entry] of Object.entries(json.packages ?? {})) {
    if (!key.startsWith('node_modules/') || !entry.version) continue;
    packages.push({ name: key.split('node_modules/').pop(), version: entry.version,
      dev: entry.dev === true, integrity: typeof entry.integrity === 'string' ? entry.integrity : null });
  }
  return packages;
}

export function buildSBOM({ version, commit, goModules, npmPackages, generatedAt = new Date().toISOString() }) {
  const byPurl = new Map();
  for (const module of goModules) {
    const purl = goPurl(module.name, module.version);
    byPurl.set(purl, { type: 'library', name: module.name, version: module.version, purl, 'bom-ref': purl,
      scope: 'required', properties: [{ name: 'ecosystem', value: 'go' }] });
  }
  for (const pkg of npmPackages) {
    const purl = npmPurl(pkg.name, pkg.version);
    if (byPurl.has(purl)) continue;
    const component = { type: 'library', name: pkg.name, version: pkg.version, purl, 'bom-ref': purl,
      scope: pkg.dev ? 'optional' : 'required', properties: [{ name: 'ecosystem', value: 'npm' }] };
    if (pkg.integrity?.startsWith('sha512-')) {
      component.hashes = [{ alg: 'SHA-512', content: pkg.integrity.slice('sha512-'.length) }];
    }
    byPurl.set(purl, component);
  }
  const components = [...byPurl.values()].sort((a, b) => (a.purl < b.purl ? -1 : a.purl > b.purl ? 1 : 0));
  return {
    bomFormat: 'CycloneDX',
    specVersion: '1.6',
    version: 1,
    metadata: {
      timestamp: generatedAt,
      tools: [{ vendor: 'LeaguePingo', name: 'scripts/sbom.mjs', version: '1' }],
      component: { type: 'application', name: 'leaguepingo', version, 'bom-ref': `leaguepingo@${version}`,
        properties: [{ name: 'commit', value: commit }] },
    },
    components,
  };
}

export function generateSBOM(repoRoot, { version, commit }) {
  const goModules = parseGoMod(fs.readFileSync(path.join(repoRoot, 'go.mod'), 'utf8'));
  if (!goModules.length) throw new Error('No Go modules found in go.mod');
  const npmPackages = parsePackageLock(JSON.parse(fs.readFileSync(
    path.join(repoRoot, 'frontend/package-lock.json'), 'utf8')));
  if (!npmPackages.length) throw new Error('No npm packages found in frontend/package-lock.json');
  return buildSBOM({ version, commit, goModules, npmPackages });
}

if (process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  try {
    const version = fs.readFileSync(path.join(root, 'VERSION'), 'utf8').trim();
    const head = spawnSync('git', ['rev-parse', 'HEAD'], { cwd: root, encoding: 'utf8' });
    const commit = (head.status === 0 ? head.stdout : '').trim() || 'unknown';
    const bom = generateSBOM(root, { version, commit });
    const text = JSON.stringify(bom, null, 2) + '\n';
    if (process.argv[2]) fs.writeFileSync(process.argv[2], text);
    else process.stdout.write(text);
  } catch (error) { console.error(error.message); process.exitCode = 1; }
}

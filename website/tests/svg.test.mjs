import assert from 'node:assert/strict';
import { createRequire } from 'node:module';
import test from 'node:test';

// Exercise the optimizer actually resolved by Astro, including its selector
// adapter. A static build without inline SVG can miss incompatible overrides.
test('Astro SVG optimization applies styles only to matching descendants', () => {
  const fromAstro = createRequire(import.meta.resolve('astro'));
  const { optimize } = fromAstro('svgo');
  const { data } = optimize(`<svg xmlns="http://www.w3.org/2000/svg">
    <style>g > path.accent { fill: red }</style>
    <path class="accent" d="M0 0h8v8Z"/>
    <g><path class="accent" d="M1 1h5v5Z"/></g>
  </svg>`, {plugins: ['inlineStyles']});
  const paths = data.match(/<path\b[^>]*>/g);
  assert.equal(paths.length, 2);
  assert.doesNotMatch(paths[0], /fill/);
  assert.match(paths[1], /fill:\s*red/);
});

import test from 'node:test';
import assert from 'node:assert/strict';
import { entryWindow } from './smokeEntry';

test('native smoke selects the main entry even when HUD is observed first', async () => {
  const hud = { url: () => 'file:///synthetic/hud.html?view=companion' };
  let mainURL = 'about:blank';
  const main = { url: () => mainURL };
  const desktop = { windows: () => [hud, main] };
  const pending = entryWindow(desktop, 'index.html');
  mainURL = 'file:///synthetic/index.html';
  assert.equal(await pending, main);
  assert.equal(await entryWindow(desktop, 'hud.html'), hud);
});

test('entry selection waits for a late page and rejects missing/remote entries', async () => {
  const pages: { url(): string }[] = [{ url: () => 'https://example.invalid/index.html' }];
  const desktop = { windows: () => pages };
  const pending = entryWindow(desktop, 'index.html');
  const main = { url: () => 'file:///synthetic/index.html' };
  pages.push(main);
  assert.equal(await pending, main);
  await assert.rejects(entryWindow(desktop, 'hud.html', 30), /Missing Electron entry hud.html/);
});

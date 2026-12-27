// Compiled HUD only. No live players, native windows or remote calls.
const assert = require('node:assert/strict');

function roster(queueId) {
  const stats = { games: 20, wins: 13, losses: 7, outcomeGames: 20, kdaGames: 20, winRate: 65, kda: 7 };
  const scout = {
    state: 'ready', complete: true, complete12: true, complete30: true, read: 100,
    season: { name: '2026' },
    champions: [{ championId: 23, games: 20, queues: [{ queueId, stats, average: [8, 3, 7] }] }],
    queues: [{ queueId, twelve: stats, month: stats, positions: [{ position: 'TOP', games: 3 }] }],
  };
  return Array.from({ length: 10 }, (_, i) => ({
    key: 'slot' + i, team: i < 5 ? 'ally' : 'enemy', championId: 23,
    displayName: '非常非常长的模拟玩家名称' + i + '#TEST',
    identityState: 'known', privacyState: 'unknown', historyState: 'ready',
    stats, history: [], scout: i % 2 ? undefined : scout,
  }));
}

function measureRoster() {
  const content = document.querySelector('.overlay-content');
  const box = node => node.getBoundingClientRect();
  const viewport = box(content);
  const cards = [...content.querySelectorAll('.overlay-player')];
  return {
    counts: [...content.querySelectorAll('.overlay-groups > section')].map(s => s.querySelectorAll('.overlay-player').length),
    overflowX: content.scrollWidth - content.clientWidth,
    clipped: cards.filter(card => box(card).top < viewport.top - 1 || box(card).bottom > viewport.bottom + 1).length,
    overlaps: cards.filter(card => {
      const rate = card.querySelector('.scout-hero-rate');
      const rings = card.querySelector('.overview-metrics');
      const tags = card.querySelector('.recent-block');
      return !rate || !rings || !tags || box(rate).bottom > box(rings).top + 1 ||
        box(tags).bottom > box(card).bottom + 1;
    }).length,
  };
}

module.exports = async function checkRoster(page, playing, overlay, live, push) {
  let generation = playing.generation;
  let revision = overlay.revision;
  let seq = live.seq;
  const fits = async label => assert.deepEqual(await page.evaluate(measureRoster),
    { counts: [5, 5], overflowX: 0, clipped: 0, overlaps: 0 }, label);
  const emit = (name, value) => page.evaluate(([key, data]) => window.testEmit('leaguepingo:' + key, data), [name, value]);
  const mode = name => emit('overlay', { ...overlay, revision: ++revision, visible: true, mode: name });
  for (const queueId of [420, 2400]) {
    const theme = queueId === 420 ? 'light' : 'dark';
    await page.evaluate(newValue => window.dispatchEvent(new StorageEvent('storage',
      { key: 'leaguepingo.theme', newValue })), theme);
    assert.equal(await page.locator('html').getAttribute('data-theme'), theme);
    await emit('snapshot', { ...playing, generation: ++generation, queueId, scoutQueue: queueId,
      knownCount: 10, readyCount: 10, participants: roster(queueId) });
    await mode(queueId === 420 ? 'hold' : 'preview');
    await push({ ...live, seq: ++seq, queueId, rulesStatus: 'configured',
      modeKind: queueId === 420 ? 'rift' : 'hextech_aram' });
    await page.locator('.live-bar').waitFor({ timeout: 2000 });
    assert.doesNotMatch(await page.locator('.overlay-groups').innerText(), /undefined|NaN/);
    if (queueId === 2400) {
      assert.doesNotMatch(await page.locator('.live-bar').innerText(), /小龙|死亡之帽/);
    }
    if (queueId === 420) {
      assert.match(await page.locator('.live-bar').innerText(), /还差 350 金/);
      // Deliberately overfill one line. This is a layout stress case, not a spawn rule.
      const timers = ['小龙', '峡谷先锋', '纳什男爵', '虚空巢虫', '远古巨龙']
        .map((label, i) => ({ ...live.timers[0], label, key: String(i) }));
      await push({ ...live, seq: ++seq, rulesStatus: 'configured', timers });
      for (const height of [640, 600]) {
        await page.setViewportSize({ width: 960, height });
        assert.equal(await page.locator('.objectives > span').count(), timers.length);
        await fits('wrapped timers at ' + height);
      }
      await page.setViewportSize({ width: 960, height: 640 });
      const warning = '客户端状态更新延迟，请检查游戏连接。'.repeat(5);
      await emit('overlay', { ...overlay, revision: ++revision, visible: true, mode: 'hold', warning });
      assert.equal(await page.locator('.error-banner').innerText(), warning);
      await fits('wrapped warning and timers');
      await mode('hold');
      await push({ ...live, seq: ++seq, rulesStatus: 'configured' });
    }
    for (const width of [960, 1100, 800]) {
      await page.setViewportSize({ width, height: 640 });
      await fits(queueId + ' at ' + width);
      if (width === 960 && process.env.HUD_SCREENSHOT_PREFIX)
        await page.screenshot({ path: process.env.HUD_SCREENSHOT_PREFIX + '-' + queueId + '.png' });
    }
  }
  await mode('persistent');
  for (const width of [400, 320]) {
    await page.setViewportSize({ width, height: 360 });
    const result = await page.evaluate(measureRoster);
    assert.equal(result.overflowX, 0);
    assert.equal(result.overlaps, 0);
    await page.locator('.overlay-player').last().scrollIntoViewIfNeeded();
    assert.ok(await page.locator('.overlay-player').last().evaluate(card => card.getBoundingClientRect().bottom <=
      card.closest('.overlay-content').getBoundingClientRect().bottom + 1));
  }
  await mode('hold');
  await page.setViewportSize({ width: 960, height: 640 });
  await fits('return from scrolled interactive view');
  await page.setViewportSize({ width: 1280, height: 800 });
  const frame = { ...live, queueId: 2400, modeKind: 'hextech_aram' };
  await push({ ...frame, seq: ++seq });
  await page.locator('.live-bar').waitFor({ timeout: 1000 });
  await emit('sleep', true);
  await page.locator('.live-bar').waitFor({ state: 'detached', timeout: 1000 });
  await push({ ...frame, seq: ++seq });
  assert.equal(await page.locator('.live-bar').count(), 0);
  await emit('sleep', false);
  await page.locator('.live-bar').waitFor({ timeout: 1000 });
  // Real interactive guide. Explicit detail never carries across coaching
  // disable/enable, a phase boundary, or a new opponent.
  const playingSelf = { ...playing, selfKey: 'slot0', participants: roster(420) };
  await emit('snapshot', { ...playingSelf, generation: ++generation });
  await mode('persistent');
  const guide = async opponent => {
    const query = { mode:'ranked', champion:23, position:'top', opponent };
    const tips = [{ label:'A', text:'first' }, { label:'B', text:'second line of coaching details '.repeat(60) }];
    await emit('guide', { revision:100+opponent, scope:'3:slot0:42', query, status:'ready',
      base:{ query, builds:[], skills:[], runes:[], tips } });
  };
  await guide(1);
  await page.locator('.guide-switch').click({ timeout: 3000 });
  const tips = page.locator('.guide-tips h4');
  const expand = () => page.locator('.guide-tips button[aria-expanded]').click({ timeout:3000 });
  assert.equal(await tips.count(),1);
  await expand();
  assert.equal(await tips.count(),2);
  assert.ok(await tips.last().isVisible());
  assert.ok(await page.locator('.guide-tips p').last().evaluate(el => el.scrollHeight <= el.clientHeight + 1));
  await page.getByRole('button',{ name:'关闭对位教学' }).click({ timeout:3000 });
  assert.equal(await tips.count(),0);
  await page.getByRole('button',{ name:'开启对位教学' }).click({ timeout:3000 });
  assert.equal(await tips.count(),1);
  await expand();
  await guide(2);
  assert.equal(await tips.count(),1);
  await expand();
  await emit('snapshot', { ...playingSelf, phase:'Reconnect', generation: ++generation });
  assert.equal(await tips.count(),1);
  return { generation, revision };
};

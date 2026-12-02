// Playwright's firstWindow is the first observed target, not an entry identity.
// Both entries load concurrently; select by URL before asserting their DOM.
export async function entryWindow<T extends { url(): string }>(
  desktop: { windows(): T[] }, filename: 'index.html' | 'hud.html', timeout = 15000,
): Promise<T> {
  const deadline = Date.now() + timeout;
  while (Date.now() < deadline) {
    const page = desktop.windows().find(page => {
      try {
        const url = new URL(page.url());
        return url.protocol === 'file:' && url.pathname.endsWith(`/${filename}`);
      } catch { return false; }
    });
    if (page) return page;
    await new Promise(resolve => setTimeout(resolve, 25));
  }
  throw new Error(`Missing Electron entry ${filename}: ${JSON.stringify(desktop.windows().map(page => page.url()))}`);
}

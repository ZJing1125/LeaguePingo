// Offline verification & 2x PNG mockup exporter for 34-frontend-architecture.html.
// Run from repository root:
//   CHROMIUM_PATH="$BROWSER_EXECUTABLE" node collab/plans/34-frontend-architecture.mjs
import { createRequire } from "node:module";
import { readFileSync, mkdirSync } from "node:fs";
import { resolve } from "node:path";
import { fileURLToPath } from "node:url";
import assert from "node:assert/strict";

const root = fileURLToPath(new URL("../../", import.meta.url));
const { chromium } = createRequire(resolve(root, "frontend/package.json"))("playwright");
const executablePath = process.env.CHROMIUM_PATH || process.env.BROWSER_EXECUTABLE;
if (!executablePath) {
  throw new Error("Set CHROMIUM_PATH or BROWSER_EXECUTABLE to run offline design verification.");
}

const outDir = resolve(root, "artifacts/design/frontend-architecture");
mkdirSync(outDir, { recursive: true });
const html = readFileSync(new URL("34-frontend-architecture.html", import.meta.url), "utf8");

const browser = await chromium.launch({ executablePath });
try {
  const page = await browser.newPage({
    viewport: { width: 1380, height: 860 },
    deviceScaleFactor: 2,
  });
  const errors = [];
  const externalRequests = [];
  page.on("pageerror", (e) => errors.push(e.message));
  await page.route("**/*", (route) => {
    const url = new URL(route.request().url());
    if (url.origin === "http://localhost" && url.pathname === "/collab/plans/34-frontend-architecture.html") {
      return route.fulfill({ contentType: "text/html; charset=utf-8", body: html });
    }
    externalRequests.push(route.request().url());
    return route.abort();
  });

  await page.goto("http://localhost/collab/plans/34-frontend-architecture.html");

  const checkNoOverflow = async (label) => {
    const ok = await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth);
    assert.ok(ok, `Horizontal overflow detected in ${label}`);
  };

  // 1. Live Stage (Dark & Light + Phase transitions + Seat Inspector)
  assert.equal(await page.locator(".ledger-row").count(), 5);
  assert.ok((await page.locator(".inspector").innerText()).includes("长夜行"));
  await checkNoOverflow("stage-dark");
  await page.screenshot({ path: resolve(outDir, "01-desktop-stage-dark.png") });

  await page.locator('[data-phase="live"]').click();
  assert.ok((await page.locator(".stage-header").innerText()).includes("局内同步"));
  await page.locator('[data-seat="a4"]').click();
  assert.ok((await page.locator(".inspector").innerText()).includes("晴日放映室"));
  await page.locator('[data-phase="review"]').click();
  assert.ok((await page.locator(".stage-header").innerText()).includes("赛后复盘"));
  await page.locator('[data-phase="select"]').click();
  await page.locator('[data-seat="e3"]').click();

  await page.locator("#theme-btn").click();
  assert.ok(await page.locator(".app-frame.light").isVisible());
  await checkNoOverflow("stage-light");
  await page.screenshot({ path: resolve(outDir, "02-desktop-stage-light.png") });
  await page.locator("#theme-btn").click();

  // 2. Master-Detail Archive & Match Anatomy
  await page.locator('[data-nav="archive"]').click();
  assert.equal(await page.locator(".stream-item").count(), 5);
  await page.locator('[data-match="3"]').click();
  assert.ok((await page.locator(".anatomy").innerText()).includes("卡莎 · 失利"));
  await page.locator('[data-match="1"]').click();
  await checkNoOverflow("archive-master-detail");
  await page.screenshot({ path: resolve(outDir, "03-desktop-archive-master-detail.png") });

  // 3. Pinned Lookup (Non-intrusive ChampSelect notice) + Ctrl+K Command Palette
  await page.locator('[data-nav="lookup-zed"]').click();
  assert.ok(await page.locator(".soft-banner").isVisible());
  await page.keyboard.press("Control+k");
  assert.ok(await page.locator(".cmd-modal").isVisible());
  await page.screenshot({ path: resolve(outDir, "04-desktop-command-palette-and-lookup.png") });
  await page.keyboard.press("Escape");
  assert.equal(await page.locator(".cmd-modal").count(), 0);

  // 4. Ambient Automation Popover
  await page.locator("#open-auto").click();
  assert.ok(await page.locator(".auto-popover").isVisible());
  await page.keyboard.press("Escape");
  assert.equal(await page.locator(".auto-popover").count(), 0);

  // 5. Hextech ARAM Fast Triage
  await page.locator('[data-nav="hextech"]').click();
  assert.equal(await page.locator(".hex-grid .panel-card").count(), 5);
  await page.locator("#aug-input").fill("暴击");
  assert.ok((await page.locator(".hex-grid .panel-card").count()) >= 1);
  await page.locator("#aug-input").fill("");
  await checkNoOverflow("hextech-triage");
  await page.screenshot({ path: resolve(outDir, "05-desktop-hextech-triage.png") });

  // 6. Borderless Client Companion
  await page.locator('[data-shell="companion"]').click();
  assert.equal(await page.locator(".comp-row").count(), 5);
  await checkNoOverflow("client-companion");
  await page.screenshot({ path: resolve(outDir, "06-client-companion-borderless.png") });

  // 7. U3 In-Game HUD (Verify locked position top: 19%, left: 1.4% untouched + Space hold)
  await page.locator('[data-shell="u3"]').click();
  const pos = await page.locator(".u3-caption-box").evaluate((el) => {
    const parent = el.parentElement.getBoundingClientRect();
    const box = el.getBoundingClientRect();
    return {
      topPct: ((box.top - parent.top) / parent.height) * 100,
      leftPct: ((box.left - parent.left) / parent.width) * 100,
    };
  });
  assert.ok(Math.abs(pos.topPct - 19) < 0.2, `Expected U3 top 19%, got ${pos.topPct}`);
  assert.ok(Math.abs(pos.leftPct - 1.4) < 0.2, `Expected U3 left 1.4%, got ${pos.leftPct}`);
  await page.screenshot({ path: resolve(outDir, "07-ingame-u3-caption.png") });

  await page.keyboard.down("Space");
  assert.ok(await page.locator(".u3-brief").isVisible());
  await page.screenshot({ path: resolve(outDir, "08-ingame-u3-quickview.png") });
  await page.keyboard.up("Space");
  assert.ok(await page.locator(".u3-caption-box").isVisible());

  assert.deepEqual(externalRequests, [], "Prototype must be 100% offline with zero external requests");
  assert.deepEqual(errors, [], "Prototype must emit zero runtime page errors");
  console.log("PASS: 34-frontend-architecture offline checks passed; 8 2x PNG mockups exported to", outDir);
} finally {
  await browser.close();
}

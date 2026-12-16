// Offline verification for 34-frontend-architecture.html (Unified Design Master).
// Run from repository root:
//   CHROMIUM_PATH="$BROWSER_EXECUTABLE" node collab/plans/34-frontend-architecture.mjs
import { createRequire } from "node:module";
import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { fileURLToPath } from "node:url";
import assert from "node:assert/strict";

const root = fileURLToPath(new URL("../../", import.meta.url));
const { chromium } = createRequire(resolve(root, "frontend/package.json"))("playwright");
const executablePath = process.env.CHROMIUM_PATH || process.env.BROWSER_EXECUTABLE;
if (!executablePath) {
  throw new Error("Set CHROMIUM_PATH or BROWSER_EXECUTABLE to run offline design verification.");
}

const html = readFileSync(new URL("34-frontend-architecture.html", import.meta.url), "utf8");

const browser = await chromium.launch({ executablePath });
try {
  const page = await browser.newPage({
    viewport: { width: 1380, height: 860 },
    deviceScaleFactor: 1,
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

  // 1. U3 Default C Caption: locked position top 19%, left 1.4%, zero backdrop-filter
  assert.ok(await page.locator("#u3-caption").isVisible(), "U3 must default to C Caption, not Quick View");
  const capMetrics = await page.locator("#u3-caption").evaluate((el) => {
    const parent = el.parentElement.getBoundingClientRect();
    const box = el.getBoundingClientRect();
    const cs = getComputedStyle(el);
    return {
      topPct: ((box.top - parent.top) / parent.height) * 100,
      leftPct: ((box.left - parent.left) / parent.width) * 100,
      backdrop: cs.backdropFilter,
    };
  });
  assert.ok(Math.abs(capMetrics.topPct - 19) < 0.25, `Expected U3 top 19%, got ${capMetrics.topPct}`);
  assert.ok(Math.abs(capMetrics.leftPct - 1.4) < 0.25, `Expected U3 left 1.4%, got ${capMetrics.leftPct}`);
  assert.ok(capMetrics.backdrop === "none" || capMetrics.backdrop === "", "U3 HUD must not use backdrop-filter");

  // 2. U3 Keyboard Hold (~ and Space) -> 58cqw Quick View & release
  await page.keyboard.down("Backquote");
  assert.ok(await page.locator("#u3-quick-panel").isVisible(), "Holding ~ must show Quick View");
  const quickWidthRatio = await page.locator("#u3-quick-panel").evaluate((el) => {
    return el.getBoundingClientRect().width / el.parentElement.getBoundingClientRect().width;
  });
  assert.ok(Math.abs(quickWidthRatio - 0.58) < 0.015, `Expected 58cqw Quick View, got ${(quickWidthRatio * 100).toFixed(1)}%`);
  await page.keyboard.up("Backquote");
  assert.ok(await page.locator("#u3-caption").isVisible(), "Releasing ~ must return to C Caption");

  // 3. P0 Pointer Hold Release Outside Button (must NEVER stick open!)
  const holdBox = await page.locator("#u3-hold-btn").boundingBox();
  await page.mouse.move(holdBox.x + holdBox.width / 2, holdBox.y + holdBox.height / 2);
  await page.mouse.down();
  assert.ok(await page.locator("#u3-quick-panel").isVisible(), "Pointer hold must show Quick View");
  await page.mouse.move(5, 5);
  await page.mouse.up();
  assert.ok(await page.locator("#u3-caption").isVisible(), "Releasing pointer outside hold button must hide Quick View");

  // 4. Dual-slot independent pinning + Space hotkey conflict warning
  await page.locator("#toggle-u3-settings").click();
  await page.locator("#slot1-pref").selectOption("self");
  await page.locator("#slot2-pref").selectOption("item");
  const capText = await page.locator("#u3-caption").innerText();
  assert.equal((capText.match(/\[已固定\]/g) || []).length, 2, "Both smart slots must support independent pinning");
  await page.locator("#hotkey-pref").selectOption("Space");
  assert.ok(await page.locator("#hotkey-conflict").isVisible(), "Selecting Space hotkey must show conflict warning");
  await page.locator("#toggle-u3-settings").click();

  // 5. Quick View stress states
  for (const [mode, expected] of [
    ["dualCore", "双核体系"],
    ["darkhorseCore", "黑马→核心"],
    ["coreThreat", "核心 · 威胁"],
    ["selfDarkhorse", "我 · 黑马"],
    ["unknownCore", "核心待确认"],
    ["noHistory", "开局历史资料缺失"],
  ]) {
    await page.locator("#u3-stress-select").selectOption(mode);
    await page.keyboard.down("Backquote");
    const qText = await page.locator("#u3-quick-panel").innerText();
    assert.ok(qText.includes(expected), `Stress mode ${mode} must include "${expected}"`);
    await page.keyboard.up("Backquote");
  }

  // 6. Hextech compact attached annotations
  await page.locator('[data-u3sub="hex"]').click();
  assert.equal(await page.locator(".hex-attach").count(), 3);
  await page.locator("#toggle-hex-detail").click();
  assert.ok((await page.locator(".hex-native-stage").innerText()).includes("连续斩杀"));
  await checkNoOverflow("u3-hextech");

  // 7. Client Companion: stable height across lock -> last10, real ban states, no duplicate privacy text, cross-window swap sync
  await page.locator('[data-surface="companion"]').click();
  const lockHeight = (await page.locator("#comp-window").boundingBox()).height;
  await page.locator('[data-cphase="last10"]').click();
  const last10Height = (await page.locator("#comp-window").boundingBox()).height;
  assert.ok(Math.abs(lockHeight - last10Height) < 12, `Companion height jumped: lock=${lockHeight} vs last10=${last10Height}`);

  const compText = await page.locator("#comp-window").innerText();
  assert.ok(!compText.includes("生涯未公开 · 生涯未公开"), "Must not duplicate hidden profile copy");

  // Swap hero in Companion -> verify last10 prompt updates immediately
  await page.locator("#comp-swap").click();
  const swappedBanner = await page.locator("#comp-stage-banner").innerText();
  assert.ok(swappedBanner.includes("多兰之刃") && swappedBanner.includes("迅捷步法"), "Hero swap must update last10 prompt");

  // Check ban phase real empty state & collapse rail
  await page.locator('[data-cphase="ban"]').click();
  assert.ok((await page.locator("#comp-window").innerText()).includes("待预选"));
  await page.locator("#comp-collapse-btn").click();
  assert.ok(await page.locator("#comp-expand-rail").isVisible());
  await page.locator("#comp-expand-rail").click();

  // 8. Desktop Workbench: cross-window swap sync, 5 complete stages, expandable 5-dim evidence, stage-aware lookup, real Ctrl+K + focus trap
  await page.locator('[data-surface="desktop"]').click();
  await page.locator('[data-phase="select"]').click();
  assert.ok((await page.locator("#desk-prep-title").innerText()).includes("凯特琳"), "Desktop stage must sync with Companion hero swap");

  await page.locator('[data-phase="lobby"]').click();
  assert.ok((await page.locator(".main-content").innerText()).includes("当前小队成员"));
  await page.locator('[data-phase="loading"]').click();
  assert.ok((await page.locator(".main-content").innerText()).includes("双方最终阵容"));
  await page.locator('[data-phase="live"]').click();
  await page.locator('[data-dim="0"]').click();
  assert.equal(await page.locator('[data-dim="0"]').getAttribute("aria-expanded"), "true");

  // Review stage + pinned lookup banner awareness
  await page.locator('[data-phase="review"]').click();
  await page.locator('[data-tl="2"]').click();
  assert.ok((await page.locator(".main-content").innerText()).includes("13:42"));
  await page.locator('[data-nav="lookup-zed"]').click();
  const banner = await page.locator("#lookup-stage-banner").innerText();
  assert.ok(banner.includes("上局赛后复盘已就绪") && !banner.includes("选人正在进行中"), "Pinned lookup banner must reflect active stage");

  // Ctrl+K real search & Tab focus trap
  await page.keyboard.press("Control+k");
  await page.locator("#cmd-input").fill("海克斯");
  assert.equal(await page.locator("#cmd-results [data-cmd-id]").count(), 1, "Command palette must filter live");
  for (let i = 0; i < 6; i++) {
    await page.keyboard.press("Tab");
    const inside = await page.evaluate(() => document.getElementById("cmd-box")?.contains(document.activeElement));
    assert.ok(inside, "Tab focus must stay trapped inside Command Palette");
  }
  await page.keyboard.press("Escape");
  assert.equal(await page.locator("#cmd-box").count(), 0);
  await checkNoOverflow("desktop-1380");

  // 9. P0 Small Window (880x620) Progressive Rail Adaptation
  await page.setViewportSize({ width: 880, height: 620 });
  await page.locator('#desktop-rail [data-nav="stage"]').click();
  const railBox = await page.locator("#desktop-rail").boundingBox();
  assert.ok(railBox.width <= 70, `Expected compact icon rail at 880x620, got width=${railBox.width}`);
  await checkNoOverflow("desktop-880x620");

  // 10. Verify formal frontend/src/design/tokens.css matches locked design master invariants
  const tokensCss = readFileSync(resolve(root, "frontend/src/design/tokens.css"), "utf8");
  assert.ok(tokensCss.includes("--lp-u3-caption-top: 19%;"), "tokens.css must lock U3 top 19%");
  assert.ok(tokensCss.includes("--lp-u3-caption-left: 1.4%;"), "tokens.css must lock U3 left 1.4%");
  assert.ok(tokensCss.includes("--lp-u3-quick-width: 58cqw;"), "tokens.css must lock U3 quick width 58cqw");
  assert.ok(tokensCss.includes("backdrop-filter: none;"), "tokens.css must forbid backdrop-filter on U3 surface");
  assert.ok(tokensCss.includes("prefers-reduced-motion: reduce"), "tokens.css must honor reduced motion");

  assert.deepEqual(externalRequests, [], "Prototype must be 100% offline with zero external requests");
  assert.deepEqual(errors, [], "Prototype must emit zero runtime page errors");
  console.log("PASS: 34-frontend-architecture unified design master passed all P0/P1 offline checks");
} finally {
  await browser.close();
}

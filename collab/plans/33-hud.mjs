// Offline review only. Run from repository root with CHROMIUM_PATH set.
import { createRequire } from "node:module";
import { readFileSync } from "node:fs";
import assert from "node:assert/strict";
const { chromium } = createRequire(
  new URL("../../frontend/package.json", import.meta.url),
)("playwright");
const browser = await chromium.launch({
  executablePath: process.env.CHROMIUM_PATH,
});
try {
  const page = await browser.newPage();
  const errors = [];
  page.on("pageerror", (e) => errors.push(e));
  const html = readFileSync(new URL("33-hud.html", import.meta.url), "utf8");
  await page.route("**/*", (route) => {
    const path = new URL(route.request().url()).pathname;
    if (path === "/collab/plans/33-hud.html")
      return route.fulfill({ contentType: "text/html", body: html });
    if (/^\/frontend\/src\/assets\/game\/portraits\/\d+\.jpg$/.test(path))
      return route.fulfill({ path: "." + path });
    return route.abort();
  });
  await page.goto("http://localhost/collab/plans/33-hud.html");
  assert.equal(await page.locator(".caption").count(), 3);
  assert.equal(await page.locator("#briefs [aria-pressed=true]").innerText(), "重点高亮");
  await page.keyboard.down("Space");
  assert(await page.locator("#brief .headline").isVisible());
  await page.keyboard.up("Space");
  assert(await page.locator("#hud").isVisible());
  for (const [width, height] of [
    [1280, 720],
    [1440, 900],
    [1920, 1080],
    [2560, 1440],
  ]) {
    await page.setViewportSize({ width, height });
    const overview = new Map(),
      limits = new Map(),
      compact = new Map();
    for (const style of ["概览", "重点高亮", "紧凑概览", "融合版"]) {
      await page.getByRole("button", { name: style, exact: true }).click();
      for (const layout of ["1", "2", "3"]) {
        await page.keyboard.press(layout);
        for (const role of ["上单", "打野", "中单", "ADC", "辅助"])
          for (const stage of ["对线", "中期"]) {
            await page.getByText(role, { exact: true }).first().click();
            await page.getByText(stage, { exact: true }).first().click();
            assert(await page.locator("#hud").isVisible());
            assert(
              (await page.locator("#hud").innerText()).includes(
                role === "上单" ? "边线" : role === "ADC" ? "装备" : "资源",
              ),
            );
            await page.keyboard.down("Space");
            assert(await page.locator("#brief").isVisible());
            assert.equal(await page.locator(".row").count(), 10);
            assert(
              await page.evaluate(
                () =>
                  document.body.scrollHeight <= innerHeight &&
                  [...document.querySelectorAll(".row")].every(
                    (el) =>
                      el.scrollHeight <= el.clientHeight &&
                      el.scrollWidth <= el.clientWidth &&
                      el.querySelector("img").naturalWidth,
                  ),
              ),
            );
            assert.equal(
              await page.locator(".caption").count(),
              layout === "3" ? 3 : 0,
            );
            assert.equal(
              await page.locator(".headline").count(),
              style === "重点高亮" ? 1 : 0,
            );
            if (style === "重点高亮") {
              const mid = stage === "中期";
              const risk =
                role === "上单"
                  ? "剑魔"
                  : role === "中单"
                    ? mid
                      ? "泰坦"
                      : "劫"
                    : role === "打野"
                      ? "盲僧"
                      : mid
                        ? "劫"
                        : "泰坦";
              assert.equal(
                await page.locator(".enemy .focus b").innerText(),
                risk,
              );
              assert.equal(
                await page.locator(".ally .focus").count(),
                mid ? 1 : 0,
              );
              assert(
                (await page.locator(".clock").innerText()).includes(
                  mid ? "大龙" : "小龙",
                ),
              );

              assert.equal(
                await page.locator(".ally .row:has(em) b").innerText(),
                {
                  上单: "贾克斯",
                  打野: "蔚",
                  中单: "阿狸",
                  ADC: "女警",
                  辅助: "锤石",
                }[role],
              );
            }
            const key = [layout, role, stage].join("/");
            const metrics = await page.locator("#brief").evaluate((el) => {
              const rect = el.getBoundingClientRect();
              return {
                width: rect.width,
                height: rect.height,
                content: el.innerText,
                blocks: [...el.querySelectorAll("h1,.side,.row,.role")].map(
                  (node) => {
                    const { x, y, width, height } =
                      node.getBoundingClientRect();
                    return [x, y, width, height];
                  },
                ),
                sizes: ["h1", ".row", "small"].map(
                  (selector) =>
                    getComputedStyle(el.querySelector(selector)).fontSize,
                ),
              };
            });
            if (style === "概览") overview.set(key, metrics);
            if (style === "重点高亮") limits.set(key, metrics);
            if (style === "融合版") assert.deepEqual(metrics, compact.get(key));
            if (style === "紧凑概览") {
              compact.set(key, metrics);
              const original = overview.get(key),
                limit = limits.get(key);
              assert.equal(metrics.content, original.content);
              assert.deepEqual(metrics.sizes, original.sizes);
              assert(
                metrics.width <= limit.width && metrics.height <= limit.height,
                JSON.stringify({
                  width,
                  key,
                  actual: metrics.height,
                  max: limit.height,
                }),
              );
            }
            const before = await page.locator("#brief").innerText();
            await page.keyboard.press("4");
            await page.keyboard.press("q");
            assert.equal(await page.locator("#brief").innerText(), before);
            await page.keyboard.up("Space");
            assert(await page.locator("#brief").isHidden());
            assert(await page.locator("#hud").isVisible());
          }
      }
    }
  }
  await page.locator("#fight").click();
  const snapshot = await page.locator("#hud").innerHTML();
  await page.locator("#times button").first().click();
  await page.keyboard.press("1");
  assert.equal(await page.locator("#hud").innerHTML(), snapshot);
  await page.keyboard.down("Space");
  assert((await page.locator("#brief").innerText()).includes("24:12"));
  await page.keyboard.up("Space");
  await page.locator("#fight").click();
  assert((await page.locator("#hud").innerText()).includes("小龙"));
  await page.keyboard.down("Space");
  await page.evaluate(() => window.dispatchEvent(new Event("blur")));
  assert(await page.locator("#brief").isHidden());
  await page.keyboard.up("Space");
  await page.locator("#hold").hover();
  await page.mouse.down();
  assert(await page.locator("#brief").isVisible());
  await page.mouse.move(0, 0);
  await page.mouse.up();
  assert(await page.locator("#brief").isHidden());
  assert.deepEqual(errors, []);
  console.log("480 layouts passed, including hold, blur and pointer release");
} finally {
  await browser.close();
}

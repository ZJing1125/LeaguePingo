import { expect, it } from "vitest";
import type { Voice } from "../../bindings/leaguepingo/internal/settings/models";
import { categories, canPreview, togglePermission } from "../../src/voiceSettings";

it("keeps the six permission sets independent and preview separate from activation", () => {
  const rule = { enabled:true, unknown:false, combat:false };
  const v = {enabled:false, muted:false, volume:70, ...Object.fromEntries(categories.map(k => [k,rule]))} as Voice;
  expect(categories).toHaveLength(6);
  const next = togglePermission(v, "resource", "combat");
  expect(next.resource.combat).toBe(true);
  expect(next.resource.unknown).toBe(false);
  expect(next.personal.combat).toBe(false);
  expect(next.enabled).toBe(false);
  expect(canPreview(next)).toBe(true);
  expect(canPreview({...next, muted:true})).toBe(false);
  expect(canPreview({...next, volume:0})).toBe(false);
});

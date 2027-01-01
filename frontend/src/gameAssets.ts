import catalog from "./assets/game/catalog.json";
export type AssetKind = "champions" | "items" | "spells";
interface Entry {
  name: string;
  title?: string;
  sprite: string;
  x: number;
  y: number;
  w: number;
  h: number;
}
const sheets = import.meta.glob("./assets/game/*.png", {
  eager: true,
  query: "?url",
  import: "default",
}) as Record<string, string>;
export function gameAsset(kind: AssetKind, id: number | null | undefined) {
  return id == null ? undefined : (catalog[kind] as Record<string, Entry>)[id];
}
export function championName(id: number) {
  const e = gameAsset("champions", id);
  return e ? `${e.name}·${e.title}` : id ? `英雄 #${id}` : "英雄未知";
}
export function iconStyle(
  kind: AssetKind,
  id: number | null | undefined,
  size: number,
) {
  const e = gameAsset(kind, id);
  if (!e) return { width: `${size}px`, height: `${size}px` };
  const sheet = (
    catalog.sheets as Record<string, { width: number; height: number }>
  )[e.sprite]!;
  return {
    width: `${size}px`,
    height: `${size}px`,
    backgroundImage: `url("${sheets[`./assets/game/${e.sprite}`]}")`,
    backgroundPosition: `${(-e.x * size) / e.w}px ${(-e.y * size) / e.h}px`,
    backgroundSize: `${(sheet.width * size) / e.w}px ${(sheet.height * size) / e.h}px`,
  };
}
// Auxiliary window only. Keep the decoded local sheets alive across presses.
// Deliberately non-reactive: a late decode is usable only by the next press.
const decodedSheets = new Map<string, HTMLImageElement>();
let warming = false;
export function warmQuickIcons() {
  if (warming) return;
  warming = true;
  const sprites = new Set([...Object.values(catalog.champions),...Object.values(catalog.items)].map(entry => entry.sprite));
  for (const sprite of sprites) {
    const url = sheets[`./assets/game/${sprite}`];
    if (!url || !Object.hasOwn(catalog.sheets, sprite)) continue;
    const image = new Image();
    image.src = url;
    void image.decode().then(() => {
      if (image.naturalWidth) decodedSheets.set(sprite, image);
    }).catch(() => { /* Keep the text fallback for missing or corrupt sheets. */ });
  }
}

export function quickIconReady(id: number, kind: AssetKind = 'champions') {
  const asset = gameAsset(kind, id);
  return !!asset && decodedSheets.has(asset.sprite);
}

export const assetVersion = catalog.version;

// All artwork is packaged. Missing/new champions keep the local fallback.
const portraits = import.meta.glob("./assets/game/portraits/*.jpg", {
  eager: true,
  query: "?url",
  import: "default",
}) as Record<string, string>;
export function championPortrait(id: number | undefined) {
  return id ? portraits[`./assets/game/portraits/${id}.jpg`] : undefined;
}

const splashes = import.meta.glob("./assets/game/splashes/*.jpg", { eager: true, query: "?url", import: "default" }) as Record<string,string>;
const emblems = import.meta.glob("./assets/game/ranks/*.png", { eager: true, query: "?url", import: "default" }) as Record<string,string>;
export function championSplash(id: number | undefined) { return id ? splashes[`./assets/game/splashes/${id}.jpg`] : undefined; }
export function rankEmblem(tier: string | undefined) { return tier ? emblems[`./assets/game/ranks/${tier}.png`] : undefined; }

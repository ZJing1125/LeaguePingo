// Independent opt-in reference. No raw match, identity or data from
// the personal history goes into a population statistic.
export type CNChoice = { id: number; games: number; wins: number; low: boolean };
export type CNReference = { patch: string; through: string; rows: Map<number, CNChoice[]> };

function object(v: unknown): v is Record<string, unknown> {
  return v !== null && typeof v === "object" && !Array.isArray(v);
}

export function parseCNChoices(input: unknown): Map<number, CNChoice[]> {
  if (!object(input)) throw new Error("invalid data");
  const rows = new Map<number, CNChoice[]>();
  for (const [hero, cells] of Object.entries(input)) {
    if (!/^[1-9]\d{0,3}$/.test(hero) || !object(cells)) continue;
    const choices: CNChoice[] = [];
    for (const [key, cell] of Object.entries(cells)) {
      if (!/^[1-9]\d{0,7}$/.test(key) || !object(cell)) continue;
      const { games, wins, low_sample: low } = cell;
      if (typeof games !== "number" || !Number.isSafeInteger(games) || games <= 0 ||
          typeof wins !== "number" || !Number.isSafeInteger(wins) || wins < 0 || wins > games ||
          typeof low !== "boolean") continue;
      choices.push({ id: Number(key), games, wins, low });
    }
    if (choices.length) rows.set(Number(hero), choices.sort((a,b) =>
      Number(a.low)-Number(b.low) || b.games-a.games || a.id-b.id));
  }
  if (!rows.size) throw new Error("no usable rows");
  return rows;
}

// Accept a single known release file, or its matching release manifest and
// file together. The digest checks consistency, not the uploader's identity.
export async function readCNChoices(files: File[]): Promise<CNReference> {
  const source = files.find(f => f.name === "hero_augments.json");
  const manifest = files.find(f => f.name === "latest.json");
  if (!source || source.size > 12*1024*1024) throw new Error("invalid file");
  const bytes = await source.arrayBuffer();
  const digest = Array.from(new Uint8Array(await crypto.subtle.digest("SHA-256", bytes)),
    v => v.toString(16).padStart(2, "0")).join("");
  let patch = "16.24", through = "2026-12-23";
  if (manifest) {
    if (manifest.size > 128*1024) throw new Error("invalid manifest");
    const meta = JSON.parse(await manifest.text());
    const info = meta?.files?.["hero_augments.json"];
    if (meta?.schema_version !== 1 || meta.mode !== "normal" || typeof meta.patch !== "string" ||
        !/^\d{1,2}\.\d{1,2}$/.test(meta.patch) || meta.path !== "patches/"+meta.patch+"/normal" ||
        info?.sha256 !== digest || info.size !== source.size || typeof meta.snapshot_at !== "string" ||
        !/^\d{4}-\d\d-\d\dT/.test(meta.snapshot_at)) throw new Error("inconsistent release");
    patch = meta.patch;
    through = meta.snapshot_at.slice(0,10);
  } else if (digest !== "b546b17bd46e1a325b61ed0ef63acc4b884305e724269aa8fbefab5d52b19486") {
    throw new Error("matching manifest required");
  }
  return { patch, through, rows: parseCNChoices(JSON.parse(new TextDecoder().decode(bytes))) };
}

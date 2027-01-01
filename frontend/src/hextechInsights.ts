import type { Match } from "../bindings/leaguepingo/internal/core/models";
import profiles from "./assets/game/champion-profiles.json";
import catalog from "./assets/game/catalog.json";
import knowledge from "./assets/game/mayhem-mechanics.json";
import { matchAugmentName } from "./matchMode";
import { uiText } from "./uiText";

type Choice = { id: number; name: string; description?: string };
const copy = uiText.hexInsights;
type Tag = keyof typeof copy.styles;
type Resource = 'mana'|'energy'|'fury'|'none';
const heroes = knowledge.champions as Record<number,{resource:Resource;traits:string[]}>;
const tags = knowledge.augments as Record<number,Tag[]>;

// A new ID may have a usable public tooltip before the next catalog sync.
function mechanisms(a: Choice): Tag[] {
  if (tags[a.id]) return tags[a.id];
  const text = a.name + " " + (a.description || "");
  if (/装备.*法力值.*转化.*法术强度/.test(text)) return ["gearMana"];
  if ([a.name, a.description].some(v => /^(?:每秒|每5秒)?(?:回复|恢复|获得|提升)?[\d% ]*(?:最大)?法力(?:值)?(?:回复|恢复)?[。 ]*$/.test(v?.trim() || ""))) return ["mana"];
  if (/获得法术强度|法术穿透|巫师式思考/.test(text)) return ["magic"];
  if (/获得攻击力|物理穿透|护甲穿透/.test(text)) return ["physical"];
  if (/额外生命值|坦克引擎/.test(text)) return ["tank"];
  if (/攻击特效/.test(text)) return ["hit"];
  if (/暴击/.test(text)) return ["crit"];
  if (/技能急速/.test(text)) return ["haste"];
  return [];
}

function caution(keys:Tag[], hero:number, other:Tag[] = []) {
  const h = heroes[hero], r = copy.risk;
  if ((keys.includes("basic") && other.includes("ultimate")) ||
      (keys.includes("ultimate") && other.includes("basic"))) return r.conflict;
  if (!h) return "";
  if (h.resource !== "mana") {
    if (keys.includes("mana")) return r[h.resource];
    if (keys.includes("manaPart")) return r.manaPart;
  } else if (keys.includes("manaCost")) return r.mana;
  if (keys.includes("basic") && h.traits.includes("ultimate")) return r.noUlt;
  if (keys.includes("caster") && h.traits.includes("attack")) return r.caster;
  if (keys.includes("fragile") && profiles[hero as unknown as keyof typeof profiles]?.frontline === "tank") return r.fragile;
  return "";
}

type Build = keyof typeof copy.builds;
const patterns: [Build, ...Tag[]][] = [
  ["barrage","attack","crit","hit"], ["burn","dot","dotCrit","haste"], ["guardian","guard","heal","tank"],
  ["spell","spellCrit","haste"], ["flurry","attack","hit"], ["tank","tank","dot"],
  ["blaze","dot","haste"], ["sustain","heal","haste"], ["shield","guard","tank"],
  ["chase","attack","speed"], ["ultimate","ultimate","haste"], ["health","tank","hit"],
  ["weave","spellblade","haste"],
];

// Match each mechanism to a different augment. The card being explained
// must participate, even when two other candidates already form a pair.
function combo(groups:Tag[][]) {
  if (groups.length < 2) return "";
  for (const [name,...keys] of patterns) {
    if (keys.length > groups.length) continue;
    for (const key of keys) {
      if (!groups[0].includes(key)) continue;
      const [a,b] = keys.filter(k => k !== key);
      if (groups.some((g,i) => i>0 && g.includes(a) &&
          (!b || groups.some((h,j) => j>0 && i!==j && h.includes(b))))) return copy.builds[name];
    }
  }
  return "";
}

export function explain(a: Choice, hero: number, peers: Choice[] = []) {
  const keys = mechanisms(a);
  if (!keys.length) return "";
  const others = [...new Map(peers.filter(p => p.id !== a.id).map(p => [p.id,p])).values()].map(mechanisms);
  const risk = caution(keys, hero, others.flat());
  if (risk) return risk;
  const profile = profiles[hero as unknown as keyof typeof profiles];
  const fit = keys.find(k => profile && (k === profile.damage ||
    (k === "tank" && profile.frontline !== "none") || heroes[hero]?.traits.includes(k)));
  const viable = others.filter(o => !caution(o,hero,keys));
  const linked = keys.find(k => viable.some(o => o.includes(k)));
  const [style,items] = copy.styles[keys[0]];
  const flow = combo([keys, ...viable]);
  return [fit && copy.reason[fit as keyof typeof copy.reason],
    linked ? copy.link(copy.styles[linked][0]) : style, flow || items].filter(Boolean).join(copy.join);
}

const equipment: Partial<Record<Tag,number[]>> = {
  hit:[3153,3124,3115,3091], crit:[3031,3036,6676,3094], spellCrit:[3031,3036,6676,3094],
  haste:[3158,3071,3161,3118], heal:[3504,6617,6616,3107], tank:[3083,3084,3075,6665],
  speed:[3009,3046,3742,4401], physical:[3071,3036,6694], magic:[3089,3135,4645],
  attack:[3085,3046,3153], dot:[6653,3068], spellblade:[3078,3100], guard:[3065],
  armor:[3075,3110], mr:[3065,4401], mana:[3003,3004,3110], ultimate:[3118,3073],
};

export function mayhemReview(m?: Match) {
  if (m?.queueId !== 2400) return null;
  const choices = [...new Set(m.augmentIds)].filter(id => id > 0)
    .map(id => ({ id, name: matchAugmentName(m, id) ?? uiText.matchMode.augment(id) }));
  if (!choices.length) return null;
  const groups = choices.map(mechanisms);
  const lines = [...new Set(groups.flat())].map(key => {
    const items = m.items?.filter((id): id is number => !!id && !!equipment[key]?.includes(id))
      .map(id => (catalog.items as Record<string, {name:string}>)[id]?.name).filter(Boolean);
    return [copy.styles[key][0], ...new Set(items)].join(copy.join);
  });
  const viable = groups.filter(g => !caution(g,m.championId,groups.flat()));
  const flow = viable.map((g,i) => combo([g,...viable.filter((_,j) => i!==j)])).find(Boolean);
  if (flow) lines.unshift(flow.split(copy.join)[0]);
  return { choices, lines: [...new Set(lines)] };
}
interface Brief {
  region?: string;
  version?: string;
  hero?: number;
  top?: Choice[];
  kills?: [number,number];
  takedowns?: number;
  enemy?: number;
  streak?: number;
  item?: number;
}

export function guideOrigin(region?: string, version?: string) {
  const t = uiText.mayhemLive;
  return [region === "cn" ? t.cn : region === "global" ? t.global : t.unknown, version || t.noVersion].join(copy.join);
}

// Use the hero and metadata from the same frozen guide as the three choices.
export function mayhemBrief(payload: string) {
  const b = JSON.parse(payload) as Brief;
  return { ...b, origin: guideOrigin(b.region,b.version), top: b.top?.map(a => {
    const keys = mechanisms(a);
    const risk = caution(keys,b.hero || 0);
    return { ...a, style: risk ? (risk === copy.risk.mana ? copy.conditional : copy.limited) : keys.length ? copy.styles[keys[0]][0] : '' };
  }) };
}

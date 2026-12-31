import type { Match } from "../bindings/leaguepingo/internal/core/models";
import profiles from "./assets/game/champion-profiles.json";
import catalog from "./assets/game/catalog.json";
import { matchAugmentName } from "./matchMode";
import { uiText } from "./uiText";

type Choice = { id: number; name: string; description?: string };
const copy = uiText.hexInsights;
const rules = [
  { test: /攻击特效|普攻特效|攻击附带|虚幻武器|双刀流|点亮他们/, key: "hit", items: [3153, 3124, 3115, 3091] },
  { test: /暴击|珠光护手|易损|会心治疗/, key: "crit", items: [3031, 3036, 6676, 3094] },
  { test: /技能急速|冷却缩减|面包和|尤里卡/, key: "haste", items: [3158, 3071, 3161, 3118] },
  { test: /护盾强度|治疗和护盾|治疗与护盾|急救用具|风语者的祝福/, key: "heal", items: [3504, 6617, 6616, 3107] },
  { test: /额外生命值|获得最大生命值|反弹伤害|反伤|钢化你心|坦克引擎|歌利亚巨人|重量级打击手|巨像的勇气/, key: "tank", items: [3083, 3084, 3075, 6665] },
  { test: /移动速度|移速|踢踏舞|练腿日|全凭身法/, key: "speed", items: [3009, 3046, 3742, 4401] },
  { test: /获得攻击力|物理穿透|护甲穿透/, key: "physical", items: [3071, 3036, 6694] },
  { test: /获得法术强度|法术穿透|巫师式思考|沃格勒特的巫师帽/, key: "magic", items: [3089, 3135, 4645] },
] as const;

function mechanisms(a: Choice) {
  const text = a.name + " " + (a.description || "");
  return rules.filter(rule => rule.test.test(text));
}

export function explain(a: Choice, hero: number, peers: Choice[] = []) {
  const profile = profiles[hero as unknown as keyof typeof profiles];
  const other = new Set(peers.filter(p => p.id !== a.id).flatMap(p => mechanisms(p).map(r => r.key)));
  const tags = mechanisms(a);
  const fit = tags.find(({key}) => profile && (key === profile.damage ||
    (key === "tank" && profile.frontline !== "none")));
  const linked = tags.find(r => other.has(r.key));
  const main = linked ?? fit ?? tags[0];
  if (!main) return "";
  return [fit && copy.reason[fit.key as keyof typeof copy.reason],
    linked ? copy.link(copy.styles[linked.key][0]) : copy.styles[main.key][0],
    copy.styles[main.key][1]].filter(Boolean).join(copy.join);
}

export function mayhemReview(m?: Match) {
  if (m?.queueId !== 2400) return null;
  const choices = [...new Set(m.augmentIds)].filter(id => id > 0)
    .map(id => ({ id, name: matchAugmentName(m, id) ?? uiText.matchMode.augment(id) }));
  if (!choices.length) return null;
  const tags = new Set(choices.flatMap(a => mechanisms(a)));
  const lines = [...tags].map(rule => {
    const equipment = m.items?.filter((id): id is number => !!id && rule.items.some(i => i === id))
      .map(id => (catalog.items as Record<string, {name:string}>)[id]?.name).filter(Boolean);
    return [copy.styles[rule.key][0], ...new Set(equipment)].join(copy.join);
  });
  return { choices, lines };
}

interface Brief {
  top?: Choice[];
  kills?: [number,number];
  takedowns?: number;
  enemy?: number;
  streak?: number;
  item?: number;
}

// Native quick rows carry strings. Keep only the frozen public-guide choices.
export function mayhemBrief(payload: string) {
  const b = JSON.parse(payload) as Brief;
  return { ...b, top: b.top?.map(a => {
    const tag = mechanisms(a)[0];
    return { ...a, style: tag ? copy.styles[tag.key][0] : '' };
  }) };
}

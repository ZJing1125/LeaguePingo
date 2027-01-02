import { expect, it } from "vitest";
import type { Match } from "../../bindings/leaguepingo/internal/core/models";
import { explain, mayhemReview, mayhemBrief, matchesCard, localRarity } from "../../src/hextechInsights";
import knowledge from "../../src/assets/game/mayhem-mechanics.json";
import names from "../../src/assets/game/match-augments.json";
import catalog from "../../src/assets/game/catalog.json";
import { uiText } from "../../src/uiText";

const a = {id:1,name:"测试",description:"获得法术强度"};
it("explains matching damage and frontline traits only", () => {
  expect(explain(a,1)).toContain("契合");
  expect(explain(a,2)).not.toContain("契合");
  expect(explain({id:2,name:"坦克引擎"},3)).toContain("前排");
  expect(explain({id:999,name:"?"},1)).toBe("");
});
it("withdraws links without a distinct matching candidate", () => {
  expect(explain(a,1,[{id:2,name:"巫师式思考"}])).toContain("同机制");
  expect(explain(a,1,[a])).not.toContain("同机制");
  expect(explain(a,1,[])).not.toContain("同机制");
});
it("recaps only owned equipment in mayhem", () => {
  const m = {queueId:2400,augmentIds:[1048,99999],items:[3031]} as Match;
  expect(mayhemReview(m)?.lines).toEqual(["暴击 · 无尽之刃"]);
  expect(mayhemReview({...m,items:[]} as Match)?.lines).toEqual(["暴击"]);
  expect(mayhemReview({...m,queueId:1700} as Match)).toBeNull();
});

it("projects guide keywords without inventing unknown or missing recommendations", () => {
  const b = mayhemBrief(JSON.stringify({top:[a,{id:999,name:"?"}],takedowns:0}));
  expect(b.top?.[0]?.style).toBeTruthy();
  expect(b.top?.[1]?.style).toBe("");
  expect(b.takedowns).toBe(0);
  expect(mayhemBrief("{}").top).toBeUndefined();
});


const pick = (id:number) => ({id,name:String(id)});
it("covers the exact shipped hero and augment catalogs with displayable mechanisms", () => {
  expect(knowledge.version).toBe(catalog.version);
  expect(Object.keys(knowledge.champions)).toEqual(Object.keys(catalog.champions));
  expect(Object.keys(knowledge.augments)).toEqual(Object.keys(names["aram-mayhem"]));
  for (const profile of Object.values(knowledge.champions)) {
    expect(profile.traits.length).toBeGreaterThan(0);
    expect(["mana","energy","none","fury"]).toContain(profile.resource);
  }
  for (const [id,keys] of Object.entries(knowledge.augments)) {
    expect(explain(pick(+id),0)).toBeTruthy();
    expect(keys.every(k => Object.hasOwn(uiText.hexInsights.styles,k))).toBe(true);
  }
});

it("distinguishes personal mana, partial effects and conversion from equipment", () => {
  expect(explain(pick(1056),84)).toContain("能量");
  expect(explain(pick(1056),58)).toContain("怒气");
  expect(explain(pick(1056),86)).toContain("无蓝条");
  expect(explain(pick(1056),13)).not.toContain("受限");
  expect(mayhemReview({queueId:2400,championId:13,augmentIds:[1056],items:[3040,3042]} as Match)?.synced)
    .toEqual([3040,3042]);
  expect(explain(pick(1056),99999)).not.toContain("受限");
  expect(explain(pick(3059),84)).toContain("装备法力");
  expect(explain(pick(1060),86)).toContain("仅法力部分");
  expect(explain({...pick(99999),description:"每秒回复10法力值。"},86)).toContain("受限");
  expect(explain(pick(1004),54)).toContain("禁用大招");
  expect(explain(pick(1088),1,[pick(1004)])).toContain("失效");
  expect(explain(pick(2018),222)).toContain("攻速会转");
});

it("matches distinct two and three choice styles without borrowing another pair", () => {
  const [attack,hit,crit] = [1022,1225,1047].map(pick);
  expect(explain(hit,67,[attack])).toContain("攻速特效流");
  expect(explain(hit,67,[attack,crit])).toContain("暴击特效连射");
  expect(explain(hit,67,[attack,attack])).not.toContain("暴击特效连射");
  expect(explain(pick(1007),67,[hit,attack])).not.toContain("攻速特效流");
  expect(explain(pick(1048),1,[pick(1068)])).toContain("技能暴击循环");
  expect(explain(pick(1037),16,[pick(1068)])).toContain("高频援护");
  expect(explain(pick(1353),14,[pick(1406)])).toContain("贴身灼烧");
  expect(explain(pick(1406),63,[crit,pick(1068)])).not.toContain("持续暴击灼烧");
  expect(explain(pick(1406),63,[pick(1092),pick(1068)])).toContain("持续暴击灼烧");
  const m={queueId:2400,championId:67,augmentIds:[1022,1225,1047],items:[3153]} as Match;
  const lines=mayhemReview(m)!.lines.join("/");
  expect(lines).toContain("暴击特效连射");
  expect(lines).toContain("破败王者之刃");
  expect(lines).not.toContain("鬼索");
});

it("keeps region and low-return cue in the same held frame", () => {
  const payload={top:[pick(1056)],hero:84,region:"global",version:"16.24"};
  const b=mayhemBrief(JSON.stringify(payload));
  expect(b.origin).toBe("全球参考 · 16.24");
  expect(b.top?.[0].style).toBe("收益受限");
  expect(mayhemBrief("{}").origin).toBe("区域未明 · 版本未明");
});

it("only confirmed picks can complete a candidate's build",()=>{
 const candidates=[1022,1225].map(pick);
 for(const c of candidates) expect(explain(c,67,[])).not.toContain("攻速特效流");
 expect(explain(candidates[1],67,[candidates[0]],[3153])).toMatch(/契合已购.*攻速特效流/);
 expect(matchesCard(pick(1329),"XQ")).toBe(true);
 expect(matchesCard(pick(1056),"yxjw")).toBe(true);
 expect(matchesCard(pick(1329),"yxjw")).toBe(false);
});

it("uses only confirmed flow in live and only actual choices and items at settlement",()=>{
 const guide={hero:67,flow:"flurry",picked:[1022,1225]};
 expect(mayhemBrief(JSON.stringify(guide)).flow).toBe("特效机关枪");
 expect(mayhemBrief(JSON.stringify({...guide,picked:[]})).flow).toBeUndefined();
 const actual={queueId:2400,championId:67,augmentIds:[1047,1225,1022],items:[3153,0,3089]} as Match;
 expect(mayhemReview(actual)).toMatchObject({title:"暴击风暴",synced:[3153]});
 expect(mayhemReview({...actual,augmentIds:[1225,1022]})?.title).toBe("特效机关枪");
 expect(mayhemReview({...actual,augmentIds:[]})).toBeNull();
 expect(mayhemReview({...actual,queueId:450})).toBeNull();
 expect(knowledge.patterns.map(([k])=>k).sort()).toEqual(Object.keys(uiText.hexInsights.titles).sort());
});

it("finds local cards by initials and keeps their quality outside the hero guide",()=>{
  for(const id of Object.keys(names["aram-mayhem"])) expect([1,4,8]).toContain(localRarity(+id));
  expect(localRarity(1056)).toBe(1);
  expect(localRarity(999999)).toBe(0);
  expect(matchesCard(pick(3131),"ylbd")).toBe(true);
  expect(matchesCard(pick(1113),"LLJS")).toBe(true);
});

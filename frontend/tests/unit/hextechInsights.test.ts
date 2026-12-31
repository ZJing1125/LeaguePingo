import { expect, it } from "vitest";
import type { Match } from "../../bindings/leaguepingo/internal/core/models";
import { explain, mayhemReview, mayhemBrief } from "../../src/hextechInsights";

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

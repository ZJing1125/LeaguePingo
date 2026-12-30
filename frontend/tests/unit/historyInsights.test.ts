import { describe, expect, it } from "vitest";
import { filterHistory, recentStreak, recentTeammates } from "../../src/historyInsights";
import { match } from "./fixtures";

const win = match(1, 420, { win: true });
const loss = match(2, 420, { win: false, championId: 2 });
const remake = match(3, 420, { earlyEnd: true, duration: 120, win: false });
const unknown = match(4);
const peer = (displayName: string, participantId: number, teamId = 100) =>
  ({ displayName, participantId, teamId, target: participantId === 1, championId: participantId });

describe("local history insights", () => {
  it("intersects hero and result without classifying remakes or missing outcomes as losses", () => {
    const rows = [win, loss, remake, unknown];
    expect(filterHistory(rows, 0, "all")).toEqual(rows);
    expect(filterHistory(rows, 1, "all")).toEqual([win, remake, unknown]);
    expect(filterHistory(rows, 1, "loss")).toEqual([]);
    expect(filterHistory(rows, 0, "loss")).toEqual([loss]);
    expect(filterHistory(rows, 1, "win")).toEqual([win]);
  });

  it("counts only the current streak and skips remakes", () => {
    expect(recentStreak([remake, win, win, loss])).toEqual({ win: true, games: 2 });
    expect(recentStreak([loss, remake, loss, loss, win])).toEqual({ win: false, games: 3 });
    expect(recentStreak([win, loss, loss])).toBeNull();
    expect(recentStreak([win, unknown, win])).toBeNull();
    expect(recentStreak([remake])).toBeNull();
  });

  it("counts distinct games with the target and only complete, visible teammate IDs", () => {
    const roster = [peer("Self#A", 1), peer("Ally#B", 2), peer("ALLY#b", 3),
      peer("Solo", 4), peer("隐藏玩家#A", 5), peer("Foe#C", 6, 200), peer("***#123", 7)];
    const once = { ...win, roster: [...roster, peer("Once#D", 8)] };
    expect(recentTeammates([once, once, { ...remake, roster: once.roster }])).toEqual([]);
    expect(recentTeammates([once, { ...loss, roster }, { ...unknown, roster }])).toEqual([
      { name: "Ally#B", games: 3, outcomes: 2, wins: 1 },
    ]);
    expect(recentTeammates([win, loss].map(m => ({ ...m, roster: roster.slice(1) })))).toEqual([]);
  });

  it("puts most frequent teammates first and caps the card at five", () => {
    const game = (id: number, ids: number[]) => match(id, 420, {
      roster: [peer("Self#A", 1), ...ids.map(i => peer("P" + i + "#A", i))],
    });
    const rows = recentTeammates([game(1,[2,3,4,5]), game(2,[2,3,4,5]), game(3,[5,6,7]), game(4,[6,7])]);
    expect(rows).toHaveLength(5);
    expect(rows[0]).toMatchObject({ name: "P5#A", games: 3 });
  });
});

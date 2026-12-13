"""Trial handoff from V5 history to independent, synthetic live observations."""
import json
import math
from itertools import combinations_with_replacement, permutations
from dataclasses import dataclass, replace
from pathlib import Path
import unittest

RULES = json.loads((Path(__file__).resolve().parents[2] / "internal/core/horse_rules.json").read_text())


@dataclass(frozen=True)
class Rating:
    seat: str
    score: float
    games: int = 10
    queue: int = 420
    visible: bool = True
    ready: bool = True


@dataclass(frozen=True)
class Prediction:
    candidates: frozenset[str]
    coverage: int
    status: str


def predict(rows, queue, *, gap=10, span=8):
    """Trial only. Use the top cluster, not a fixed number or team slot."""
    rows = list(rows)
    if len(rows) > 5 or len({r.seat for r in rows}) != len(rows):
        return Prediction(frozenset(), 0, "invalid")
    eligible = sorted((r for r in rows if r.visible and r.ready and r.queue == queue
                       and RULES["minimumGames"] <= r.games <= RULES["maximumGames"]
                       and r.score is not None and math.isfinite(r.score) and 0 <= r.score <= 100),
                      key=lambda r: -r.score)
    n = len(eligible)
    if n < 3:
        return Prediction(frozenset(), n, "insufficient")
    floor = RULES["tiers"][1]
    for i, row in enumerate(eligible[:-1]):
        if row.score < floor or eligible[0].score - row.score > span:
            break
        if row.score - eligible[i+1].score >= gap:
            return Prediction(frozenset(r.seat for r in eligible[:i+1]), n,
                              "full" if n == 5 else "partial")
    return Prediction(frozenset(), n, "no-clear-leader")


def opening(rows, queue):
    return predict(rows, queue).candidates


def roster(scores):
    return [Rating(chr(65+i), score) for i, score in enumerate(scores)]


class OpeningCases(unittest.TestCase):
    def test_reference_examples(self):
        for scores, expected in [([92,71,65,58,50], "A"), ([92,89,68,61,55], "AB"),
                                 ([85,83,81,63,55], "ABC"), ([61,60,59,58,57], "")]:
            for rows in permutations(roster(scores)):
                self.assertEqual(opening(rows, 420), set(expected))

    def test_bunched_high_and_low_outlier(self):
        for scores in ([92,91,90,89,88], [91,85,79,73,30], [65,40,38,37,36]):
            self.assertEqual(predict(roster(scores), 420).status, "no-clear-leader")

    def test_partial_coverage_not_full_roster(self):
        rows = roster([95,90,76,62,58])
        rows[0] = replace(rows[0], visible=False)
        rows[1] = replace(rows[1], ready=False)
        self.assertEqual(predict(rows, 420), Prediction(frozenset("C"), 3, "partial"))
        rows[2] = replace(rows[2], games=4)
        self.assertEqual(predict(rows, 420), Prediction(frozenset(), 2, "insufficient"))

    def test_boundaries(self):
        self.assertEqual(opening(roster([76,68,58,50,42]), 420), set("AB"))
        for scores in ([76,68,58.1,50,42], [76.1,68,58,50,42], [76,67.9,57,50,42]):
            self.assertFalse(opening(roster(scores), 420))

    def test_duplicate_seat(self):
        rows = roster([90,72,65,60])
        self.assertEqual(predict(rows + rows[:1], 420).status, "invalid")


def sensitivity():
    cases = changed = 0
    for scores in combinations_with_replacement(range(40, 101, 2), 5):
        rows = roster(reversed(scores))
        options = [predict(rows, 420, gap=g).candidates for g in (8, 10, 12)]
        cases += 1
        changed += len(set(options)) > 1
    print("Gap-sensitive synthetic rosters:", changed, "/", cases)


class Team:
    """One team and session. A trial uses two comparable, independent windows."""
    def __init__(self, session, ratings, queue=420):
        self.session = session
        self.initial = opening(ratings, queue)
        self.current = set()
        self.pending = set(self.initial)
        self.previous_hold = set()
        self.previous = None
        self.last = -1

    def observe(self, session, window, supported, *, steady=()):
        # Complete comparable snapshots only. None denotes lost continuity.
        if session != self.session or window <= self.last:
            return
        if (self.last >= 0 and window != self.last + 1) or supported is None:
            self.pending.clear()
            self.previous = None
            self.current.clear()
        self.last = window
        if supported is None:
            return
        # A stable contribution can sustain an existing core, but cannot promote one.
        hold = set(supported) | set(steady)
        if self.previous is not None:
            self.current |= self.pending & self.previous_hold & hold
            self.pending.clear()
            self.current |= supported & self.previous
            self.current &= hold | self.previous_hold
        self.previous = set(supported)
        self.previous_hold = hold


class CoreCases(unittest.TestCase):
    rows = [Rating("A", 85), Rating("B", 71), Rating("C", 55)]

    def test_history_is_only_an_opening_prediction(self):
        team = Team(1, self.rows)
        self.assertEqual(team.initial, {"A"})
        self.assertFalse(team.current)
        team.observe(1, 1, {"C"})
        self.assertFalse(team.current)
        team.observe(1, 2, {"C"})
        self.assertEqual(team.current, {"C"})

    def test_tie_is_independent_of_order(self):
        rows = self.rows + [Rating("D", 85)]
        for order in (rows, reversed(rows)):
            self.assertEqual(opening(order, 420), {"A", "D"})

    def test_unavailable_or_wrong_queue_cannot_seed(self):
        a = self.rows[0]
        bad = [replace(a, visible=False), replace(a, ready=False), replace(a, games=4),
               replace(a, queue=440), replace(a, score=float("nan"))]
        self.assertEqual(opening(bad, 420), set())

    def test_multi_core_then_transfer(self):
        team = Team(1, self.rows)
        for i in (1, 2):
            team.observe(1, i, {"A", "B"})
        self.assertEqual(team.current, {"A", "B"})
        team.observe(1, 3, {"B", "C"})
        team.observe(1, 3, {"B", "C"})
        self.assertEqual(team.current, {"A", "B"})
        team.observe(1, 4, {"B", "C"})
        self.assertEqual(team.current, {"B", "C"})

    def test_stable_mid_and_rising_bot(self):
        team = Team(1, self.rows)
        for i in (1, 2):
            team.observe(1, i, {"B"}, steady={"A", "C"})
        self.assertEqual(team.current, {"A", "B"})
        team.observe(1, 3, {"B"})
        self.assertEqual(team.current, {"A", "B"})
        team.observe(1, 4, {"B"})
        self.assertEqual(team.current, {"B"})
        for i in (5, 6):
            team.observe(1, i, {"B"}, steady={"A"})
        self.assertEqual(team.current, {"B"})

    def test_single_fight_does_not_promote(self):
        team = Team(1, self.rows)
        for i in (1, 1, 2):
            team.observe(1, i, {"B"} if i == 1 else set(), steady={"A"})
        self.assertEqual(team.current, {"A"})

    def test_discontinuity_expires_opening_claim(self):
        team = Team(1, self.rows)
        for i in (1, 3, 4):
            team.observe(1, i, {"B"}, steady={"A"})
        self.assertEqual(team.current, {"B"})

    def test_no_history_needed_for_live_evidence(self):
        team = Team(2, [])
        team.observe(2, 1, {"B"})
        team.observe(2, 2, {"B"})
        self.assertEqual(team.current, {"B"})
        self.assertFalse(team.initial)

    def test_gap_does_not_reinstate_opening_prediction(self):
        team = Team(2, self.rows)
        team.observe(2, 1, {"C"})
        team.observe(2, 2, {"C"})
        team.observe(2, 3, None)
        team.observe(1, 4, {"A"})
        team.observe(2, 5, {"C"})
        self.assertFalse(team.current)
        self.assertEqual(team.last, 5)


if __name__ == "__main__":
    sensitivity()
    unittest.main()

"""Trial handoff from V5 history to independent, synthetic live observations."""
import json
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


def opening(rows, queue):
    eligible = [r for r in rows if r.visible and r.ready and r.queue == queue
                and RULES["minimumGames"] <= r.games <= RULES["maximumGames"]
                and 0 <= r.score <= 100]
    best = max((r.score for r in eligible), default=None)
    return {r.seat for r in eligible if r.score == best}


class Team:
    """One team and session. A trial uses two comparable, independent windows."""
    def __init__(self, session, ratings, queue=420):
        self.session = session
        self.initial = opening(ratings, queue)
        self.current = set()
        self.previous = None
        self.last = -1

    def observe(self, session, window, supported):
        # Complete comparable snapshots only. None denotes lost continuity.
        if session != self.session or window <= self.last:
            return
        if window != self.last + 1 or supported is None:
            self.previous = None
            self.current.clear()
        self.last = window
        if supported is None:
            return
        if self.previous is not None:
            self.current |= supported & self.previous
            self.current &= supported | self.previous
        self.previous = set(supported)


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
    unittest.main()

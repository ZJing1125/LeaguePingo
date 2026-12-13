"""Synthetic ranked Rift evidence. No live scores, thresholds or minute cutoffs."""
from itertools import product
import unittest

# Development, combat, independent team evidence. Trend compares both frames.
TRIAL = {
    "top": ((50, 30, 20), (40, 35, 25), (30, 40, 30)),
    "jungle": ((25, 35, 40), (25, 30, 45), (20, 30, 50)),
    "mid": ((40, 35, 25), (30, 40, 30), (25, 40, 35)),
    "bot": ((55, 30, 15), (45, 35, 20), (35, 40, 25)),
    "support": ((15, 25, 60), (15, 20, 65), (10, 20, 70)),
}


def participation(kills, assists, team_kills):
    if None in (kills, assists, team_kills) or min(kills, assists) < 0:
        return None
    if team_kills <= 0 or kills + assists > team_kills:
        return None
    return (kills + assists) / team_kills


def trend(before, after, role, start, end, *, ranked_rift=True, comparable=True):
    if not ranked_rift or not comparable or role not in TRIAL or not 0 <= start <= end <= 2:
        return None
    if len(before) != 3 or len(after) != 3 or None in before + after:
        return None
    delta = [b - a for a, b in zip(before, after)]
    signs = set()
    for weights in TRIAL[role][start:end+1]:
        change = sum(w * d for w, d in zip(weights, delta))
        signs.add((change > 0) - (change < 0))
    return signs.pop() if len(signs) == 1 else None


class ContributionCases(unittest.TestCase):
    def test_all_profiles(self):
        for stages in TRIAL.values():
            self.assertEqual(len(stages), 3)
            for weights in stages:
                self.assertEqual(sum(weights), 100)
                self.assertGreater(min(weights), 0)

    def test_zero_kill_support(self):
        self.assertEqual(participation(0, 6, 8), .75)
        for sample in [(0, 0, 0), (0, None, 8), (0, 9, 8)]:
            self.assertIsNone(participation(*sample))

    def test_jungle_lead_does_not_decay_from_time_alone(self):
        self.assertEqual(trend((1, 1, 0), (1, 1, 0), "jungle", 0, 2), 0)
        self.assertEqual(trend((1, 1, 0), (0, 0, 0), "jungle", 0, 2), -1)

    def test_role_and_phase_conflict(self):
        a, b = (0, 0, 1), (1, 0, 0)
        self.assertEqual(trend(a, b, "mid", 0, 0), 1)
        self.assertEqual(trend(a, b, "support", 0, 0), -1)
        self.assertIsNone(trend(a, b, "mid", 0, 2))

    def test_unavailable(self):
        a = (0, 1, 0)
        self.assertIsNone(trend(a, (0, 1, None), "jungle", 0, 1))
        self.assertIsNone(trend(a, a, None, 0, 1))
        self.assertIsNone(trend(a, a, "mid", 0, 1, ranked_rift=False))
        self.assertIsNone(trend(a, a, "mid", 0, 1, comparable=False))

    def test_mirror_and_constant(self):
        vectors = list(product((-1, 0, 1), repeat=3))
        for role, a, b in product(TRIAL, vectors, vectors):
            direction = trend(a, b, role, 0, 2)
            if a == b:
                self.assertEqual(direction, 0)
            self.assertEqual(trend(b, a, role, 0, 2),
                             None if direction is None else -direction)


if __name__ == "__main__":
    unittest.main()

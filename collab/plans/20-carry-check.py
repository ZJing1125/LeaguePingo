"""Synthetic sensitivity study only. The five inputs are not live measurements."""
from itertools import product
import unittest

WEIGHTS = (30, 25, 20, 15, 10)


def bounds(row, weights=WEIGHTS):
    if len(row) != 5 or len(weights) != 5 or sum(weights) != 100 or min(weights) < 0:
        raise ValueError("invalid profile")
    if any(x is not None and not 0 <= x <= 100 for x in row):
        raise ValueError("invalid observation")
    known = sum(w * x for w, x in zip(weights, row) if x is not None)
    missing = sum(w for w, x in zip(weights, row) if x is None)
    return known / 100, known / 100 + missing


def trial(row, cutoff=70):
    low, high = bounds(row)
    if high < cutoff:
        return "below"
    if low < cutoff or row[4] is None:
        return "uncertain"
    # Alternative hypothesis: confirmed absence of a conversion opportunity.
    return "review" if row[4] == 0 else "candidate"


class CarryCases(unittest.TestCase):
    def test_performance_alone(self):
        self.assertEqual(trial((None, 100, None, None, None)), "uncertain")
        self.assertEqual(trial((0, 100, 0, 0, 0)), "below")

    def test_compensation(self):
        self.assertEqual(bounds((100, 100, 100, 100, 0)), (90, 90))
        self.assertEqual(trial((100, 100, 100, 100, 0)), "review")

    def test_missing_is_not_zero(self):
        self.assertEqual(bounds((100, 100, 100, 100, None)), (90, 100))
        self.assertEqual(trial((100, 100, 100, 100, None)), "uncertain")
        self.assertEqual(bounds((None,) * 5), (0, 100))

    def test_multiple_and_no_candidates(self):
        rows = [(90, 80, 80, 60, 80), (75, 90, 65, 80, 90), (40,) * 5]
        self.assertEqual([trial(r) for r in rows], ["candidate", "candidate", "below"])
        self.assertFalse(any(trial(r) == "candidate" for r in [(50,) * 5] * 5))

    def test_threshold_uncertainty(self):
        self.assertEqual(bounds((80, 80, 80, None, 60)), (66, 81))
        self.assertEqual(trial((80, 80, 80, None, 60)), "uncertain")

    def test_completion_bounds(self):
        for row in product((0, 50, 100, None), repeat=5):
            lo, hi = bounds(row)
            for fill, expected in [(0, lo), (100, hi)]:
                complete = tuple(fill if x is None else x for x in row)
                self.assertEqual(bounds(complete), (expected, expected))


if __name__ == "__main__":
    grid = list(product(range(0, 101, 25), repeat=5))
    for cutoff in (65, 70, 75):
        eligible = [r for r in grid if bounds(r)[0] >= cutoff]
        print(cutoff, len(eligible), sum(trial(r, cutoff) == "review" for r in eligible))
    unittest.main()

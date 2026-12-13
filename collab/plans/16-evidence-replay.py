"""Offline integration of the D4 interval classifier and confirmation replay."""
from pathlib import Path
from runpy import run_path
import unittest


def load(name):
    return run_path(str(Path(__file__).with_name(name)))


assessment = load("16-assessment-check.py")
Replay = load("10-refresh-check.py")["Replay"]
MID = assessment["MID"]
AHEAD = (2, 2, 0, 0, 0)
DIRECTION = (2, 2, None, 0, 0)
UNKNOWN = (0, 0, None, 0, 0)
EVEN = (0, 0, 0, 0, 0)


def mirror(row):
    return tuple(None if value is None else -value for value in row)


class EvidenceReplay:
    def __init__(self):
        self.clock = Replay()
        self.result = ("unknown", None)
        self.reversals = []

    def frame(self, second, row, *, generation=1, events=(), revision=None, conflict=False):
        if generation != self.clock.generation or second <= self.clock.last_second:
            return
        kind, value = assessment["classify"](row, MID)
        if conflict:
            kind, value = "conflict", None
        previous = self.clock.grade
        # Losing support invalidates any existing grade and nomination immediately.
        self.clock.frame(generation, second, value if kind == "band" else None,
                         events=events, revision=revision)
        if kind != "band":
            self.result = (kind, value)
            return
        confirmed = self.clock.grade
        if confirmed is None:
            # Eligibility recovered between scheduled evaluations.
            self.result = ("unknown", None)
            return
        self.result = ("band", confirmed)
        if previous is not None and previous * confirmed < 0:
            self.reversals.append(second)


class EvidenceCases(unittest.TestCase):
    def test_less_precision_is_not_a_decline(self):
        for transform in (lambda row: row, mirror):
            r = EvidenceReplay()
            for second, row, kind in [(0, AHEAD, "band"), (1, DIRECTION, "direction"),
                                      (2, UNKNOWN, "unknown")]:
                r.frame(second, transform(row))
                self.assertEqual(r.result[0], kind)
                if kind != "band":
                    self.assertIsNone(r.clock.grade)
                    self.assertIsNone(r.clock.pending)
            self.assertEqual(r.reversals, [])

    def test_opposite_direction_cannot_emit_reversal(self):
        r = EvidenceReplay()
        r.frame(0, AHEAD)
        r.frame(10, mirror(DIRECTION), events=(1,))
        self.assertEqual(r.result, ("direction", -1))
        r.frame(11, mirror(AHEAD))
        self.assertEqual(r.result, ("unknown", None))
        r.frame(30, mirror(AHEAD))
        self.assertEqual(r.result, ("band", -2))
        self.assertEqual(r.reversals, [])

    def test_missing_frame_cancels_nomination(self):
        r = EvidenceReplay()
        r.frame(0, EVEN)
        r.frame(30, AHEAD, revision=1)
        self.assertEqual(r.clock.pending, 2)
        r.frame(31, DIRECTION)
        self.assertIsNone(r.clock.pending)
        r.frame(32, UNKNOWN)
        self.assertEqual(r.result, ("unknown", None))

    def test_known_even_is_distinct_from_unknown_and_conflict(self):
        r = EvidenceReplay()
        r.frame(0, EVEN)
        self.assertEqual(r.result, ("band", 0))
        r.frame(1, (2, -2, 0, 0, 0), conflict=True)
        self.assertEqual(r.result, ("conflict", None))
        r.frame(2, (None,) * 5)
        self.assertEqual(r.result, ("unknown", None))

    def test_reversal_requires_confirmation(self):
        r = EvidenceReplay()
        r.frame(0, AHEAD)
        r.frame(30, mirror(AHEAD), revision=2)
        r.frame(31, mirror(AHEAD), events=(1,), revision=2)
        self.assertEqual(r.reversals, [])
        r.frame(32, mirror(AHEAD), events=(2,), revision=3)
        r.frame(60, mirror(AHEAD))
        self.assertEqual(r.reversals, [32])

    def test_late_results_cannot_clear_an_active_grade(self):
        r = EvidenceReplay()
        r.frame(30, AHEAD)
        r.frame(29, UNKNOWN)
        r.frame(31, DIRECTION, generation=0)
        self.assertEqual(r.result, ("band", 2))


if __name__ == "__main__":
    unittest.main()

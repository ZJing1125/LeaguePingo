"""Synthetic annotations only."""
import runpy
import unittest
from pathlib import Path

summarize = runpy.run_path(str(Path(__file__).with_name("35-calibration.py")))["summarize"]


def annotation(index, truth, prediction):
    return ["g1", f"c{index}", "16.23", "420", "adc", "holdout", "v1", "push", truth, prediction]


class Calibration(unittest.TestCase):
    def test_denominators(self):
        rows = [annotation(i, *pair) for i, pair in enumerate([
            ("same", "separate"), ("separate", "same"), ("same", "same"),
            ("no", "yes"), ("yes", "yes"), ("on-time", "late"), ("yes", "unknown")])]
        row, = summarize(rows)
        self.assertEqual(row["games"], 1)
        self.assertEqual(row["merge"]["rate"], 1)
        self.assertEqual(row["splitError"]["rate"], .5)
        self.assertEqual(row["falsePromotion"]["rate"], .5)
        self.assertEqual(row["lateWithdrawal"]["rate"], 1)
        self.assertEqual(row["unknown"]["rate"], 1/7)

    def test_unknown_and_isolation(self):
        first = annotation(1, "yes", "unknown")
        other = annotation(2, "no", "yes")
        other[5] = "calibration"
        with self.assertRaises(ValueError):
            summarize([first, other])
        other[0] = "g2"
        rows = summarize([first, other])
        self.assertEqual(len(rows), 2)
        self.assertIsNone(rows[1]["falsePromotion"]["rate"])

    def test_policy_comparison_requires_stable_reference(self):
        first = annotation(1, "no", "yes")
        other = annotation(1, "no", "no")
        other[6] = "v2"
        self.assertEqual(len(summarize([first, other])), 2)
        for index, changed in [(7, "split"), (8, "yes")]:
            bad = other.copy()
            bad[index] = changed
            with self.assertRaises(ValueError):
                summarize([first, bad])

    def test_policy_may_abstain_but_not_drop_cases(self):
        first = annotation(1, "no", "yes")
        second = annotation(2, "yes", "yes")
        revised = first.copy()
        revised[6] = "v2"
        with self.assertRaises(ValueError):
            summarize([first, second, revised])
        missing = second.copy()
        missing[6], missing[-1] = "v2", "unknown"
        a, b = summarize([first, second, revised, missing])
        self.assertEqual(a["cases"], b["cases"])
        self.assertEqual(b["unknown"]["rate"], .5)

    def test_reject_invalid(self):
        row = annotation(1, "same", "same")
        for batch in [[], [row, row], [annotation(2, "yes", "same")], [["PRIVATE", *row[1:]]]]:
            with self.assertRaises(ValueError):
                summarize(batch)


if __name__ == "__main__":
    unittest.main()

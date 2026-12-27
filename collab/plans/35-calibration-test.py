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

    def test_numeric_aliases_cannot_leak_games_or_duplicate_cases(self):
        row = annotation(1, "same", "same")
        for index, value in [(0, "g01"), (1, "c001"), (6, "v01")]:
            other = row.copy()
            other[index] = value
            if index == 0:
                other[5] = "calibration"
            with self.assertRaises(ValueError):
                summarize([row, other])

    def test_no_promotion_policy_does_not_look_perfect(self):
        result, = summarize([annotation(1, "yes", "no"), annotation(2, "yes", "unknown"),
                             annotation(3, "no", "no"), annotation(4, "same", "same")])
        self.assertIsNone(result["falsePromotion"]["rate"])
        self.assertEqual(result["missedPromotion"], {"numerator": 1, "denominator": 1, "rate": 1})
        self.assertEqual(result["promotionUnknown"]["rate"], 1/3)
        self.assertEqual(result["fightUnknown"]["rate"], 0)
        self.assertIsNone(result["withdrawalUnknown"]["rate"])

    def test_dynamic_denominators(self):
        for kind in ("transfer", "surprise", "reversal"):
            negative = "no-" + kind
            rows = [annotation(i, a, b) for i, (a, b) in enumerate([
                (kind, kind), (kind, negative), (negative, kind),
                (kind, "unknown"), (negative, negative)])]
            if kind == "reversal":
                for row in rows:
                    row[7] = "situation"
            result, = summarize(rows)
            metric = result["dynamics"][kind]
            self.assertEqual(metric["cases"], 5)
            self.assertEqual(metric["missed"]["rate"], .5)
            self.assertEqual(metric["falseDiscovery"]["rate"], .5)
            self.assertEqual(metric["positiveUnknown"]["rate"], 1/3)
            self.assertEqual(metric["unknown"]["rate"], 1/5)
            self.assertIsNone(result["falsePromotion"]["rate"])

    def test_no_history_cannot_be_scored_as_no_surprise(self):
        result, = summarize([annotation(1, "surprise", "unknown")])
        metric = result["dynamics"]["surprise"]
        self.assertEqual(metric["positiveUnknown"]["rate"], 1)
        self.assertIsNone(metric["missed"]["rate"])
        self.assertIsNone(metric["falseDiscovery"]["rate"])

    def test_reject_cross_task_and_mismatched_policy_cases(self):
        with self.assertRaises(ValueError):
            summarize([annotation(1, "reversal", "no-reversal")])
        with self.assertRaises(ValueError):
            summarize([annotation(1, "surprise", "no-transfer")])
        a = annotation(1, "transfer", "transfer")
        b = annotation(1, "surprise", "surprise")
        b[6] = "v2"
        with self.assertRaises(ValueError):
            summarize([a, b])

    def test_reject_invalid(self):
        row = annotation(1, "same", "same")
        for batch in [[], [row, row], [annotation(2, "yes", "same")], [["PRIVATE", *row[1:]]]]:
            with self.assertRaises(ValueError):
                summarize(batch)


if __name__ == "__main__":
    unittest.main()

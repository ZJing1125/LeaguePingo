"""Rift-only synthetic snapshots. No player grades or production constants."""
from dataclasses import dataclass, replace
from itertools import permutations, product
import unittest

ROLES = ("TOP", "JUNGLE", "MIDDLE", "BOTTOM", "UTILITY")


@dataclass(frozen=True)
class Seat:
    role: str | None
    level: int | None
    # Independently verified in a fixture, never inferred from level or role.
    core: bool = False
    growth_confirmed: bool | None = None


def team(levels):
    return tuple(Seat(r, n) for r, n in zip(ROLES, levels, strict=True))


def paired(side):
    return {r: matches[0] for r in ROLES
            if len(matches := [seat for seat in side if seat.role == r]) == 1}


def development(left, right, *, queue=420):
    if queue not in (420, 440) or len(left) != 5 or len(right) != 5:
        return None
    all_known = all(p.level is not None for p in (*left, *right))
    net = sum(p.level for p in left) - sum(p.level for p in right) if all_known else None
    ours, theirs = paired(left), paired(right)
    gaps = {r: ours[r].level - theirs[r].level for r in ROLES
            if r in ours and r in theirs
            and ours[r].level is not None and theirs[r].level is not None}
    report = {"net": net, "gaps": gaps}
    for name, side, sign in (("ours", ours, 1), ("theirs", theirs, -1)):
        leading = [r for r, gap in gaps.items() if gap * sign > 0]
        report[name] = {
            "lead_roles": leading,
            "lead_cores": [r for r in leading if side[r].core],
            "behind_cores": [r for r in gaps if gaps[r] * sign < 0 and side[r].core],
            "growth": {r: side[r].growth_confirmed for r in gaps},
            "share": (max(abs(gaps[r]) for r in leading) /
                      sum(abs(gaps[r]) for r in leading)) if len(gaps) == 5 and leading else None,
        }
    return report


class DevelopmentCases(unittest.TestCase):
    enemy = team([12, 11, 12, 10, 9])
    spread = team([13, 12, 13, 10, 9])
    focused = team([12, 11, 12, 13, 9])

    def test_same_total_different_distribution(self):
        a, b = [development(x, self.enemy) for x in (self.spread, self.focused)]
        self.assertEqual((a["net"], b["net"]), (3, 3))
        self.assertEqual((a["ours"]["share"], b["ours"]["share"]), (1/3, 1))
        self.assertEqual(b["ours"]["lead_cores"], [])

    def test_lead_can_hide_core_deficit(self):
        row = list(team([14, 12, 13, 9, 9]))
        row[3] = replace(row[3], core=True)
        d = development(row, self.enemy)
        self.assertEqual(d["net"], 3)
        self.assertEqual(d["ours"]["behind_cores"], ["BOTTOM"])
        self.assertEqual(d["ours"]["share"], .5)

    def test_multi_core_and_growth_are_separate(self):
        side = list(self.spread)
        side[0] = replace(side[0], core=True)
        side[2] = replace(side[2], core=True, growth_confirmed=True)
        d = development(side, self.enemy)
        self.assertEqual(d["ours"]["lead_cores"], ["TOP", "MIDDLE"])
        self.assertIsNone(d["ours"]["growth"]["TOP"])
        self.assertTrue(d["ours"]["growth"]["MIDDLE"])
        self.assertEqual(d["net"], 3)

    def test_missing_or_duplicate_role(self):
        for role in (None, "TOP"):
            row = list(self.spread)
            row[2] = replace(row[2], role=role)
            d = development(row, self.enemy)
            self.assertEqual(d["net"], 3)
            self.assertNotIn("MIDDLE", d["gaps"])
            if role:
                self.assertNotIn("TOP", d["gaps"])
            self.assertIsNone(d["ours"]["share"])

    def test_missing_level_and_mode(self):
        row = list(self.spread)
        row[0] = replace(row[0], level=None)
        d = development(row, self.enemy)
        self.assertIsNone(d["net"])
        self.assertEqual(len(d["gaps"]), 4)
        self.assertIsNone(development(row, self.enemy, queue=2400))
        self.assertIsNone(development(row, self.enemy, queue=450))

    def test_permutation_and_mirror(self):
        expected = development(self.focused, self.enemy)
        for order in permutations(self.focused):
            self.assertEqual(development(order, self.enemy), expected)
            reverse = development(self.enemy, order)
            self.assertEqual(reverse["net"], -expected["net"])
            self.assertEqual(reverse["theirs"], expected["ours"])

    def test_equal_total_can_mask_opposite_lanes(self):
        d = development(team([13, 11, 12, 9, 9]), self.enemy)
        self.assertEqual(d["net"], 0)
        self.assertEqual(d["ours"]["lead_roles"], ["TOP"])
        self.assertEqual(d["theirs"]["lead_roles"], ["BOTTOM"])


if __name__ == "__main__":
    patterns = [x for x in product(range(-3, 4), repeat=5) if sum(x) == 3]
    print("Net +3 vectors:", len(patterns), "with a losing role:", sum(min(x) < 0 for x in patterns))
    unittest.main()

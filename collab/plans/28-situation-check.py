"""Offline counterfactuals on one synthetic Rift roster. No production defaults."""
from dataclasses import dataclass, replace
from pathlib import Path
from runpy import run_path
import unittest

HERE = Path(__file__).resolve().parent
prior = run_path(str(HERE / "27-replay.py"))
world = run_path(str(HERE / "16-evidence-replay.py"))
assessment = world["assessment"]
core, carry = prior["core"], prior["carry"]
ROUTES = ("teamfight", "split_push", "objective", "setup")


@dataclass(frozen=True)
class Scenario:
    # Aggregate objective contrast supplied independently of player attribution.
    objectives: int | None = 2
    # One route per supported opponent for this fixture only.
    routes: tuple = (("A", "teamfight"),)
    defence_completed: bool | None = False
    exposure: bool | None = True
    comparison: bool = True

    def vector(self):
        return (1, -1, self.objectives, 0, 0)


def personal(s):
    # C's specific exposure requires a missing defence in this scenario.
    # Completing the item does not prove immunity or identify a new top threat.
    if s.defence_completed is None:
        return ("unknown", None)
    if s.defence_completed:
        return ("complete", None)
    if s.exposure is not True:
        return ("unfinished", None)
    return ("unfinished", "C" if s.comparison else "conditional")


def paths(s):
    selected = dict(s.routes)
    if len(selected) != len(s.routes) or not selected.keys() <= set("ABCDE"):
        raise ValueError("invalid opponent")
    if not set(selected.values()) <= set(ROUTES):
        raise ValueError("invalid route")
    return selected


class Match:
    def __init__(self, hide_b=False):
        self.previous_paths = {}
        self.global_state = world["EvidenceReplay"]()
        ratings = core["roster"]([92, 71, 65, 58, 50])
        if hide_b:
            ratings[1] = replace(ratings[1], visible=False)
        self.comparable = {r.seat for r in ratings if r.visible}
        self.team = core["Team"](1, ratings)

    def interval(self, index, scenario):
        # One independent contribution window, many clock samples.
        routes = paths(scenario)
        if index != self.team.last + 1:
            raise ValueError("expected next interval")
        supported = set()
        for seat in "ABCDE":
            flags = {name: routes.get(seat) == name for name in ROUTES}
            verdict = carry["trial"]((90,) * 5, routes=carry["Routes"](**flags))
            if verdict == "candidate":
                supported.add(seat)
        self.team.observe(1, index, supported)
        for second in range(index * 30, (index + 1) * 30):
            self.global_state.frame(second, scenario.vector())
        state = self.global_state
        # Never label a previous confirmed advantage as the current fact
        # while a contradictory result awaits confirmation.
        overall = ("pending", None) if state.clock.pending is not None else state.result
        # An established player cannot lend confidence to a newly observed path.
        confirmed = {k for k in self.team.current & supported
                     if self.previous_paths.get(k) == routes[k]}
        self.previous_paths = {k: routes[k] for k in supported}
        return {
            "overall": overall,
            "reversals": tuple(state.reversals),
            "routes": frozenset((k, routes[k]) for k in confirmed),
            "review": frozenset((confirmed - self.team.initial) & self.comparable),
            "personal": personal(scenario),
        }


BASE = Scenario()
SECOND = replace(BASE, routes=BASE.routes + (("B", "split_push"),))
LOST = replace(BASE, objectives=-2)


def sequence(*changes, hide_b=False):
    match = Match(hide_b)
    return [match.interval(i, s) for i, s in enumerate((BASE, BASE, *changes))]


def sensitivity(before, after):
    # Re-evaluate both observations under each fixed reference separately.
    result = {}
    for name in ("EARLY", "MID", "LATE", "EQUAL"):
        weights = assessment[name]
        grades = tuple(assessment["classify"](s.vector(), weights) for s in (before, after))
        trend = assessment["trend"](before.vector(), after.vector(), weights, weights)
        result[name] = (grades, trend)
    return result


def explanation(before, after, confirmed_reversal):
    """Research wording limit for an initially favourable team perspective."""
    pairs = sensitivity(before, after).values()
    if not all(start[0] == "band" and start[1] > 0 and trend == -1
               for (start, _), trend in pairs):
        return None
    if confirmed_reversal and all(end[0] == "band" and end[1] < 0
                                  for (_, end), _ in pairs):
        return "reversed"
    return "weakened"


def changed(left, right):
    return {k for k in left if left[k] != right[k]}


class Situation(unittest.TestCase):
    def test_single_factor(self):
        reference = sequence(BASE, BASE)[-1]
        for case, affected in (
            (LOST, {"overall", "reversals"}),
            (SECOND, {"routes", "review"}),
            (replace(BASE, defence_completed=True), {"personal"}),
            (replace(BASE, exposure=None), {"personal"}),
            (replace(BASE, comparison=False), {"personal"}),
        ):
            with self.subTest(case=case):
                self.assertEqual(changed(reference, sequence(case, case)[-1]), affected)

    def test_concurrent_but_distinct(self):
        turn = replace(SECOND, objectives=-2)
        final = replace(turn, defence_completed=True)
        _, opening, candidate, verified, protected = sequence(turn, turn, final)
        self.assertEqual(opening["overall"], ("band", 1))
        self.assertEqual(candidate["overall"], ("pending", None))
        self.assertEqual(candidate["routes"], {("A", "teamfight")})
        self.assertEqual(verified["overall"], ("band", -1))
        self.assertEqual(verified["reversals"], (90,))
        self.assertEqual(verified["routes"], set(SECOND.routes))
        self.assertEqual(verified["personal"], ("unfinished", "C"))
        self.assertEqual(protected["personal"], ("complete", None))
        self.assertEqual(changed(verified, protected), {"personal"})

    def test_hidden_prior_only_disables_review(self):
        visible = sequence(SECOND, SECOND)[-1]
        hidden = sequence(SECOND, SECOND, hide_b=True)[-1]
        self.assertEqual(visible["review"], {"B"})
        self.assertEqual(changed(visible, hidden), {"review"})

    def test_coverage_and_unknowns(self):
        self.assertEqual(personal(replace(BASE, comparison=False)), ("unfinished", "conditional"))
        self.assertEqual(personal(replace(BASE, defence_completed=None)), ("unknown", None))
        missing = replace(BASE, objectives=None)
        *_, gap, recovered = sequence(LOST, missing, LOST)
        self.assertEqual(gap["overall"], ("unknown", None))
        self.assertEqual(recovered["overall"], ("band", -1))
        self.assertFalse(recovered["reversals"])

    def test_same_opponent_changes_path(self):
        for name in ROUTES[1:]:
            new = replace(BASE, routes=(("A", name),))
            _, opening, changed_once, repeated = sequence(new, new)
            self.assertEqual(opening["routes"], set(BASE.routes))
            self.assertFalse(changed_once["routes"])
            self.assertEqual(repeated["routes"], set(new.routes))
            self.assertFalse(sequence(new, BASE)[-1]["routes"])

    def test_all_combinations(self):
        # Each result must match its isolated control, even with simultaneous changes.
        for objective in (-2, -1, 0, 1, 2, None):
            for route in (BASE.routes, SECOND.routes, (), (("B", "split_push"),)):
                for complete in (False, True, None):
                    case = Scenario(objective, route, complete)
                    outcome = sequence(case, case)[-1]
                    for control, keys in (
                        (Scenario(objectives=objective), ("overall", "reversals")),
                        (Scenario(routes=route), ("routes", "review")),
                        (Scenario(defence_completed=complete), ("personal",)),
                    ):
                        isolated = sequence(control, control)[-1]
                        for key in keys:
                            self.assertEqual(outcome[key], isolated[key], (case, key))

    def test_route_replacement(self):
        alone = replace(BASE, routes=(("B", "split_push"),))
        *_, first, next_one = sequence(alone, alone)
        self.assertFalse(first["routes"])
        self.assertEqual(next_one["routes"], set(alone.routes))
        self.assertEqual(first["overall"], next_one["overall"])
        with self.assertRaises(ValueError):
            sequence(replace(BASE, routes=BASE.routes * 2))

    def test_every_interruption_between_ticks(self):
        for interruption in range(31, 60):
            for contrary in (BASE.vector(), (0,) * 5):
                replay = world["EvidenceReplay"]()
                for sec in range(91):
                    row = BASE.vector() if sec < 30 else LOST.vector()
                    replay.frame(sec, contrary if sec == interruption else row)
                    if sec == interruption:
                        self.assertIsNone(replay.clock.pending)
                    if sec == 60:
                        self.assertFalse(replay.reversals)
                self.assertEqual(replay.reversals, [90])

    def test_weakening_more_robust_than_reversal(self):
        results = sensitivity(BASE, LOST)
        for name, (grades, trend) in results.items():
            self.assertEqual(trend, -1)
            self.assertEqual(grades[0], ("band", 1))
            self.assertEqual(grades[1], ("band", -1 if name in ("MID", "EQUAL") else 0))
        self.assertEqual(explanation(BASE, LOST, True), "weakened")
        self.assertIsNone(explanation(BASE, replace(BASE, objectives=None), True))
        for _, trend in sensitivity(BASE, replace(LOST, objectives=None)).values():
            self.assertIsNone(trend)

    def test_reversal_requires_both_direction_and_confirmation(self):
        class Mirrored(Scenario):
            def vector(self):
                return world["mirror"](BASE.vector())

        self.assertEqual(explanation(BASE, Mirrored(), False), "weakened")
        self.assertEqual(explanation(BASE, Mirrored(), True), "reversed")

    def test_no_time_only_reversal(self):
        early, late = assessment["EARLY"], assessment["LATE"]
        row = (2, 1, 0, -2, -2)
        self.assertGreater(assessment["score"](row, early), 0)
        self.assertLess(assessment["score"](row, late), 0)
        self.assertEqual(assessment["trend"](row, row, early, late), 0)


if __name__ == "__main__":
    unittest.main(verbosity=2)

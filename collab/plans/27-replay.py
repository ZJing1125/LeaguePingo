"""Synthetic, offline only. Run with python3 -B collab/plans/27-replay.py."""
import json
import runpy
import subprocess
import tempfile
import unittest
from dataclasses import replace
from pathlib import Path

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
core = runpy.run_path(str(HERE / "18-core-check.py"))
carry = runpy.run_path(str(HERE / "20-carry-check.py"))


def observations():
    target = ROOT / "internal/livegame/analysis27_test.go"
    if target.exists():
        raise FileExistsError(target)
    with tempfile.TemporaryDirectory() as d:
        overlay = Path(d) / "overlay.json"
        overlay.write_text(json.dumps({"Replace": {
            str(target): str(HERE / "_replay/observations_test.go")
        }}))
        run = subprocess.run(["go", "test", "-overlay=" + str(overlay), "-race",
                              "-count=1", "-run", "^TestReplay27$", "-v",
                              "./internal/livegame"], cwd=ROOT, stdout=subprocess.PIPE,
                             text=True)
        if run.returncode:
            print(run.stdout)
            run.check_returncode()
        [payload] = [line.split("REPLAY27=", 1)[1] for line in run.stdout.splitlines()
                     if "REPLAY27=" in line]
        return json.loads(payload)


def indexed(rows):
    # Unique in this fixture only. A mirrored champion has two distinct keys.
    out = {(s["Allied"], s["ChampionID"]): s for s in rows}
    if len(rows) != 10 or len(out) != 10 or sum(s["Self"] for s in rows) != 1:
        raise ValueError("ambiguous roster")
    return out


def facts(data, *, paired=None, mode="rift"):
    previous, current = (indexed(data[k]) for k in ("before", "after"))
    me, = [k for k, s in current.items() if s["Self"]]
    if previous.keys() != current.keys() or not previous[me]["Self"]:
        raise ValueError("changed roster")
    a, b = previous[me], current[me]
    result = {}
    if a["KDAKnown"] and b["KDAKnown"]:
        result["frequency"] = (a["Takedowns"], b["Takedowns"], data["rateChange"])
    if a["ParticipationKnown"] and b["ParticipationKnown"]:
        result["share"] = (a["Participation"], b["Participation"])
    if mode == "rift" and paired in current and not current[paired]["Allied"]:
        if all(s["EndLevelKnown"] for s in (a, b, previous[paired], current[paired])):
            result["level_gap"] = tuple(p[me]["EndLevel"] - p[paired]["EndLevel"]
                                        for p in (previous, current))
    return result


def costs(gaps, *, alternative, threat):
    result = {"baseline": gaps[0]}
    if alternative and threat:
        result["alternative"] = gaps[1]
        result["extra"] = gaps[1] - gaps[0]
    return result


def findings(evidence):
    # These are explicit scenario inputs, not live classifiers.
    dependencies = {
        "phase": ("global",),
        "personal": ("milestone", "inventory"),
        "opposing_core": ("sustained", "route"),
        "personal_threat": ("exposure", "comparison", "vulnerability"),
    }
    out = {}
    for name, keys in dependencies.items():
        if not all(k in evidence for k in keys):
            continue
        values = [evidence[k] for k in keys]
        if len({subject for subject, _ in values}) == 1:
            out[name] = (values[0][0], min(end for _, end in values))
    return out


class Preview:
    """Single-threaded event trace. Removals take effect during a hold, additions wait."""
    def __init__(self, generation):
        self.generation = generation
        self.sequence = -1
        self.available = {}
        self.held = None

    def publish(self, generation, sequence, entries):
        if generation != self.generation or sequence <= self.sequence:
            return
        self.sequence = sequence
        self.available = dict(entries)
        if self.held is not None:
            self.held = {k: (v, min(end, self.available[k][1]))
                         for k, (v, end) in self.held.items()
                         if k in self.available and self.available[k][0] == v}

    def press(self):
        if self.held is None:
            self.held = self.available.copy()

    def visible(self, now):
        return {k: value for k, (value, expiry) in (self.held or {}).items()
                if now < expiry}

    def release(self):
        self.held = None

    def reset(self):
        self.generation += 1
        self.sequence = -1
        self.available.clear()
        if self.held is not None:
            self.held.clear()


class Replay(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.data = observations()

    def test_participation(self):
        self.assertEqual(facts(self.data["full"]),
                         {"frequency": (1, 2, .5), "share": (1, .5)})
        self.assertEqual(facts(self.data["missing"]), {"frequency": (1, 2, .5)})
        self.assertEqual(facts(self.data["zero"]), {"frequency": (0, 0, 0)})

    def test_pairing(self):
        data = self.data["full"]
        pair = (False, 24)
        reordered = dict(data, after=data["after"][::-1])
        self.assertEqual(facts(reordered, paired=pair)["level_gap"], (2, 1))
        self.assertEqual(facts(self.data["tied"], paired=pair)["level_gap"], (1, 0))
        for args in ({}, {"paired": (True, 103)}, {"paired": pair, "mode": "aram"}):
            self.assertNotIn("level_gap", facts(data, **args))
        with self.assertRaises(ValueError):
            facts(dict(data, after=data["after"][:9] + data["after"][:1]))

    def test_transfer(self):
        # Opponents by champion in this synthetic generation. The five dimensions
        # and routes are independent research inputs, never derived from assists.
        enemies = [s["ChampionID"] for s in self.data["full"]["after"] if not s["Allied"]]
        for visible in (True, False):
            rows = [core["Rating"](k, v) for k, v in zip(enemies, [92, 71, 65, 58, 50])]
            rows[1] = replace(rows[1], visible=visible)
            team = core["Team"](1, rows[::-1])
            self.assertEqual(team.initial, {24})
            for i, (routes, expected) in enumerate([
                ({24}, set()), ({24}, {24}), ({24, 89}, {24}),
                ({24, 89}, {24, 89}), ({89}, {24, 89}), ({89}, {89})
            ]):
                candidates = {k for k in enemies if carry["trial"](
                    (90,) * 5, routes=carry["Routes"](teamfight=k in routes,
                    objective=False, split_push=False, setup=False)) == "candidate"}
                team.observe(1, i, candidates)
                self.assertEqual(team.current, expected)
            comparable = {r.seat for r in rows if r.visible}
            review = (team.current - team.initial) & comparable
            self.assertEqual(review, {89} if visible else set())
            team.observe(1, 6, None)
            self.assertFalse(team.current)

    def test_independent_dependencies(self):
        # Synthetic upstream findings with separate lifetimes in seconds.
        evidence = {
            "global": ("mid", 4), "milestone": ("unfinished", 4),
            "inventory": ("unfinished", 4), "sustained": (24, 4),
            "route": (24, 4), "exposure": (89, 2), "comparison": (89, 4),
            "vulnerability": (89, 4),
        }
        base = findings(evidence)
        self.assertEqual(base["personal_threat"], (89, 2))
        for key, claim in (("global", "phase"), ("inventory", "personal"),
                           ("route", "opposing_core"), ("comparison", "personal_threat")):
            reduced = evidence.copy()
            del reduced[key]
            self.assertEqual(findings(reduced), {k: v for k, v in base.items() if k != claim})
        conflict = dict(evidence, comparison=(24, 4))
        self.assertNotIn("personal_threat", findings(conflict))
        view = Preview(1)
        view.publish(1, 1, base)
        view.press()
        self.assertEqual(len(view.visible(1)), 4)
        self.assertEqual(view.visible(2), {"phase": "mid", "personal": "unfinished",
                                           "opposing_core": 24})
        del evidence["inventory"]
        view.publish(1, 2, findings(evidence))
        self.assertEqual(view.visible(3), {"phase": "mid", "opposing_core": 24})
        self.assertFalse(view.visible(4))

    def test_alternative(self):
        one, two = self.data["gaps"]
        self.assertEqual([one, two], [[1500, 1250], [300, 1250]], self.data["version"])
        self.assertEqual([costs(g, alternative=True, threat=True)["extra"]
                          for g in (one, two)], [-250, 950])
        for alt, risk in ((False, True), (True, False)):
            self.assertEqual(costs(two, alternative=alt, threat=risk), {"baseline": 300})

    def test_stale_before_press(self):
        view = Preview(1)
        view.publish(1, 1, {"phase": ("mid", 4)})
        view.press()
        self.assertFalse(view.visible(4))
        view.publish(1, 2, {"phase": ("mid", 8)})
        self.assertFalse(view.visible(5))
        view.release()
        view.press()
        self.assertEqual(view.visible(5), {"phase": "mid"})
        view.publish(1, 3, {"phase": ("late", 9)})
        self.assertFalse(view.visible(6))

    def test_no_progressive_fill(self):
        view = Preview(7)
        entries = {k: (v, 4) for k, v in facts(self.data["full"]).items()}
        view.press()
        view.publish(7, 1, entries)
        view.press()  # key repeat
        self.assertFalse(view.visible(1))
        view.release()
        view.press()
        self.assertEqual(view.visible(1), facts(self.data["full"]))
        view.publish(7, 2, {})
        view.publish(7, 1, entries)
        view.publish(7, 2, entries)
        view.release()
        view.press()
        self.assertFalse(view.visible(2))
        view.publish(7, 3, entries)
        view.reset()
        view.publish(7, 4, entries)
        view.release()
        view.press()
        self.assertFalse(view.visible(3))
        view.release()
        view.publish(8, 1, entries)
        view.press()
        self.assertTrue(view.visible(3))
        view.release()
        self.assertFalse(view.visible(3))


if __name__ == "__main__":
    unittest.main(verbosity=2)

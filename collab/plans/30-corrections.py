"""Offline, single-threaded corrections to complete synthetic snapshots."""
from dataclasses import replace
from itertools import permutations
from pathlib import Path
from runpy import run_path
import unittest


def load(name):
    return run_path(str(Path(__file__).with_name(name)))


events = load("29-attribution-check.py")
prior = load("27-replay.py")
voice = load("14-voice-check.py")
core, carry = prior["core"], prior["carry"]
KILL = replace(events["FIRST"], until=180)
BARON = replace(events["BARON"], until=140)
TEAM = replace(BARON, actor=None, assists=None)
OTHER = replace(BARON, actor="D")
ENEMY = replace(BARON, side=-1, actor="H", assists=("I",))
RULES = {"positive": voice["Rule"](True, False, False)}


def project(records, now, generation, *, route=False, visible=True):
    """Rebuild from the corrected evidence, never count revisions as windows."""
    facts = events["snapshot"](records, now, generation)
    ends = {key: min(r.until for r in records if r.key == key) for key in facts}
    out = {}
    roles = events["roles"](facts, 1)  # B is the player in this fixture
    for key, fact in facts.items():
        out["team", key] = (fact.side, ends[key])
        if key in roles:
            out["me", key] = (roles[key], ends[key])

    # This fixture independently stipulates two relevant observations supporting
    # the same proposed change. No direction is inferred from a kill or Baron.
    fight, baron = facts.get("k1"), facts.get("b1")
    if not (fight and baron and fight.kind == "ChampionKill" and baron.kind == "BaronKill"
            and fight.side == baron.side == 1 and fight.episode == "fight"
            and baron.episode == "baron"):
        return out
    end = min(ends["k1"], ends["b1"])
    clock = events["Replay"]()
    clock.frame(1, 90, -1, revision=0)
    clock.frame(1, 100, 1, events=("fight",), revision=1)
    clock.frame(1, 115, 1, events=("baron",), revision=2)
    if clock.grade == 1:
        out["trend"] = ("confirmed", end)

    # Synthetic prior independent window and five dimensions. Current objective
    # route needs external corroboration AND a matching credit. Last hit alone
    # cannot promote the player. No hard-coded values here are product settings.
    ratings = core["roster"]([92, 71, 65, 58, 50])
    ratings[1] = replace(ratings[1], visible=visible)
    team = core["Team"](generation, ratings)
    team.observe(generation, 0, {"B"})
    valid = route and roles.get("b1") == "last_hit" and "k1" in roles
    verdict = carry["trial"]((90,) * 5, routes=carry["Routes"](objective=valid))
    team.observe(generation, 1, {"B"} if verdict == "candidate" else set())
    if "B" in team.current:
        out["core"] = ("B", end)
        if visible and "B" not in team.initial:
            out["review"] = ("B", end)
    return out


class Stream:
    """Monotone batch revisions. Original event deadlines can only shorten."""
    def __init__(self):
        self.preview = prior["Preview"](1)
        self.now = 0
        self.clear()

    def clear(self):
        self.revision = -1
        self.deadlines = {}
        self.entries = {}
        self.cue = None
        self.seen = set()

    def reset(self):
        self.preview.reset()
        self.clear()
        self.now = 0

    def advance(self, now):
        if now < self.now:
            raise ValueError("non-monotone clock")
        self.now = now
        self.entries = {k: v for k, v in self.entries.items() if v[1] > now}
        if self.cue and self.cue.expires <= now:
            self.cue = None

    def receive(self, now, revision, records, *, generation=1, route=False, visible=True):
        self.advance(now)
        if generation != self.preview.generation or revision <= self.revision:
            return
        if any(r.generation != generation or r.at > now for r in records):
            raise ValueError("invalid complete batch")
        self.revision = revision
        for r in records:
            self.deadlines[r.key] = min(self.deadlines.get(r.key, r.until), r.until)
        rows = [replace(r, until=self.deadlines[r.key]) for r in records]
        self.entries = project(rows, now, generation, route=route, visible=visible)
        self.preview.publish(generation, revision, self.entries)

        # One simulated dispatch opportunity per event, including after ABA.
        value, until = self.entries.get(("me", "b1"), (None, None))
        if value != "last_hit":
            self.cue = None
        elif "b1" not in self.seen:
            self.seen.add("b1")
            self.cue = voice["Cue"](generation, "positive", 1, until)
        elif self.cue:
            self.cue = replace(self.cue, expires=until)

    def dispatch(self, now, state, rules=RULES):
        self.advance(now)
        cue, self.cue = self.cue, None
        if cue and ("me", "b1") in self.entries:
            return voice["route"](cue, rules, session=self.preview.generation,
                                  now=now, state=state)
        return None


class Corrections(unittest.TestCase):
    def setUp(self):
        self.s = Stream()

    def test_enrich_dispute_correct_expire(self):
        s = self.s
        s.receive(115, 1, [KILL, TEAM], route=True)
        base = set(s.entries)
        self.assertEqual(base, {("team", "k1"), ("me", "k1"), ("team", "b1"), "trend"})
        s.receive(116, 2, [KILL, BARON], route=True)
        self.assertEqual(set(s.entries) - base, {("me", "b1"), "core", "review"})
        self.assertIsNotNone(s.cue)
        s.receive(117, 3, [KILL, BARON, OTHER], route=True)
        self.assertEqual(set(s.entries), base)
        self.assertIsNone(s.cue)
        s.receive(118, 4, [KILL, OTHER], route=True)
        self.assertEqual(set(s.entries), base)
        s.advance(140)
        self.assertEqual(set(s.entries), {("team", "k1"), ("me", "k1")})
        s.advance(180)
        self.assertFalse(s.entries)

    def test_team_conflict_then_opposite_correction(self):
        s = self.s
        s.receive(115, 1, [KILL, BARON], route=True)
        s.receive(116, 2, [KILL, BARON, ENEMY], route=True)
        self.assertEqual(set(s.entries), {("team", "k1"), ("me", "k1")})
        s.receive(117, 3, [KILL, ENEMY], route=True)
        self.assertEqual(s.entries["team", "b1"][0], -1)
        self.assertNotIn("trend", s.entries)
        self.assertIsNone(s.dispatch(118, "quiet"))

    def test_no_upgrade_by_repeated_credit(self):
        for rev in range(1, 12):
            self.s.receive(115 + rev, rev, [KILL, BARON] * rev)
            self.assertNotIn("core", self.s.entries)
            self.assertNotIn("review", self.s.entries)
        self.s.receive(128, 12, [KILL, BARON], route=True, visible=False)
        self.assertIn("core", self.s.entries)
        self.assertNotIn("review", self.s.entries)

    def test_independence_lost(self):
        self.s.receive(115, 1, [BARON, KILL], route=True)
        self.s.receive(116, 2, [KILL, replace(BARON, episode="fight")], route=True)
        self.assertIn(("me", "b1"), self.s.entries)
        self.assertTrue({"trend", "core", "review"}.isdisjoint(self.s.entries))

    def test_order_and_retraction(self):
        batches = {1: [KILL, TEAM], 2: [KILL, BARON], 3: [KILL, BARON, OTHER], 4: []}
        for order in permutations(batches):
            s = Stream()
            for i, rev in enumerate(order):
                s.receive(116 + i, rev, batches[rev], route=True)
            s.receive(120, 4, [KILL, BARON], route=True)
            self.assertFalse(s.entries)
            self.assertIsNone(s.dispatch(121, "quiet"))

    def test_hold_never_refills(self):
        s = self.s
        s.receive(115, 1, [KILL, TEAM])
        s.preview.press()
        original = s.preview.visible(115)
        s.receive(116, 2, [KILL, BARON], route=True)
        self.assertEqual(s.preview.visible(116), original)
        s.preview.release()
        s.preview.press()
        self.assertIn("core", s.preview.visible(116))
        s.receive(117, 3, [KILL, BARON, OTHER], route=True)
        s.receive(118, 4, [KILL, BARON], route=True)
        self.assertEqual(s.preview.visible(118), original)
        self.assertIsNone(s.dispatch(119, "quiet"))
        s.preview.release()
        s.preview.press()
        self.assertIn("review", s.preview.visible(119))
        self.assertEqual(set(s.preview.visible(140)), {("team", "k1"), ("me", "k1")})

    def test_old_deadline_survives_retraction(self):
        s = self.s
        s.receive(115, 1, [BARON])
        s.receive(116, 2, [])
        s.receive(141, 3, [replace(BARON, until=300)])
        self.assertFalse(s.entries)
        self.assertIsNone(s.dispatch(142, "quiet"))

    def test_reset_rejects_previous_generation(self):
        s = self.s
        s.receive(115, 1, [KILL, BARON], route=True)
        s.preview.press()
        s.reset()
        s.receive(1, 50, [KILL, BARON])
        self.assertFalse(s.preview.visible(1))
        self.assertFalse(s.entries)
        self.assertIsNone(s.cue)
        s.receive(115, 1, [replace(BARON, generation=2)], generation=2)
        self.assertEqual(s.dispatch(116, "quiet"), "pack")

    def test_reset_preserves_actual_key_state(self):
        for holding in (True, False):
            s = Stream()
            s.receive(115, 1, [KILL, BARON])
            if holding:
                s.preview.press()
            s.reset()
            s.receive(115, 1, [replace(BARON, generation=2)], generation=2)
            s.preview.press()
            if holding:  # Repeat while held across a switch must not reveal new facts.
                self.assertFalse(s.preview.visible(115))
                s.preview.release()
                s.preview.press()
            self.assertEqual(s.preview.visible(115),
                             {("me", "b1"): "last_hit", ("team", "b1"): 1})

    def test_downgrade_to_assist_during_hold(self):
        s = self.s
        s.receive(115, 1, [KILL, BARON], route=True)
        s.preview.press()
        corrected = replace(OTHER, assists=("B", "C"))
        s.receive(116, 2, [KILL, corrected], route=True)
        self.assertNotIn(("me", "b1"), s.preview.visible(116))
        self.assertNotIn("core", s.entries)
        self.assertIsNone(s.dispatch(117, "quiet"))
        s.preview.release()
        s.preview.press()
        self.assertEqual(s.preview.visible(117)["me", "b1"], "assist")

    def test_shortened_deadline_and_silent_expiry(self):
        s = self.s
        s.receive(115, 1, [KILL, BARON], route=True)
        s.preview.press()
        s.receive(116, 2, [KILL, replace(BARON, until=118)], route=True)
        s.receive(117, 3, [KILL, BARON], route=True)
        self.assertEqual(s.cue.expires, 118)
        s.advance(118)
        self.assertIsNone(s.cue)
        self.assertEqual(set(s.entries), {("team", "k1"), ("me", "k1")})
        self.assertEqual(set(s.preview.visible(118)), set(s.entries))

    def test_dispatch_rechecks_conditions(self):
        for state, now, enabled, expected in [
            ("combat", 116, True, None), ("unknown", 116, True, None),
            ("quiet", 140, True, None), ("quiet", 116, False, None),
            ("quiet", 116, True, "pack"),
        ]:
            s = Stream()
            s.receive(115, 1, [KILL, BARON])
            self.assertEqual(s.dispatch(now, state, RULES if enabled else {}), expected)
            s.receive(now, 2, [KILL, BARON])
            self.assertIsNone(s.dispatch(now, "quiet"))


if __name__ == "__main__":
    unittest.main(verbosity=2)

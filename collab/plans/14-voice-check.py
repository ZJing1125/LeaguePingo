"""Synthetic routing checks only. No audio, network, game or OS speech access."""
from dataclasses import dataclass, replace
import unittest


@dataclass(frozen=True)
class Rule:
    enabled: bool
    combat: bool
    unknown: bool


@dataclass(frozen=True)
class Cue:
    session: int
    category: str
    event: int
    expires: int


def route(cue, rules, *, session=1, now=10, state="unknown", muted=False,
          clip="verified", local_voice=True, started=False):
    if muted or started or cue.session != session or now >= cue.expires:
        return None
    rule = rules.get(cue.category)
    if not rule or not rule.enabled:
        return None
    if state == "combat" and not rule.combat:
        return None
    if state not in ("combat", "quiet") and not rule.unknown:
        return None
    if clip == "verified":
        return "pack"
    return "local-tts" if local_voice else None


class VoiceCases(unittest.TestCase):
    def setUp(self):
        self.rules = {"timer": Rule(True, True, True), "build": Rule(True, False, False)}
        self.cue = Cue(1, "timer", 42, 12)

    def test_pack_needs_no_voice(self):
        self.assertEqual(route(self.cue, self.rules, local_voice=False), "pack")

    def test_local_fallback_or_silence(self):
        for status in ("missing", "invalid", "wrong-language", "not-licensed", "dynamic"):
            self.assertEqual(route(self.cue, self.rules, clip=status), "local-tts")
            self.assertIsNone(route(self.cue, self.rules, clip=status, local_voice=False))

    def test_categories_do_not_inherit_permissions(self):
        build = replace(self.cue, category="build")
        for state in ("unknown", "combat", "unsupported"):
            for clip in ("verified", "missing"):
                self.assertIsNone(route(build, self.rules, state=state, clip=clip))
                self.assertIsNotNone(route(self.cue, self.rules, state=state, clip=clip))
        self.assertEqual(route(build, self.rules, state="quiet"), "pack")

    def test_unknown_permission_is_separate(self):
        self.rules["timer"] = Rule(True, True, False)
        self.assertIsNone(route(self.cue, self.rules))
        self.assertEqual(route(self.cue, self.rules, state="combat"), "pack")

    def test_disable_before_fallback(self):
        self.assertEqual(route(self.cue, self.rules), "pack")
        self.rules["timer"] = Rule(False, True, True)
        self.assertIsNone(route(self.cue, self.rules, clip="failed-before-start"))

    def test_no_late_or_duplicate_fallback(self):
        for change in (dict(session=2), dict(now=12), dict(muted=True), dict(started=True)):
            self.assertIsNone(route(self.cue, self.rules, clip="failed", **change))

    def test_unknown_category(self):
        self.assertIsNone(route(replace(self.cue, category="new"), self.rules))


if __name__ == "__main__":
    unittest.main()

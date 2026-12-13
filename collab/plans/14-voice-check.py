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
          clip="verified", local_voice=True, started=False, mode="pack"):
    if mode not in ("pack", "system"):
        return None
    if muted or started or cue.session != session or now >= cue.expires:
        return None
    rule = rules.get(cue.category)
    if not rule or not rule.enabled:
        return None
    if state == "combat" and not rule.combat:
        return None
    if state not in ("combat", "quiet") and not rule.unknown:
        return None
    if mode == "pack" and clip == "verified":
        return "pack"
    return "local-tts" if local_voice else None


class FirstUse:
    """Offline model. Only explicit choices may start a download or enable speech."""
    def __init__(self):
        self.mode = "off"
        self.pending = None

    def preview(self, source, available):
        return source if available and source in ("pack", "system") else None

    def choose(self, mode, *, installed=False, local_voice=True):
        self.pending = None
        if mode == "pack" and not installed:
            self.pending = object()
        elif mode == "off" or mode == "pack" or (mode == "system" and local_voice):
            self.mode = mode
        return self.pending

    def finish(self, request, verified):
        if request is None or request is not self.pending:
            return
        self.pending = None
        if verified:
            self.mode = "pack"


class FirstUseCases(unittest.TestCase):
    def setUp(self):
        self.setup = FirstUse()
        self.rules = {"timer": Rule(True, True, True)}

    def play(self, **options):
        return route(Cue(1, "timer", 42, 12), self.rules, mode=self.setup.mode, **options)

    def test_previews_do_not_enable_or_download(self):
        for source in ("pack", "system"):
            self.assertEqual(self.setup.preview(source, True), source)
            self.assertIsNone(self.setup.preview(source, False))
            self.assertIsNone(self.setup.pending)
            self.assertIsNone(self.play())

    def test_skip_or_cancel_ignores_late_completion(self):
        for downloading in (False, True):
            request = self.setup.choose("pack") if downloading else None
            self.setup.choose("off")
            self.setup.finish(request, True)
            self.assertIsNone(self.play())

    def test_system_choice_bypasses_existing_pack(self):
        request = self.setup.choose("pack")
        self.setup.choose("system")
        self.setup.finish(request, True)
        self.assertEqual(self.play(), "local-tts")
        self.assertIsNone(self.play(local_voice=False))

    def test_missing_system_voice_does_not_download(self):
        self.assertIsNone(self.setup.choose("system", local_voice=False))
        self.assertIsNone(self.play())

    def test_failed_install_preserves_previous_choice(self):
        self.setup.choose("system")
        request = self.setup.choose("pack")
        self.setup.finish(request, False)
        self.assertEqual(self.play(), "local-tts")

    def test_only_latest_verified_download_activates_pack(self):
        first = self.setup.choose("pack")
        retry = self.setup.choose("pack")
        self.setup.finish(first, True)
        self.assertIsNone(self.play())
        self.setup.finish(retry, True)
        self.assertEqual(self.play(), "pack")
        self.assertEqual(self.play(clip="missing"), "local-tts")

    def test_installed_pack_requires_no_new_request(self):
        self.assertIsNone(self.setup.choose("pack", installed=True))
        self.assertEqual(self.play(), "pack")
        self.setup.choose("off")
        self.assertIsNone(self.play())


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

"""Synthetic presentation checks. No combat detector, timers or desktop hooks."""
from dataclasses import dataclass, replace
import unittest


@dataclass(frozen=True)
class Frame:
    session: int
    revision: int
    state: str
    mode: str = "rift"
    enabled: bool = True
    fresh: bool = True
    held: bool = False


@dataclass(frozen=True)
class Hint:
    frame: Frame
    topic: str
    expires: int


def present(current, hint, now, *, reserved=False):
    """Evaluate the latest snapshot again at paint time. No deferred popup queue."""
    if not current.enabled or not current.fresh:
        return None
    if current.held:
        return "manual"
    if not reserved or current.state != "confirmed_quiet" or not hint or hint.expires <= now:
        return None
    if hint.frame != current:
        return None
    allowed = {"rift": {"build", "personal", "major"},
               "hextech_aram": {"personal", "major"}}
    return hint.topic if hint.topic in allowed.get(current.mode, set()) else None


class QuietCases(unittest.TestCase):
    quiet = Frame(1, 10, "confirmed_quiet")

    def test_no_automatic_card_even_for_major_events(self):
        for state in ("fighting", "unknown", "just_exited", "unrecognized"):
            for mode, topic in (("rift", "major"), ("rift", "build"),
                                ("hextech_aram", "augment"), ("rift", "personal")):
                frame = replace(self.quiet, state=state, mode=mode)
                self.assertIsNone(present(frame, Hint(frame, topic, 20), 10, reserved=True))

    def test_reengage_before_paint(self):
        hint = Hint(self.quiet, "major", 20)
        self.assertIsNone(present(replace(self.quiet, state="fighting"), hint, 11, reserved=True))

    def test_no_backlog_after_combat(self):
        old = Frame(1, 9, "fighting")
        for topic in ("major", "build", "personal"):
            self.assertIsNone(present(self.quiet, Hint(old, topic, 20), 11, reserved=True))
        self.assertEqual(present(self.quiet, Hint(self.quiet, "build", 20), 11, reserved=True), "build")

    def test_expiry_and_scope(self):
        hint = Hint(self.quiet, "personal", 20)
        self.assertIsNone(present(self.quiet, hint, 20, reserved=True))
        for change in (dict(session=2), dict(revision=11), dict(mode="hextech_aram"),
                       dict(enabled=False), dict(fresh=False)):
            self.assertIsNone(present(replace(self.quiet, **change), hint, 11, reserved=True))

    def test_manual_hold_and_release(self):
        fighting = replace(self.quiet, state="fighting")
        self.assertEqual(present(replace(fighting, held=True), None, 11), "manual")
        self.assertIsNone(present(fighting, Hint(fighting, "major", 20), 12))

    def test_no_new_area_even_when_quiet(self):
        for topic in ("major", "build", "personal"):
            hint = Hint(self.quiet, topic, 20)
            self.assertIsNone(present(self.quiet, hint, 11))
            self.assertEqual(present(self.quiet, hint, 11, reserved=True), topic)

    def test_short_selection_requires_manual_view(self):
        frame = replace(self.quiet, mode="hextech_aram")
        self.assertIsNone(present(frame, Hint(frame, "augment", 12), 11, reserved=True))
        self.assertEqual(present(replace(frame, held=True), None, 11), "manual")
        self.assertIsNone(present(frame, Hint(frame, "augment", 12), 12))
        self.assertIsNone(present(self.quiet, Hint(self.quiet, "augment", 12), 11))


if __name__ == "__main__":
    unittest.main()

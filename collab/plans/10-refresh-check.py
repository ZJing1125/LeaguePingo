"""Offline D4 replay. Grades and verified event IDs are synthetic inputs."""
import unittest


class Replay:
    def __init__(self, require_new_evidence=False, allow_stable=False):
        self.require_new_evidence = require_new_evidence
        self.allow_stable = allow_stable
        self.generation = 0
        self.reset()

    def reset(self):
        self.generation += 1
        self.last_second = -1
        self.next_tick = 0
        self.events = set()
        self.pending_revision = self.pending_since = None
        self.grade = self.pending = None
        self.reasons = ()
        self.runs = []

    def frame(self, generation, second, grade, *, events=(), reasons=(), revision=None):
        # One merged frame per game second from a continuous stream.
        if generation != self.generation or second <= self.last_second:
            return
        self.last_second = second
        if grade is None:
            self.grade = self.pending = None
            self.reasons = ()
            return

        self.reasons = reasons
        fresh = set(events) - self.events
        self.events.update(fresh)
        tick = second >= self.next_tick
        if not tick and not fresh:
            return
        self.runs.append(second)
        if tick:
            self.next_tick = (second // 30 + 1) * 30

        # Trial policy: first usable grade is immediate. A single event can
        # nominate a change, but a repeated ID alone cannot confirm it.
        if self.grade is None or grade == self.grade:
            self.grade, self.pending = grade, None
        elif grade == self.pending:
            fresh_evidence = revision is not None and revision != self.pending_revision
            stable = self.allow_stable and second - self.pending_since >= 30
            if self.require_new_evidence and not (fresh_evidence or stable):
                return
            self.grade, self.pending = grade, None
        else:
            self.pending = grade
            self.pending_revision = revision
            self.pending_since = second


class RefreshCases(unittest.TestCase):
    def setUp(self):
        self.r = Replay()
        self.r.frame(1, 0, "even")

    def test_simultaneous_events_and_tick(self):
        self.r.frame(1, 30, "ahead", events=(1, 2))
        self.r.frame(1, 30, "ahead", events=(1, 2))
        self.r.frame(1, 31, "ahead", events=(1, 2))
        self.assertEqual(self.r.runs, [0, 30])
        self.assertEqual(self.r.grade, "even")
        self.r.frame(1, 60, "ahead")
        self.assertEqual(self.r.grade, "ahead")

    def test_event_does_not_shift_schedule(self):
        self.r.frame(1, 29, "behind", events=(1,))
        self.r.frame(1, 30, "behind", events=(1,))
        self.assertEqual(self.r.runs, [0, 29, 30])
        self.assertEqual(self.r.grade, "behind")

    def test_repeat_evidence_does_not_confirm_in_alternative(self):
        r = Replay(require_new_evidence=True)
        r.frame(1, 0, "even", revision=1)
        r.frame(1, 29, "behind", events=(1,), revision=2)
        r.frame(1, 30, "behind", events=(1,), revision=2)
        self.assertEqual((r.grade, r.pending), ("even", "behind"))
        r.frame(1, 31, "behind", events=(2,), revision=3)
        self.assertEqual(r.grade, "behind")

    def test_unchanged_evidence_can_stall_the_alternative(self):
        r = Replay(require_new_evidence=True)
        r.frame(1, 0, "even", revision=1)
        for second in range(1, 181):
            r.frame(1, second, "behind", revision=2)
        self.assertEqual((r.grade, r.pending), ("even", "behind"))

    def test_new_evidence_or_full_period(self):
        for revision, expected in [(2, 60), (3, 31)]:
            r = Replay(require_new_evidence=True, allow_stable=True)
            r.frame(1, 0, "even", revision=1)
            for second in range(1, 61):
                events = (1,) if second == 29 else (2,) if second == 31 else ()
                r.frame(1, second, "behind" if second >= 29 else "even",
                        events=events, revision=2 if second <= 30 else revision)
                if r.grade == "behind":
                    break
            self.assertEqual((r.grade, second), ("behind", expected))

    def test_transient_change_and_opposing_results(self):
        for second, grade in [(30, "ahead"), (60, "even"), (90, "ahead"), (120, "behind")]:
            self.r.frame(1, second, grade)
            self.assertEqual(self.r.grade, "even")
        self.r.frame(1, 150, "behind")
        self.assertEqual(self.r.grade, "behind")

    def test_no_stale_pending_after_reconnect(self):
        self.r.frame(1, 30, "ahead", events=(7,), reasons=("fight",))
        self.r.reset()
        self.r.frame(1, 60, "ahead", events=(8,))
        self.assertEqual((self.r.grade, self.r.pending, self.r.reasons), (None, None, ()))
        self.r.frame(2, 32, "even")
        self.r.frame(2, 33, "ahead", events=(7,))
        self.assertEqual((self.r.grade, self.r.pending), ("even", "ahead"))

    def test_reasons_expire_without_waiting_for_tick(self):
        self.r.frame(1, 1, "even", reasons=("fight",))
        self.assertEqual(self.r.reasons, ("fight",))
        self.r.frame(1, 2, "even")
        self.assertEqual((self.r.reasons, self.r.runs), ((), [0]))
        self.r.frame(1, 30, "ahead")
        self.r.frame(1, 31, None)
        self.assertEqual((self.r.grade, self.r.pending), (None, None))

    def test_regular_delay_for_every_onset_second(self):
        delays = []
        for onset in range(1, 31):
            r = Replay()
            for second in range(61):
                r.frame(1, second, "ahead" if second >= onset else "even")
                if r.grade == "ahead":
                    delays.append(second - onset)
                    break
        self.assertEqual(sorted(delays), list(range(30, 60)))


if __name__ == "__main__":
    unittest.main()

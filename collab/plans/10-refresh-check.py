"""Offline D4 replay. Grades and verified event IDs are synthetic inputs."""
import unittest


class Replay:
    def __init__(self, policy="C"):
        if policy not in ("A", "B", "C"):
            raise ValueError("unknown policy")
        self.policy = policy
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
        # Contradictory observations break continuity even between evaluations.
        if self.pending is not None and grade != self.pending:
            self.pending = self.pending_revision = self.pending_since = None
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
            fresh_evidence = (self.pending_revision is not None and revision is not None
                              and revision > self.pending_revision)
            stable = self.policy == "C" and second - self.pending_since >= 30
            if self.policy != "A" and not (fresh_evidence or stable):
                return
            self.grade, self.pending = grade, None
        else:
            self.pending = grade
            self.pending_revision = revision
            self.pending_since = second


class MajorCases(unittest.TestCase):
    """An episode represents independently verified evidence, not a raw event ID."""

    def setUp(self):
        self.r = Replay()
        self.r.frame(1, 0, "even", revision=0)
        self.episodes = set()

    def observe(self, second, grade, records):
        # Each fixture supplies (record ID, episode, verified and relevant).
        accepted = [(key, episode) for key, episode, verified in records if verified and episode]
        self.episodes.update(episode for _, episode in accepted)
        self.r.frame(1, second, grade, events=[key for key, _ in accepted],
                     revision=len(self.episodes))

    def test_unknown_ownership_cannot_confirm_fight(self):
        self.observe(10, "ahead", [(1, "fight", True)])
        self.observe(11, "ahead", [(2, "fight", True)])
        self.observe(12, "ahead", [(3, "baron", False)])
        self.assertEqual((self.r.grade, self.r.pending), ("even", "ahead"))
        self.assertEqual(self.r.runs, [0, 10, 11])
        self.observe(25, "ahead", [(3, "baron", True)])
        self.assertEqual((self.r.grade, self.r.pending), ("ahead", None))

    def test_simultaneous_facts_still_require_second_evaluation(self):
        self.observe(10, "ahead", [(1, "fight", True), (2, "baron", True)])
        self.observe(12, "ahead", [(3, "fight", True), (4, "baron", True)])
        self.assertEqual((self.r.grade, self.r.pending), ("even", "ahead"))

    def test_opposing_result_replaces_candidate(self):
        self.observe(10, "ahead", [(1, "fight", True)])
        self.observe(15, "behind", [(2, "opposing-objective", True)])
        self.assertEqual((self.r.grade, self.r.pending), ("even", "behind"))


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

    def test_baseline_A_does_not_shift_schedule(self):
        self.r = Replay("A")
        self.r.frame(1, 0, "even")
        self.r.frame(1, 29, "behind", events=(1,))
        self.r.frame(1, 30, "behind", events=(1,))
        self.assertEqual(self.r.runs, [0, 29, 30])
        self.assertEqual(self.r.grade, "behind")

    def test_repeat_evidence_does_not_confirm_in_alternative(self):
        r = Replay("B")
        r.frame(1, 0, "even", revision=1)
        r.frame(1, 29, "behind", events=(1,), revision=2)
        r.frame(1, 30, "behind", events=(1,), revision=2)
        self.assertEqual((r.grade, r.pending), ("even", "behind"))
        r.frame(1, 31, "behind", events=(2,), revision=3)
        self.assertEqual(r.grade, "behind")

    def test_unchanged_evidence_can_stall_the_alternative(self):
        r = Replay("B")
        r.frame(1, 0, "even", revision=1)
        for second in range(1, 181):
            r.frame(1, second, "behind", revision=2)
        self.assertEqual((r.grade, r.pending), ("even", "behind"))

    def test_new_evidence_or_full_period(self):
        for revision, expected in [(2, 60), (3, 31)]:
            r = Replay()
            r.frame(1, 0, "even", revision=1)
            for second in range(1, 61):
                events = (1,) if second == 29 else (2,) if second == 31 else ()
                r.frame(1, second, "behind" if second >= 29 else "even",
                        events=events, revision=2 if second <= 30 else revision)
                if r.grade == "behind":
                    break
            self.assertEqual((r.grade, second), ("behind", expected))

    def test_stale_or_missing_evidence_cannot_accelerate_confirmation(self):
        for original, later in [(8, 7), (8, None), (None, 9), (8, 8)]:
            r = Replay()
            r.frame(1, 0, "even")
            r.frame(1, 20, "ahead", events=(1,), revision=original)
            r.frame(1, 21, "ahead", events=(2,), revision=later)
            self.assertEqual((r.grade, r.pending), ("even", "ahead"))

    def test_major_event_updates_reasons_without_bypassing_grade(self):
        self.r.frame(1, 10, "behind", events=(1,), reasons=("fight",), revision=1)
        self.assertEqual((self.r.grade, self.r.reasons), ("even", ("fight",)))
        self.r.frame(1, 11, "behind", events=(2,), reasons=("fight",), revision=1)
        self.assertEqual(self.r.grade, "even")
        self.r.frame(1, 12, "behind", events=(3,), reasons=("fight", "objective"), revision=2)
        self.assertEqual(self.r.grade, "behind")

    def test_reversal_restarts_stability_period(self):
        self.r.frame(1, 1, "ahead", events=(1,))
        self.r.frame(1, 29, "behind", events=(2,))
        self.r.frame(1, 31, "behind", events=(3,))
        self.assertEqual(self.r.grade, "even")
        self.r.frame(1, 59, "behind", events=(4,))
        self.assertEqual(self.r.grade, "behind")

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

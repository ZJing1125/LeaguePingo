"""Offline D4 counterexamples. Synthetic evidence only, no score or client access."""
from dataclasses import dataclass, replace
from itertools import permutations
import unittest


@dataclass(frozen=True)
class Fact:
    # A single episode may appear in several measurement dimensions.
    episode: str
    source: str
    direction: int  # +1 favors our side, -1 favors opponents
    verified: bool = True


def explain(facts):
    """One comparable interval. Keep opposing observations without voting."""
    episodes = {}
    for fact in facts:
        if fact.source not in {"performance", "growth", "objective"}:
            continue  # Clock, weights and other context are not observations.
        if not fact.verified or not fact.episode or fact.direction not in (-1, 1):
            continue
        episodes.setdefault(fact.episode, set()).add((fact.source, fact.direction))

    reasons, conflicts = {}, set()
    for episode, claims in episodes.items():
        if len({direction for _, direction in claims}) != 1:
            conflicts.add(episode)
            continue
        for claim in claims:
            reasons.setdefault(claim, set()).add(episode)
    return reasons, conflicts


class AttributionCases(unittest.TestCase):
    fight = Fact("fight-1", "performance", 1)
    growth = Fact("confirmed-breakpoint", "growth", -1)
    dragon = Fact("dragon-1", "objective", 1)

    def test_mixed_evidence_in_any_order(self):
        expected = {
            ("performance", 1): {"fight-1"},
            ("growth", -1): {"confirmed-breakpoint"},
            ("objective", 1): {"dragon-1"},
        }
        for facts in permutations([self.fight, self.growth, self.dragon]):
            self.assertEqual(explain(facts), (expected, set()))

    def test_one_fight_seen_in_multiple_metrics(self):
        # Repeated input from kills, assists and concentration.
        facts = [self.fight] * 3 + [replace(self.fight, episode="fight-2", direction=-1)]
        self.assertEqual(explain(facts), ({
            ("performance", 1): {"fight-1"},
            ("performance", -1): {"fight-2"},
        }, set()))

    def test_missing_or_unconfirmed_evidence_does_not_create_reasons(self):
        self.assertEqual(explain([
            replace(self.dragon, verified=False),  # No ownership.
            replace(self.growth, verified=False),  # Level alone.
            replace(self.fight, episode=""),       # Cannot link observations.
            Fact("minute-20", "weights", -1),
        ]), ({}, set()))

    def test_contradictory_ownership_quarantines_only_that_event(self):
        facts = [self.fight, self.dragon, replace(self.dragon, direction=-1)]
        self.assertEqual(explain(facts), ({("performance", 1): {"fight-1"}}, {"dragon-1"}))

    def test_previous_interval_does_not_supply_stale_reasons(self):
        self.assertTrue(explain([self.fight])[0])
        self.assertEqual(explain([]), ({}, set()))

    def test_reference_weights_can_reverse_attribution(self):
        # Performance improves, enemy scaling improves. Opposite readings
        # are possible even though both comparisons use constant weights.
        delta = (1, -1)
        for weights, expected in [((3, 1), 2), ((1, 3), -2)]:
            self.assertEqual(sum(x * w for x, w in zip(delta, weights)), expected)


if __name__ == "__main__":
    unittest.main()

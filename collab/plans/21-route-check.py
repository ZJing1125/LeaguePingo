"""Offline attribution experiment. Only the pinned public Riot fixture is accepted."""
import hashlib
import json
from pathlib import Path
import sys
import unittest

DIGEST = "ef4fceba0589c31c2ecae12c8ff4acece92e9516b7dc541f4a73e7743333044e"
KINDS = {"ChampionKill", "TurretKilled", "InhibKilled", "DragonKill", "HeraldKill", "BaronKill"}


def inspect_fixture(path):
    data = Path(path).read_bytes()
    if hashlib.sha256(data).hexdigest() != DIGEST:
        raise SystemExit("Public sample changed. Review before updating the digest.")
    events = json.loads(data)["Events"]
    attributed = [e for e in events if e["EventName"] in KINDS]
    print("events", len(events), "distinct ID/time pairs",
          len({(e["EventID"], e["EventTime"]) for e in events}))
    print("selected", len(attributed), "with actor and assist fields",
          sum(isinstance(e.get("KillerName"), str) and isinstance(e.get("Assisters"), list)
              for e in attributed))
    print("Stolen string fields", sum(isinstance(e.get("Stolen"), str) for e in events))


def participation(event, roster, *, same_generation=True, fresh=True):
    """Synthetic unique aliases only. No fallback to partial names or roles."""
    if not same_generation or not fresh or event.get("EventName") not in KINDS:
        return None
    assists = event.get("Assisters")
    if not isinstance(assists, list):
        return None
    actors = [event.get("KillerName"), *assists]
    if any(not isinstance(a, str) or not a.strip() or roster.count(a) != 1 for a in actors):
        return None
    seats = [roster.index(a) for a in actors]
    if len(set(seats)) != len(seats) or len({i // 5 for i in seats}) != 1:
        return None
    return seats[0], frozenset(seats[1:])


class RouteCases(unittest.TestCase):
    roster = list("ABCDEFGHIJ")  # Synthetic slots grouped by team.
    event = dict(EventName="DragonKill", KillerName="A", Assisters=["C"])

    def test_credited_seats_only(self):
        for kind in KINDS:
            self.assertEqual(participation(dict(self.event, EventName=kind), self.roster),
                             (0, frozenset({2})))

    def test_unknown_is_not_solo(self):
        for field in (None, "C", ["A"], ["C", "C"], ["H"], ["unknown"]):
            self.assertIsNone(participation(dict(self.event, Assisters=field), self.roster))
        self.assertEqual(participation(dict(self.event, Assisters=[]), self.roster),
                         (0, frozenset()))

    def test_no_ambiguous_or_non_player_credit(self):
        self.assertIsNone(participation(self.event, list("AACDEFGHIJ")))
        self.assertIsNone(participation(dict(self.event, KillerName="minion"), self.roster))

    def test_expiration(self):
        self.assertIsNone(participation(self.event, self.roster, fresh=False))
        self.assertIsNone(participation(self.event, self.roster, same_generation=False))

    def test_no_summary_as_second_kill(self):
        for kind in ("FirstBrick", "Multikill", "Ace"):
            self.assertIsNone(participation(dict(self.event, EventName=kind), self.roster))


if __name__ == "__main__":
    if len(sys.argv) == 2 and not sys.argv[1].startswith("-"):
        inspect_fixture(sys.argv.pop())
    unittest.main()

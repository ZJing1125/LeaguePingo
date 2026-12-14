"""Synthetic, complete snapshots only. No live identity or episode inference."""
from collections import defaultdict
from dataclasses import dataclass, replace
from itertools import permutations
from pathlib import Path
from runpy import run_path
import unittest


def load(name):
    return run_path(str(Path(__file__).with_name(name)))


participation = load("21-route-check.py")["participation"]
Replay = load("10-refresh-check.py")["Replay"]
ratio = load("19-contribution-check.py")["participation"]
ROSTER = tuple("ABCDEFGHIJ")
KINDS = {"ChampionKill", "BaronKill"}


@dataclass(frozen=True)
class Record:
    # Both keys are independent fixture annotations, never EventID or a time bucket.
    key: str
    episode: str | None
    kind: str
    at: int
    side: int | None
    actor: str | None = None
    assists: tuple | None = None
    generation: int = 1
    until: int = 200  # synthetic absolute expiry, never renewed on read


@dataclass(frozen=True)
class Credit:
    episode: str | None
    kind: str
    side: int
    people: tuple | None


def resolve(rows, roster):
    # A collision cannot be settled by a majority of repeated observations.
    if len({(r.kind, r.at, r.episode) for r in rows}) != 1:
        return None
    sides = {r.side for r in rows if r.side is not None}
    people = set()
    for row in rows:
        if row.actor is None and row.assists is None:
            continue
        event = dict(EventName=row.kind, KillerName=row.actor,
                     Assisters=None if row.assists is None else list(row.assists))
        seats = participation(event, roster)
        people.add(seats)
        if seats is not None:
            sides.add(1 if seats[0] < 5 else -1)
    if len(sides) != 1 or not sides <= {-1, 1}:
        return None
    first = rows[0]
    return Credit(first.episode, first.kind, sides.pop(),
                  people.pop() if len(people) == 1 else None)


def snapshot(records, now, generation=1, roster=ROSTER):
    # All views refer to the same canonical event. Rebuild on correction or expiry.
    if len(roster) != 10:
        raise ValueError("expected ten synthetic seats")
    groups = defaultdict(list)
    for row in records:
        if row.generation == generation and row.kind in KINDS and row.key:
            groups[row.key].append(row)
    result = {}
    for key, rows in groups.items():
        if any(r.at > now or now >= r.until for r in rows):
            continue
        credit = resolve(rows, roster)
        if credit is not None:
            result[key] = credit
    return result


def roles(events, seat):
    out = {}
    for key, credit in events.items():
        if credit.people is None:
            continue
        actor, assists = credit.people
        if seat == actor:
            out[key] = "kill" if credit.kind == "ChampionKill" else "last_hit"
        elif seat in assists:
            out[key] = "assist"
    return out


def share(events, seat, *, team_kills):
    side = 1 if seat < 5 else -1
    kills = {k: c for k, c in events.items() if c.side == side and c.kind == "ChampionKill"}
    # Independent counter from exactly the same team, generation and interval.
    if len(kills) != team_kills or any(c.people is None for c in kills.values()):
        return None
    entries = list(roles(kills, seat).values())
    return ratio(entries.count("kill"), entries.count("assist"), len(kills))


def checked_share(events, seat, counters):
    # Fixed alias order for the synthetic Go fixture only. Never bind by live row order.
    side = 1 if seat < 5 else -1
    kills = {k: c for k, c in events.items() if c.side == side and c.kind == "ChampionKill"}
    start = 0 if side == 1 else 5
    team = counters[start:start + 5]
    if len(team) != 5:
        return None
    for i, row in enumerate(team, start):
        if not row["KDAKnown"] or row["Allied"] != (side == 1):
            return None
        values = list(roles(kills, i).values())
        if (values.count("kill"), values.count("assist")) != (row["Kills"], row["Assists"]):
            return None
    return share(events, seat, team_kills=sum(r["Kills"] for r in team))


def episodes(events, seat=None):
    keys = events if seat is None else roles(events, seat)
    return {events[k].episode for k in keys if events[k].episode}


# Two kills and a subsequent Baron. Only the fixture establishes independence.
FIRST = Record("k1", "fight", "ChampionKill", 100, 1, "A", ("C", "B"))
SECOND = Record("k2", "fight", "ChampionKill", 103, 1, "C", ("A",))
BARON = Record("b1", "baron", "BaronKill", 115, 1, "B", ("A", "C"))
ALL = (FIRST, SECOND, BARON)


class Attribution(unittest.TestCase):
    def test_same_interval_go_counters(self):
        data = load("27-replay.py")["observations"]()
        counters = data["full"]["after"]
        self.assertTrue(counters[3]["Self"])
        records = [Record(str(at), None, "ChampionKill", at, 1, actor, assists, until=410)
                   for at, actor, assists in ((320, "B", ("D",)), (330, "C", ()),
                                              (370, "B", ("D",)), (380, "C", ()))]
        events = snapshot(records, 400)
        self.assertEqual(checked_share(events, 3, counters), .5)
        self.assertEqual(checked_share(events, 3, counters), counters[3]["Participation"])
        self.assertIsNone(checked_share(events, 3, data["missing"]["after"]))
        # Same denominator, wrong assist. A team total alone misses this discrepancy.
        wrong = snapshot([replace(records[0], assists=("E",)), *records[1:]], 400)
        self.assertEqual(share(wrong, 3, team_kills=4), .25)
        self.assertIsNone(checked_share(wrong, 3, counters))
        # Even matching per-seat counts do not establish who assisted which kill.
        swapped = snapshot([replace(records[0], assists=()), replace(records[1], assists=("D",)),
                            *records[2:]], 400)
        self.assertEqual(checked_share(swapped, 3, counters), .5)
        self.assertNotEqual(roles(swapped, 3), roles(events, 3))

    def test_team_only(self):
        events = snapshot([replace(r, actor=None, assists=None) for r in ALL], 120)
        self.assertEqual(episodes(events), {"fight", "baron"})
        self.assertTrue(all(not roles(events, i) for i in range(10)))
        self.assertIsNone(share(events, 0, team_kills=2))

    def test_personal_and_shared(self):
        events = snapshot(ALL, 120)
        self.assertEqual(roles(events, 0), {"k1": "kill", "k2": "assist", "b1": "assist"})
        self.assertEqual(roles(events, 1), {"k1": "assist", "b1": "last_hit"})
        self.assertEqual(roles(events, 2), {"k1": "assist", "k2": "kill", "b1": "assist"})
        self.assertEqual([share(events, i, team_kills=2) for i in range(4)], [1, .5, 1, 0])
        self.assertIsNone(share(events, 1, team_kills=None))
        self.assertEqual(len(events), 3)
        self.assertEqual(len(episodes(events, 0)), 2)
        self.assertFalse(episodes(events, 8))

    def test_partial_enrichment(self):
        team_only = replace(BARON, actor=None, assists=None)
        before = snapshot([FIRST, SECOND, team_only], 120)
        after = snapshot([*ALL, team_only], 120)
        self.assertEqual(episodes(before), episodes(after))
        self.assertEqual(episodes(before, 1), {"fight"})
        self.assertEqual(episodes(after, 1), {"fight", "baron"})
        self.assertEqual(share(before, 1, team_kills=2), .5)

    def test_order_duplicates_and_summary(self):
        expected = snapshot(ALL, 120)
        for order in permutations((*ALL, replace(FIRST, assists=("B", "C")),
                                   replace(SECOND, kind="Ace"))):
            self.assertEqual(snapshot(order * 2, 120), expected)

    def test_conflict_withdraws_only_affected_claim(self):
        unclear = snapshot([*ALL, replace(BARON, actor="D")], 120)
        self.assertEqual(unclear["b1"].side, 1)
        self.assertIsNone(unclear["b1"].people)
        self.assertEqual(episodes(unclear, 0), {"fight"})
        for conflict in (replace(BARON, side=-1), replace(BARON, actor="H", assists=()),
                         replace(BARON, at=116), replace(BARON, episode="fight")):
            self.assertEqual(snapshot([*ALL, BARON, conflict], 120), snapshot(ALL[:2], 120))

    def test_disputed_kill_cannot_inflate_share(self):
        # B assisted only on k1. Dropping k2 must not turn 1/2 into 1/1.
        for records in (ALL[:1], [*ALL, replace(SECOND, side=-1)],
                        [FIRST, replace(SECOND, key="")],
                        [FIRST, replace(SECOND, until=119)]):
            events = snapshot(records, 120)
            self.assertEqual(roles(events, 1)["k1"], "assist")
            self.assertIsNone(share(events, 1, team_kills=2))
        self.assertIsNone(share(snapshot(ALL, 120), 1, team_kills=1))

    def test_unmapped_or_inconsistent_participants(self):
        for assists in (None, ("H",), ("A",), ("B", "B"), ("?",)):
            events = snapshot([replace(FIRST, assists=assists)], 120)
            self.assertIsNone(events["k1"].people)
            self.assertIsNone(share(events, 0, team_kills=1))
        self.assertFalse(roles(snapshot(ALL, 120, roster=tuple("AACDEFGHIJ")), 0))

    def test_unverified_identity_and_episode(self):
        self.assertFalse(snapshot([replace(FIRST, key="")], 120))
        self.assertFalse(snapshot([replace(FIRST, side=None, actor=None, assists=None)], 120))
        ungrouped = snapshot([replace(BARON, episode=None)], 120)
        self.assertEqual(roles(ungrouped, 1), {"b1": "last_hit"})
        self.assertFalse(episodes(ungrouped))
        same_time = snapshot([FIRST, replace(SECOND, at=100)], 120)
        self.assertEqual(len(same_time), 2)
        self.assertEqual(len(episodes(same_time)), 1)

    def test_freshness_and_generation(self):
        self.assertFalse(snapshot(ALL, 99))
        self.assertFalse(snapshot(ALL, 200))
        self.assertFalse(snapshot(ALL, 120, generation=2))
        late = replace(FIRST, generation=2, side=-1)
        self.assertEqual(snapshot([*ALL, late], 120), snapshot(ALL, 120))
        self.assertFalse(snapshot([FIRST, replace(FIRST, until=300)], 201))

    def test_mixed_kills_do_not_award_a_fight_winner(self):
        enemy = replace(SECOND, side=-1, actor="J", assists=("I",))
        events = snapshot([FIRST, enemy], 120)
        self.assertEqual({c.side for c in events.values()}, {-1, 1})
        self.assertEqual(episodes(events), {"fight"})
        self.assertEqual(roles(events, 8), {"k2": "assist"})

    def test_same_fight_cannot_confirm_a_reversal(self):
        for group, expected in ((None, -1), ("fight", -1), ("baron", 1)):
            clock = Replay()
            clock.frame(1, 90, -1, revision=0)
            for sec, records in ((100, [FIRST]), (103, [FIRST, SECOND]),
                                 (105, [FIRST, SECOND] * 3),
                                 (115, [FIRST, SECOND, replace(BARON, episode=group)])):
                # Only here both episodes are stipulated relevant to the same change.
                ids = episodes(snapshot(records, sec))
                clock.frame(1, sec, 1, events=ids, revision=len(ids))
                if sec < 115:
                    self.assertEqual(clock.grade, -1)
            self.assertEqual(clock.grade, expected)


if __name__ == "__main__":
    unittest.main(verbosity=2)

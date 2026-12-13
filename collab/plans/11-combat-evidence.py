"""Field inventory of two public Riot examples and synthetic silence counterexamples."""
import json
import sys
from runpy import run_path
from pathlib import Path


def inspect(sample_path, events_path):
    # Only pass the public examples referenced in 11-combat-evidence.md.
    sample = json.loads(Path(sample_path).read_text(encoding="utf-8"))
    events = json.loads(Path(events_path).read_text(encoding="utf-8"))["Events"]
    stats = sample["activePlayer"]["championStats"]
    slots = sample["allPlayers"]
    print("sample players", len(slots), "events", len(events))
    for key in ("currentHealth", "maxHealth", "resourceValue"):
        print(key, key in stats)
    for key in ("isDead", "respawnTimer"):
        print(key, sum(key in p for p in slots))
    for kind, field in (("Ace", "AcingTeam"), ("ChampionKill", "VictimName"),
                        ("DragonKill", "KillerName"), ("BaronKill", "KillerName")):
        group = [e for e in events if e.get("EventName") == kind]
        print(kind, field, sum(field in e for e in group), "/", len(group))

    def has_combat_key(data):
        if isinstance(data, dict):
            return any("combat" in k.lower() or has_combat_key(v) for k, v in data.items())
        return isinstance(data, list) and any(map(has_combat_key, data))

    print("key containing combat", has_combat_key([sample, events]))


def silence_check():
    # One-second observations of health, resource, death and kill-event count.
    hud = run_path(str(Path(__file__).with_name("10-hud-quiet-check.py")))
    for seconds in (3, 5, 10, 30):
        # Input tuples are (time in ms, health, resource, dead, kill count).
        end = seconds * 1000
        base = [(ms, 1000, 400, False, 0) for ms in range(0, end + 1, 1000)]
        traces = {
            "quiet": base,
            "retreat": base,
            "trade": base + [(end - 500, 900, 400, False, 0)],
            "new engagement": base + [(end + 100, 900, 400, False, 0)],
        }
        for scenario, trace in traces.items():
            observed = [row[1:] for row in trace if row[0] <= end and row[0] % 1000 == 0]
            naive_show = len(observed) == seconds + 1 and len(set(observed)) == 1
            if not naive_show:
                raise AssertionError("expected naive policy to accept " + scenario)
            frame = hud["Frame"](1, seconds, "unknown")
            hint = hud["Hint"](frame, "major", seconds + 2)
            if hud["present"](frame, hint, seconds + 0.2, reserved=True) is not None:
                raise AssertionError("unexpected automatic card during " + scenario)
        print(f"{seconds}s: naive timeout accepts all 4 scenarios, unknown state blocks all 4")


if __name__ == "__main__":
    if len(sys.argv) == 3:
        inspect(*sys.argv[1:])
    elif len(sys.argv) != 1:
        sys.exit("usage: python3 11-combat-evidence.py [PUBLIC_SAMPLE PUBLIC_EVENTS]")
    silence_check()

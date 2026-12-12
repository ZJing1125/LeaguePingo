"""Offline counterexamples for the review. No client access or player scoring."""
from dataclasses import dataclass, replace


@dataclass(frozen=True)
class Sample:
    match: int
    seat: str  # synthetic, stable only within one match
    second: int
    kda: tuple[int, int, int] | None


def delta(start, end):
    if (start.match, start.seat) != (end.match, end.seat):
        return None
    if end.second <= start.second or start.kda is None or end.kda is None:
        return None
    change = tuple(b - a for a, b in zip(start.kda, end.kda, strict=True))
    return change if min(change) >= 0 else None


end = Sample(1, 'a', 900, (5, 3, 7))
late = replace(end, second=600, kda=(1, 3, 2))
early = replace(late, kda=(5, 0, 7))
assert delta(late, end) == (4, 0, 5)
assert delta(early, end) == (0, 3, 0)
for bad in (replace(end, match=2), replace(end, seat='b'),
            replace(end, second=599), replace(end, kda=None),
            replace(end, kda=(0, 3, 7))):
    assert delta(late, bad) is None
# Identical box score can hide different ordering inside a gap.
assert delta(late, replace(end, second=1200)) == delta(late, end)
assert len({v // 10 for v in (80, 84, 88)}) == 1
# Two teams, two active contributors and a support. No unique winner follows.
starts = [replace(late, seat=str(i)) for i in range(10)]
ends = [replace(end, seat=str(i), kda=(1, 3, 12) if i == 4 else
                end.kda if i in (0, 2) else late.kda) for i in range(10)]
by_seat = {x.seat: x for x in reversed(ends)}
changes = [delta(x, by_seat[x.seat]) for x in starts]
assert changes[0] == changes[2] == (4, 0, 5)
assert changes[4] == (0, 0, 10)
print('Synthetic counterexamples passed')

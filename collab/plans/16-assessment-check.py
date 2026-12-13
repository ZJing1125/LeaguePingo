"""Synthetic Rift sensitivity study. No player scores, client access or live defaults."""
from itertools import product
from collections import Counter

# Development, combat, objectives, scaling, team structure. All values are fixtures.
EQUAL = (20, 20, 20, 20, 20)
EARLY = (35, 30, 15, 10, 10)
MID = (30, 20, 25, 15, 10)
LATE = (20, 15, 15, 25, 25)
VALUES = range(-2, 3)
CASES = list(product(VALUES, repeat=5))


def sign(x):
    return (x > 0) - (x < 0)


def band(score, cuts=(30, 100)):
    # Integer numerator, denominator 100. Symmetric at exact cut points.
    return sign(score) * sum(abs(score) >= cut for cut in cuts)


def bounds(row, weights):
    if len(row) != 5 or len(weights) != 5 or min(weights) < 0 or sum(weights) != 100:
        raise ValueError("invalid dimensions")
    known = margin = 0
    for value, weight in zip(row, weights):
        if value is None:
            margin += 2 * weight
        elif value in VALUES:
            known += value * weight
        else:
            raise ValueError("invalid contrast")
    return known - margin, known + margin


def classify(row, weights):
    low, high = bounds(row, weights)
    lower, upper = band(low), band(high)
    if lower == upper:
        return "band", lower
    if sign(lower) == sign(upper):
        return "direction", sign(lower)
    return "unknown", None


def score(row, weights):
    lo, hi = bounds(row, weights)
    assert lo == hi
    return lo


def trend(before, after, old, new):
    # Compare observations twice, holding the reference weights fixed each time.
    if None in before or None in after:
        return None
    a, b = (sign(score(after, w) - score(before, w)) for w in (old, new))
    return a if a == b else None


def validate():
    assert [band(x) for x in (29, 30, 99, 100)] == [0, 1, 1, 2]
    assert classify((None,) * 5, MID) == ("unknown", None)
    assert classify((0,) * 5, MID) == ("band", 0)
    assert classify((2, 2, None, 0, 0), MID) == ("direction", 1)
    assert classify((2, 2, None, 2, 2), MID) == ("band", 2)
    assert classify((0, 0, None, 0, 0), MID) == ("unknown", None)
    assert trend((0,)*5, (1, 0, 0, -1, 0), EARLY, LATE) is None
    assert trend((0,)*5, (None, 1, 0, 0, 0), MID, MID) is None
    assert trend((0,)*5, (1, 1, 0, 0, 0), EARLY, LATE) == 1
    for weights in (EQUAL, EARLY, MID, LATE):
        for row in CASES:
            x = score(row, weights)
            assert band(-x) == -band(x)
            assert trend(row, row, EARLY, weights) == 0
        # Brute force each missing dimension against every legal completion.
        for index in range(5):
            for rest in product(VALUES, repeat=4):
                def insert(v):
                    return rest[:index] + (v,) + rest[index:]
                options = [score(insert(v), weights) for v in VALUES]
                assert bounds(insert(None), weights) == (min(options), max(options))
                grades = {band(v) for v in options}
                kind, value = classify(insert(None), weights)
                if kind == "band":
                    assert grades == {value}
                elif kind == "direction":
                    assert len(grades) > 1 and {sign(g) for g in grades} == {value}
                else:
                    assert len({sign(g) for g in grades}) > 1


def report():
    print("complete vectors", len(CASES))
    for name, weights in zip(("equal", "early", "mid", "late"), (EQUAL, EARLY, MID, LATE)):
        scores = [score(row, weights) for row in CASES]
        print(name, "neutral/default", sum(band(x) == 0 for x in scores),
              "wide", sum(band(x, (50, 120)) == 0 for x in scores),
              "changed cuts", sum(band(x) != band(x, (50, 120)) for x in scores),
              "vs equal", sum(band(x) != band(score(r, EQUAL)) for x, r in zip(scores, CASES)))
        rows = [(a,b,None,c,d) for a,b,c,d in product(VALUES, repeat=4)]
        print("missing objective", dict(Counter(classify(r, weights)[0] for r in rows)))
        sparse = [(a,b,None,None,None) for a,b in product(VALUES, repeat=2)]
        print("only development and combat", dict(Counter(classify(r, weights)[0] for r in sparse)))
    pairs = [(band(score(row, EARLY)), band(score(row, LATE))) for row in CASES]
    print("unchanged inputs, changed band", sum(a != b for a,b in pairs),
          "opposite bands", sum(a*b < 0 for a,b in pairs))


if __name__ == "__main__":
    validate()
    report()

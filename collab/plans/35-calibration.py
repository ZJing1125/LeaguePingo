"""Offline review of anonymous ranked annotations. No game or network access."""
import csv
import json
import re
import sys
from collections import Counter, defaultdict
from pathlib import Path

COLUMNS = "game,case,patch,queue,role,split,policy,route,truth,prediction".split(",")
LABELS = {
    "fight": {"same", "separate"},
    "promotion": {"yes", "no"},
    "withdrawal": {"on-time", "late"},
    "transfer": {"transfer", "no-transfer"},
    "surprise": {"surprise", "no-surprise"},
    "reversal": {"reversal", "no-reversal"},
}
ROUTES = {"push", "split", "objective", "setup", "protection", "personal", "situation"}
DYNAMIC = ("transfer", "surprise", "reversal")


def rate(errors, total):
    return {"numerator": errors, "denominator": total,
            "rate": errors / total if total else None}


def dynamic_report(counts, kind):
    """Unknown stays visible, especially when every true positive was skipped."""
    total = counts[kind]
    positive = counts[kind + "_positive"]
    skipped = counts[kind + "_positive_unknown"]
    return {
        "cases": total,
        "falseDiscovery": rate(counts[kind + "_false"], counts[kind + "_predicted"]),
        "missed": rate(counts[kind + "_missed"], positive - skipped),
        "positiveUnknown": rate(skipped, positive),
        "unknown": rate(counts[kind + "_unknown"], total),
    }


def summarize(rows):
    games, seen, references = {}, set(), {}
    totals, coverage = defaultdict(Counter), defaultdict(set)
    policies, cases = defaultdict(set), defaultdict(set)
    for row in rows:
        game, case, patch, queue, role, split, policy, route, truth, prediction = row
        if not (re.fullmatch(r"g[0-9]{1,6}", game) and re.fullmatch(r"c[0-9]{1,6}", case)
                and re.fullmatch(r"[0-9]{1,2}\.[0-9]{1,2}", patch)
                and re.fullmatch(r"v[0-9]{1,6}", policy)
                and queue in {"420", "440"} and role in {"top", "jungle", "mid", "adc", "support"}
                and split in {"calibration", "holdout"} and route in ROUTES):
            raise ValueError
        # Identifiers are numeric. Formatting must not create a second
        # game in the holdout or let one policy submit a case twice.
        game, case, policy = (v[0] + str(int(v[1:])) for v in (game, case, policy))
        scope = (patch, queue, role, split)
        if games.setdefault(game, scope) != scope or (game, case, policy) in seen:
            raise ValueError
        if references.setdefault((game, case), (route, truth)) != (route, truth):
            raise ValueError
        seen.add((game, case, policy))
        kind = next((name for name, labels in LABELS.items() if truth in labels), None)
        if not kind or prediction not in LABELS[kind] | {"unknown"}:
            raise ValueError
        if (kind == "reversal") != (route == "situation"):
            raise ValueError
        if kind == "withdrawal" and truth != "on-time":
            raise ValueError
        key = (*scope, policy, route)
        coverage[key].add(game)
        policies[scope].add(policy)
        cases[scope].add((game, case))
        counts = totals[key]
        counts["cases"] += 1
        counts[kind] += 1
        if kind in DYNAMIC:
            counts[kind + "_positive"] += truth == kind
            counts[kind + "_positive_unknown"] += truth == kind and prediction == "unknown"
            counts[kind + "_predicted"] += prediction == kind
            counts[kind + "_false"] += truth != kind and prediction == kind
            counts[kind + "_missed"] += truth == kind and prediction == "no-" + kind
        if prediction == "unknown":
            counts[kind + "_unknown"] += 1
            counts["unknown"] += 1
            continue
        if kind == "fight":
            counts[truth] += 1
            counts[truth + "_wrong"] += truth != prediction
        elif kind == "promotion":
            counts["promoted"] += prediction == "yes"
            counts["false"] += prediction == "yes" and truth == "no"
            counts["positive"] += truth == "yes"
            counts["missed"] += prediction == "no" and truth == "yes"
        elif kind == "withdrawal":
            counts["withdrawals"] += 1
            counts["late"] += prediction == "late"
    if not seen:
        raise ValueError
    # One version must not silently drop a difficult case. Explicit unknown
    # keeps the denominator intact and remains visible in the report.
    if any((game, case, policy) not in seen for scope in cases
           for game, case in cases[scope] for policy in policies[scope]):
        raise ValueError
    return [dict(zip(COLUMNS[2:8], key), games=len(coverage[key]), cases=c["cases"],
                 merge=rate(c["separate_wrong"], c["separate"]),
                 splitError=rate(c["same_wrong"], c["same"]),
                 falsePromotion=rate(c["false"], c["promoted"]),
                 missedPromotion=rate(c["missed"], c["positive"]),
                 fightUnknown=rate(c["fight_unknown"], c["fight"]),
                 promotionUnknown=rate(c["promotion_unknown"], c["promotion"]),
                 withdrawalUnknown=rate(c["withdrawal_unknown"], c["withdrawal"]),
                 dynamics={k: dynamic_report(c, k) for k in DYNAMIC if c[k]},
                 lateWithdrawal=rate(c["late"], c["withdrawals"]),
                 unknown=rate(c["unknown"], c["cases"]))
            for key, c in sorted(totals.items())]


def read_report(path):
    with path.open(encoding="utf-8-sig", newline="") as source:
        rows = csv.reader(source, strict=True)
        if next(rows, None) != COLUMNS:
            raise ValueError
        return summarize(rows)


if __name__ == "__main__":
    try:
        if len(sys.argv) != 2:
            raise ValueError
        result = read_report(Path(sys.argv[1]))
    except (OSError, ValueError, csv.Error):
        sys.exit("Invalid annotation CSV. No results produced.")
    print(json.dumps(result, indent=2))

"""GD_S06_06: the summon record's rules (docs/core/casting.md#the-summon-record), as worked cases.

tests/fixtures/summon_records.json holds the cases; this file applies each event to the state with a
small reference of the rules and compares. The schema and the Go code follow (DE_S06_07, BE_S06_08).
"""
import json
import math
import unittest
from enum import StrEnum
from pathlib import Path

FIXTURE = json.loads((Path(__file__).resolve().parents[1] / "tests" / "fixtures" / "summon_records.json").read_text())
ROUND_SECONDS = 6
GROUP_PREFIX = "core:summon/"


class Op(StrEnum):
    CAST = "cast"
    DAMAGE = "damage"
    END_ROUND = "end_round"
    BANISH = "banish"
    OWNER_DOWN = "owner_down"
    ORDER = "order"


class Kind(StrEnum):
    SUMMON = "summon"
    MINION = "minion"


class Why(StrEnum):
    DEAD = "dead"
    EXPIRED = "expired"
    LIMIT = "limit"
    BANISHED = "banished"
    OWNER_DOWN = "owner_down"


OWNER = "Mara"


def counter_of(record):
    return int(record["id"].rsplit("-", 1)[1])


def group_key(record):
    return record["group"].removeprefix(GROUP_PREFIX)


def made(owner, event, number):
    group = group_key({"group": event["group"]})
    return {
        "id": f"{owner}-{group}-{number}", "owner": owner, "kind": event["kind"], "group": event["group"],
        "monster": event["monster"], "level": event["level"], "hp": event["sheet"]["hp"],
        "initiative": event["sheet"]["initiative"], "turns_left": math.ceil(event["duration"] / ROUND_SECONDS),
    }


def cast(state, event):
    records, counters, dismissed = list(state["records"]), dict(state["counters"]), []
    if not event["succeeded"]:
        return records, counters, dismissed
    count = {Kind.SUMMON: 1, Kind.MINION: event["count"]}[Kind(event["kind"])]
    if event["kind"] == Kind.SUMMON:
        summons = sorted((r for r in records if r["kind"] == Kind.SUMMON), key=counter_of)
        for old in summons[: max(0, len(summons) + 1 - state["limit"])]:
            records.remove(old)
            dismissed.append({"id": old["id"], "why": Why.LIMIT})
    for _ in range(count):
        name = f"{OWNER}-{group_key({'group': event['group']})}"
        counters[name] = counters.get(name, 0) + 1
        records.append(made(OWNER, event, counters[name]))
    return records, counters, dismissed


def end(records, keep, why):
    kept, dismissed = [], []
    for record in records:
        (kept if keep(record) else dismissed).append(record)
    return kept, [{"id": r["id"], "why": why} for r in dismissed]


def damage(state, event):
    records = [{**r, "hp": r["hp"] - event["amount"]} if r["id"] == event["target"] else r for r in state["records"]]
    return end(records, lambda r: r["hp"] > 0, Why.DEAD)


def end_round(state, _event):
    records = [{**r, "turns_left": r["turns_left"] - 1} for r in state["records"]]
    return end(records, lambda r: r["turns_left"] > 0, Why.EXPIRED)


def banish(state, event):
    return end(state["records"], lambda r: r["id"] != event["target"], Why.BANISHED)


def owner_down(state, event):
    kept, dismissed = end(state["records"], lambda r: r["owner"] != event["owner"], Why.OWNER_DOWN)
    return kept, sorted(dismissed, key=lambda d: (d["id"].rsplit("-", 2)[0], d["id"].split("-")[1], counter_of(d)))


def order(state):
    entries = [{"id": f["id"], "initiative": f["initiative"], "anchor": f["id"], "rank": 0, "group": "", "n": 0} for f in state["fighters"]]
    entries += [{"id": r["id"], "initiative": r["initiative"], "anchor": r["owner"], "rank": 1, "group": group_key(r), "n": counter_of(r)}
                for r in state["records"]]
    entries.sort(key=lambda e: (-e["initiative"], e["anchor"], e["rank"], e["group"], e["n"]))
    return [e["id"] for e in entries]


CHANGES = {Op.DAMAGE: damage, Op.END_ROUND: end_round, Op.BANISH: banish, Op.OWNER_DOWN: owner_down}


def apply(state, event):
    op = Op(event["op"])
    if op == Op.ORDER:
        return {"order": order(state)}
    if op == Op.CAST:
        records, counters, dismissed = cast(state, event)
    else:
        records, dismissed = CHANGES[op](state, event)
        counters = state["counters"]
    return {"limit": state["limit"], "counters": counters, "records": records, "dismissed": dismissed}


class SummonRecordsTest(unittest.TestCase):
    def test_each_case(self):
        for case in FIXTURE["cases"]:
            with self.subTest(case["name"]):
                self.assertEqual(apply(case["state"], case["event"]), case["expect"])

    def test_a_round_is_six_seconds_and_rounds_up(self):
        self.assertEqual(math.ceil(120 / ROUND_SECONDS), 20)
        self.assertEqual(math.ceil(10 / ROUND_SECONDS), 2)


if __name__ == "__main__":
    unittest.main()

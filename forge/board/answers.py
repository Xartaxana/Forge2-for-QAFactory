# card: B11
"""Project board answers from the owner registry onto agent and browser views."""
import os
from urllib.parse import parse_qs

import words

# a parse key of board-answer carriers in forge/owner-words.yaml, kept after the board file moved to forge/archive (phase 4); never opened as a path
BOARD_ANSWER = "forge/board/plan.json#question?"


def board_answers(records):
    """Project the owner's verbatim records onto the question and its related task."""
    superseded = {r["supersedes"] for r in records if isinstance(r.get("supersedes"), str)}
    for r in records:
        carrier = r.get("carrier", "")
        if r.get("kind") != "word" or not isinstance(carrier, str) or not carrier.startswith(BOARD_ANSWER):
            continue
        fields = {k: v[0] for k, v in parse_qs(carrier[len(BOARD_ANSWER):]).items()}
        if {"task", "question", "mode"} <= fields.keys():
            yield dict(fields, wordId=r["id"], text=r["words"], asked=r["asked"],
                       date=r["date"], scope=r["scope"], superseded=r["id"] in superseded)


def answered_cards(root):
    """(ids, None) of the cards that hold a live board answer, or (None, why); no registry of the project holds none."""
    if not os.path.lexists(os.path.join(root, words.REG)):
        return set(), None
    records, error = words.read_registry(root)
    if error:
        return None, error
    # the answered card only, never `related`: closing the answered card is what ends the notice
    try:
        return {a["task"] for a in board_answers(records) if not a["superseded"]}, None
    except KeyError as exc:
        return None, "a board answer lacks the field %s" % exc


def attach_to_view(view, root):
    records, error = words.read_registry(root)
    if error:
        return
    by_task = {}
    for answer in board_answers(records):
        for key in {answer["task"], answer.get("related")} - {None}:
            by_task.setdefault(key, []).append(answer)
    for group in view["groups"]:
        for card in group["records"]:
            if card["id"] in by_task:
                card["owner_answers"] = by_task[card["id"]]


def print_answers(card):
    for reply in card.get("owner_answers", []):
        status = reply["mode"] + (", superseded" if reply["superseded"] else "")
        print("  %s [%s] %s" % (reply["wordId"], status, reply["text"]))


def print_view(view):
    for g in view["groups"]:
        print("== %s" % g["label"])
        for r in g["records"]:
            print("%s %s %s%s%s %s" % (r["id"], r["state"], r["priority"] or "-", " re-decide" if r["due"] else "",
                                       " release passed: %s" % r["release_passed"] if r["release_passed"] else "", r["text"]))
            if r.get("discovered_from"):
                print("  Discovered while working on %s (provenance only)" % r["discovered_from"])
            print_answers(r)
    print(view["empty"] or "held: %d" % view["counts"]["held"])
    if view["release_error"]:  # the card's edge: unknown in the release view, never shown as none passed (finding 8)
        print("release: unknown -- %s" % view["release_error"].splitlines()[0])

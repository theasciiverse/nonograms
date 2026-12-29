#!/usr/bin/env python3
"""Records the catalog preview, asciiverse/nonograms.cast (hub/RECORDING.md):
the list, then the Sailboat and the Cat, played at 76x24 (the boards are small)
with the keys a player presses, the surest lines first.

    python3 asciiverse/record-preview.py out/nonograms [out.cast]

Needs pyte and ptyprocess.
"""
import json
import os
import sys
import tempfile
import time

from nono import Game, solutions

COLS, ROWS = 76, 24
program = os.path.abspath(sys.argv[1])
here = os.path.dirname(os.path.abspath(__file__))
target = sys.argv[2] if len(sys.argv) > 2 else os.path.join(here, "nonograms.cast")

home = tempfile.mkdtemp()
state = os.path.join(home, "state", "nonograms")
os.makedirs(state)
solved = {"heart": 41, "house": 38, "coffee": 77, "pine": 94, "ghost": 102, "mushroom": 155, "crown": 171}
with open(os.path.join(state, "progress.json"), "w") as file:
    json.dump({"version": 1, "puzzles": {k: {"solved": True, "best_seconds": v} for k, v in solved.items()}}, file)

STEP = 0.085
game = Game(program, home, COLS, ROWS)
marks = {}


def mark(name):
    marks[name] = round(time.time() - game.started, 1)


def solve(number, title, order, crosses=()):
    """Draws the rows in this order; crosses are squares marked as empty on the
    way: {after this row: (row, first column, last column)}."""
    game.wait(title, lambda: game.lines()[0].startswith(f"Puzzle {number}  "))
    game.cursor = 0, 0
    picture = solutions(*game.clues())[0]
    time.sleep(1.2)
    for row in order:
        only = [line if r == row else [0] * len(line) for r, line in enumerate(picture)]
        game.draw(only, pause=STEP)
        time.sleep(0.25)
        if row in crosses:
            r, first, last = crosses[row]
            assert not any(picture[r][first:last + 1])
            game.go(r, first, STEP)
            game.key("v", *["right"] * (last - first), "x", pause=STEP)
            game.cursor = r, last
            time.sleep(0.25)
            mark(f"{title}, crosses after row {row + 1}")
    game.wait("solved", lambda: game.shows("Solved!"))
    mark(f"{title} solved")
    time.sleep(1.8)
    game.key("enter")


game.wait("the list", lambda: game.shows("q quit"))
time.sleep(0.8)
game.key(*["down"] * 7, pause=0.22)
time.sleep(0.6)
game.key(*["down"] * 4, pause=0.15)
game.key("enter")
solve(12, "Sailboat", [7, 5, 4, 3, 2, 1, 0, 6, 8, 9], {5: (5, 0, 3)})
game.wait("the list", lambda: game.shows("8/14 solved"))
time.sleep(1.2)
game.key(*["up"] * 3, pause=0.22)
game.key("enter")
solve(9, "Cat", [2, 7, 1, 0, 3, 6, 4, 5], {1: (0, 2, 8)})
time.sleep(1.2)
end = time.time() - game.started
output = [(at, text) for at, text in game.output if at <= end]
game.stop()

header = {"version": 3, "term": {"cols": COLS, "rows": ROWS, "type": "xterm-256color"},
          "timestamp": int(time.time()), "idle_time_limit": 2.0,
          "command": "nonograms", "title": "Nonograms",
          "env": {"TERM": "xterm-256color", "COLORTERM": "truecolor", "LANG": "C.UTF-8"}}
with open(target, "w", encoding="utf-8") as file:
    file.write(json.dumps(header) + "\n")
    before = 0.0
    for at, text in output:
        file.write(json.dumps([round(at - before, 3), "o", text], ensure_ascii=False) + "\n")
        before = at
    file.write(json.dumps([round(end - before, 3), "o", "\x1b[?25l"]) + "\n")  # a last look
print(f"{target}: {os.path.getsize(target)} bytes, {end:.1f} s", marks)
print("\n".join(game.lines()))

"""Plays Nonograms on any system: reads the numbers of all fourteen puzzles off
the screen, finds every picture they allow (it must be exactly one) and draws it
with the keys a player presses, in the smallest window, with a break in the
middle. Then hints, mistakes, undo, a puzzle of one's own, a resize and a closed
window. Fails when something is not what it should be. For the smoke workflow;
less than a minute.

    python play-check.py PATH/TO/nonograms
    (pip install pyte ptyprocess; on Windows pyte pywinpty)
"""
import json
import os
import re
import signal
import sys
import tempfile
import time

from nono import WINDOWS, Game, ask, solutions

program = os.path.abspath(sys.argv[1])
# a home folder with letters that are not ASCII
home = os.path.join(tempfile.mkdtemp(), "Zoë Åström")
os.mkdir(home)
kept = os.path.join(home, "state", "nonograms", "progress.json")
PUZZLES = 14
COLS, ROWS = 60, 23
other_name = re.compile("picross|nintendo", re.I)


def progress():
    with open(kept, encoding="utf-8") as file:
        return json.load(file)["puzzles"]


def plain(game):
    text = "\n".join(game.lines())
    assert not other_name.search(text), text


print("--- the options")
listed, status = ask(program, home, "-list")
assert status == 0 and re.findall(r"^\d\d   Puzzle (\d+) ", listed, re.M) == [str(n + 1) for n in range(PUZZLES)], listed
usage, status = ask(program, home, "-h")
assert status == 0 and "nonograms -puzzle N" in usage and not other_name.search(usage), usage
text, status = ask(program, home)
assert status == 2 and "interactive terminal" in text, text
assert "state" not in os.listdir(home), "looking wrote something"

print(f"--- all puzzles at {COLS}x{ROWS}")
began = time.time()
game = Game(program, home, COLS, ROWS)
for number in range(1, PUZZLES + 1):
    drawn, _ = ask(program, home, "-solve", str(number))
    title = drawn.split(" (")[0]
    game.wait("the list", lambda: game.shows(f"{number - 1}/{PUZZLES} solved") and game.shows("q quit"))
    plain(game)
    assert game.shows(f"Puzzle {number} ") and not game.shows(title), game.lines()
    if number > 1:
        game.key("down")
    game.key("enter")
    game.wait(title, lambda: game.lines()[0].startswith(f"Puzzle {number}  ") and game.shows("q menu"))
    plain(game)
    pictures = solutions(*game.clues())
    assert len(pictures) == 1, f"{title}: {len(pictures)} solutions"
    picture = pictures[0]
    shape = [[int(line[2 * c:2 * c + 2] == "██") for c in range(len(picture[0]))]
             for line in drawn.split("\n")[2:2 + len(picture)]]
    assert shape == picture, f"{title}: -solve prints another picture\n{drawn}"
    game.cursor = 0, 0
    if title == "Crown":  # half of it, then leave and come back
        game.draw(picture[:3])
        game.wait("half a crown", lambda: game.shows("filled 19/"))
        game.key("q")
        game.wait("the list", lambda: game.shows("in progress"))
        game.key("q")
        game.leaves()
        ended = "".join(t for _, t in game.output)
        assert WINDOWS or "\x1b[?1049l" in ended, repr(ended[-200:])
        game = Game(program, home, COLS, ROWS)
        game.wait("the list", lambda: game.shows("in progress"))
        game.key(*["down"] * (number - 1), "enter")
        game.wait("half a crown", lambda: game.shows("filled 19/"))
        game.cursor = 0, 0
        picture = [[0] * len(row) for row in picture[:3]] + picture[3:]
    game.draw(picture, spans=number % 2 == 0)
    game.wait(f"{title} solved", lambda: game.shows(f"Solved! {title} in ") and game.shows("by Lazy Ants"))
    assert game.last["mistakes"] == "0" and game.last["solved"] == "true", game.last
    blocks = "\n".join(game.lines()).count("██")
    assert blocks == sum(map(sum, pictures[0])), f"{title}: {blocks} blocks"
    plain(game)
    print(f"{time.time() - began:5.1f} s  {title}: one solution, solved", flush=True)
    game.key("enter")
game.wait("all solved", lambda: game.shows(f"{PUZZLES}/{PUZZLES} solved"))
assert len(progress()) == PUZZLES and all(p["solved"] for p in progress().values()), progress()

print("--- rules, hint, mistakes, undo, clear")
game.key("?")
game.wait("the rules", lambda: game.shows("How to play") and game.shows("any key goes back"))
plain(game)
game.key("x", *["up"] * 20, "enter")
game.wait("Heart", lambda: game.shows("Heart 5x5"))
game.key("space", "e")
game.wait("the mistake", lambda: game.shows("1 mistake(s)"))
game.key("h")
game.wait("a fix", lambda: game.shows("hint: fixed a wrong mark, the square is empty") and game.shows("no mistakes"))
game.key("h")
game.wait("a reason", lambda: game.shows("proves this square is"))
game.key("u", "u")
game.wait("undone", lambda: game.shows("undone") and game.shows("1 mistake(s)"))
game.key("y", "x", "R")
game.wait("a question", lambda: game.shows("press R again"))
game.key("R")
game.wait("a clear board", lambda: game.shows("board cleared") and game.shows("filled 0/16"))
game.key("\x03")
game.leaves()

print("--- a puzzle of one's own, a resize, a closed window")
own = os.path.join(home, "ø.txt")
with open(own, "w", encoding="utf-8") as file:
    file.write("title: Møøse\ncolor: brown\n---\n#...#\n#####\n.###.\n..#..\n")
text, status = ask(program, home, "-check", own)
assert status == 0 and "exactly one solution" in text, text
game = Game(program, home, 30, 10, ["-file", own])
game.wait("the question", lambda: game.shows("This needs a window of"))
with game.lock:
    game.screen.resize(24, 80)
game.pty.setwinsize(24, 80)
game.wait("the puzzle", lambda: game.shows("Møøse 5x4") and game.shows("q menu"))
game.cursor = 0, 0
game.draw([[1, 0, 0, 0, 1]])
if WINDOWS:
    game.key("q", "q")
    game.leaves()
else:
    game.pty.kill(signal.SIGHUP)
    game.leaves()
assert any(p.get("board", [""])[0] == "#...#" for p in progress().values()), progress()
assert set(os.listdir(home)) <= {"state", "nonograms.log", "nonograms.cmd", "ø.txt"}, os.listdir(home)
print("ok")

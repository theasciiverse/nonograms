"""Nonograms in a pseudo-terminal on any system, for play-check.py and
record-preview.py. The player presses real keys and reads the numbers off the
screen; that a key was taken it sees in the debug log.
Needs pyte and ptyprocess (on Windows pywinpty).
"""
import os
import re
import signal
import subprocess
import sys
import threading
import time

import pyte

WINDOWS = sys.platform == "win32"
KEYS = {"up": "\x1b[A", "down": "\x1b[B", "right": "\x1b[C", "left": "\x1b[D",
        "enter": "\r", "esc": "\x1b", "space": " "}


def environment(home, **more):
    env = {k: v for k, v in os.environ.items()
           if not k.startswith(("VTE_", "TERM_PROGRAM", "KITTY_", "WT_", "TMUX", "NONOGRAMS", "XDG_"))
           and k != "NO_COLOR"}
    env.update(HOME=home, USERPROFILE=home, XDG_STATE_HOME=os.path.join(home, "state"),
               XDG_CONFIG_HOME=os.path.join(home, "config"), APPDATA=os.path.join(home, "config"),
               LOG_LEVEL="debug", TERM="xterm-256color", COLORTERM="truecolor",
               LANG="C.UTF-8", USER="player", LOGNAME="player", **more)
    return env


def ask(program, home, *args):
    """What the program prints with these options, and its exit status."""
    done = subprocess.run([program, *args], env=environment(home), capture_output=True,
                          stdin=subprocess.DEVNULL, timeout=60)
    return (done.stdout + done.stderr).decode("utf-8").replace("\r\n", "\n"), done.returncode


class Game:
    def __init__(self, program, home, cols=100, rows=30, args=()):
        self.log = os.path.join(home, "nonograms.log")
        open(self.log, "w").close()
        self.taken = self.sent = 0  # keys in the log, keys pressed
        self.at = 0  # how far the log has been read
        self.last = {}  # the last key's line in the log
        self.screen = pyte.Screen(cols, rows)
        self.stream = pyte.Stream(self.screen)
        self.lock = threading.Lock()
        self.output = []  # (seconds since the start, text)
        self.started = time.time()
        command, env = [program, *args], environment(home)
        if WINDOWS:
            from winpty import PtyProcess
            script = os.path.join(home, "nonograms.cmd")
            with open(script, "w", encoding="utf-8") as file:
                file.write(f"@chcp 65001 >nul\n@{subprocess.list2cmdline(command)} 2>\"{self.log}\"\n@exit %errorlevel%\n")
            self.pty = PtyProcess.spawn(["cmd.exe", "/c", script], dimensions=(rows, cols), env=env)
        else:
            from ptyprocess import PtyProcessUnicode
            self.pty = PtyProcessUnicode.spawn(
                ["/bin/sh", "-c", 'log=$1; shift; exec "$@" 2>"$log"', "sh", self.log, *command],
                dimensions=(rows, cols), env=env)
        threading.Thread(target=self.read, daemon=True).start()

    def read(self):
        while True:
            try:
                text = self.pty.read(65536)
            except Exception:
                return
            for query, answer in (("\x1b[6n", "\x1b[1;1R"), ("\x1b[c", "\x1b[?62;22c")):
                if query in text:
                    self.pty.write(answer)
            self.output.append((time.time() - self.started, text))
            with self.lock:
                self.stream.feed(text)

    def look(self):
        """Reads what is new in the log; the number of keys taken so far."""
        with open(self.log, "rb") as file:
            file.seek(self.at)
            new = file.read()
        new = new[:new.rfind(b"\n") + 1]
        self.at += len(new)
        for line in new.decode("utf-8", "replace").splitlines():
            if " msg=key " in line:
                self.taken += 1
                self.last = dict(re.findall(r'(\w+)=("[^"]*"|\S*)', line))
        return self.taken

    def key(self, *names, pause=0.0):
        """Presses keys, all at once or with a pause after each, and waits until
        the game has taken them."""
        for part in ([names] if not pause else [[name] for name in names]):
            self.pty.write("".join(KEYS.get(name, name) for name in part))
            self.sent += len(part)
            self.wait(f"answer to {part}", lambda: self.look() >= self.sent)
            time.sleep(pause)

    def lines(self):
        with self.lock:
            return [line.rstrip() for line in self.screen.display]

    def shows(self, text):
        """Whether the screen has this text; a line break counts as a space."""
        return text in " ".join(" ".join(self.lines()).split())

    def wait(self, what, true, seconds=20):
        until = time.time() + seconds
        while not (result := true()):
            if time.time() > until or (not self.pty.isalive() and time.time() > until - seconds + 2):
                with open(self.log, encoding="utf-8", errors="replace") as file:
                    print(file.read()[-1500:])
                sys.exit(f"MISSING: {what}\n" + "\n".join(self.lines()))
            time.sleep(0.01)
        return result

    def go(self, row, col, pause=0.0):
        """Moves the cursor to this square (from 0)."""
        y, x = getattr(self, "cursor", (0, 0))
        steps = (["down"] * (row - y) + ["up"] * (y - row)
                 + ["right"] * (col - x) + ["left"] * (x - col))
        if steps:
            self.key(*steps, pause=pause)
        self.cursor = row, col

    def clues(self):
        """The numbers beside the rows and above the columns, off the screen of
        an untouched board."""
        lines = self.lines()
        width, height = map(int, re.search(r"  (\d+)x(\d+)  ", lines[0]).groups())
        dots = [line for line in lines if line.endswith("·") and line.count("·") == width]
        assert len(dots) == height, "\n".join(lines)
        left = dots[0].index("·") - 3
        rows = [[int(n) for n in line[:left].split()] for line in dots]
        columns = [[] for _ in range(width)]
        for line in lines[1:lines.index(dots[0])]:
            for c in range(width):
                start = left + 1 + 3 * c + c // 5
                if number := line[start:start + 3].strip():
                    columns[c].append(int(number))
        return rows, columns

    def draw(self, picture, spans=True, pause=0.0):
        """Fills the squares of a picture, with spans or one by one."""
        for r, row in enumerate(picture):
            for run in re.finditer("1+", "".join(map(str, row))):
                first, last = run.start(), run.end() - 1
                self.go(r, first, pause)
                if spans and last > first:
                    self.key("v", *["right"] * (last - first), "space", pause=pause)
                    self.cursor = r, last
                else:
                    for c in range(first, last + 1):
                        self.go(r, c, pause)
                        self.key("space", pause=pause)

    def leaves(self):
        self.wait("end of the program", lambda: not self.pty.isalive())
        if self.pty.exitstatus:
            sys.exit(f"exit status {self.pty.exitstatus}")
        time.sleep(0.3)

    def stop(self):
        if self.pty.isalive():
            if WINDOWS:
                self.pty.terminate(force=True)
            else:
                self.pty.kill(signal.SIGKILL)
                self.pty.wait()


def ways(clue, n):
    """All ways to fill a line of n squares by these numbers."""
    clue = [c for c in clue if c]
    if not clue:
        return [(0,) * n]
    first, rest = clue[0], clue[1:]
    if not rest:
        return [(0,) * s + (1,) * first + (0,) * (n - s - first) for s in range(n - first + 1)]
    return [(0,) * s + (1,) * first + (0,) + tail
            for s in range(n - first - sum(rest) - len(rest) + 1)
            for tail in ways(rest, n - s - first - 1)]


def solutions(rows, columns):
    """Every picture these numbers allow. A solver of its own, not the game's."""
    found, open_boards = [], [([ways(r, len(columns)) for r in rows], [ways(c, len(rows)) for c in columns])]
    while open_boards:
        a, b = open_boards.pop()
        changed = True
        while changed:
            changed = False
            for one, other in ((a, b), (b, a)):
                for i, options in enumerate(one):
                    for j in range(len(other)):
                        values = {option[j] for option in options}
                        kept = [option for option in other[j] if option[i] in values]
                        if len(kept) < len(other[j]):
                            other[j], changed = kept, True
        if not all(a) or not all(b):
            continue
        unsure = [i for i, options in enumerate(a) if len(options) > 1]
        if not unsure:
            found.append([list(options[0]) for options in a])
            continue
        i = min(unsure, key=lambda i: len(a[i]))
        for option in a[i]:
            open_boards.append((a[:i] + [[option]] + a[i + 1:], list(b)))
    return found

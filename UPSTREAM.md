# For upstream

What could go back to
[lazy-ants/picross-cli](https://github.com/lazy-ants/picross-cli). Nothing has
been sent; David decides.

1. The README says there is always a line of pure logic to the next square. In
   puzzle 8, Crown, there is one point where no single row or column proves
   anything; the hint then takes a square from the solution. Its picture is still
   the only one.
2. The line of keys (102 columns) breaks anywhere in smaller windows, and the list
   with a solved picture below it needs up to 33 rows; both scroll the screen.
3. The board is lost when the terminal window is closed.
4. A window that changes size is drawn again only with the next key in the list.
5. golang.org/x/term instead of `stty` makes it run on Windows.
6. The page of rules behind `?`, progress in the state folder.

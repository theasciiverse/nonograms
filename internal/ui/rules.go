package ui

// rules is the page behind the ? key. It has to fit the smallest window.
const rules = `The numbers say which squares to fill. 4 2 beside a row:
four filled squares together, then at least one empty one,
then two together. Numbers above a column read downward.
When every row and column is right, the picture appears.

arrows, WASD   move
space, z       fill a square, again to clear it
x              mark a square that stays empty
c, backspace   clear a square
v              start a span: move, then space, x or c does
               the whole stretch
h              hint: fix a mistake or find a square
e              show mistakes, or hide them
u, y           undo, redo
R twice        clear the board
q, esc         back to the list; the board is kept
ctrl-c         quit; the board is kept
`

func rulesScreen(w Window, st Style) string {
	return w.fitted(st.Bold("How to play") + "\n\n" + rules + "\n" + st.Dim("any key goes back") + "\n")
}

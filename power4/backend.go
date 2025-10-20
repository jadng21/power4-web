package backend

type Player struct {
	ID    int
	Name  string
	Color string
}

type Game struct {
	Rows, Cols    int
	Board         [][]int
	Players       [2]Player
	CurrentPlayer int
	Winner        int
	Draw          bool
}

func NewGame(rows, cols int) Game {
	board := make([][]int, rows)
	for i := range board {
		board[i] = make([]int, cols)
	}
	var p1 Player
	var p2 Player
	p1.Color = "yellow"
	p1.ID = 1
	p2.ID = 2
	p2.Color = "red"
	var players []Player
	players = append(players, p1)
	players = append(players, p2)

	return Game{
		Rows:          rows,
		Cols:          cols,
		Board:         board,
		Players:       [2]Player(players),
		CurrentPlayer: 1,
		Winner:        0,
		Draw:          false,
	}
}

func (g *Game) PlayMove(col int) bool {
	if col < 0 || col >= g.Cols || g.Winner != 0 || g.Draw {
		return false
	}

	for r := g.Rows - 1; r >= 0; r-- {
		if g.Board[r][col] == 0 {
			g.Board[r][col] = g.CurrentPlayer

			if g.CheckWin(r, col) {
				g.Winner = g.CurrentPlayer
			} else if g.CheckDraw() {
				g.Draw = true
			} else {

				if g.CurrentPlayer == 1 {
					g.CurrentPlayer = 2
				} else {
					g.CurrentPlayer = 1
				}
			}
			return true
		}
	}

	return false
}

func (g *Game) CheckDraw() bool {
	for r := 0; r < g.Rows; r++ {
		for c := 0; c < g.Cols; c++ {
			if g.Board[r][c] == 0 {
				return false
			}
		}
	}
	return true
}

func (g *Game) CheckWin(row, col int) bool {
	player := g.Board[row][col]
	if player == 0 {
		return false
	}
	dirs := [][2]int{
		{0, 1},
		{1, 0},
		{1, 1},
		{1, -1},
	}
	for _, d := range dirs {
		count := 1

		for _, sign := range []int{1, -1} {
			r, c := row, col
			for {
				r += d[0] * sign
				c += d[1] * sign
				if r < 0 || r >= g.Rows || c < 0 || c >= g.Cols || g.Board[r][c] != player {
					break
				}
				count++
			}
		}
		if count >= 4 {
			return true
		}
	}
	return false
}

func (g *Game) Reset() {
	for r := 0; r < g.Rows; r++ {
		for c := 0; c < g.Cols; c++ {
			g.Board[r][c] = 0
		}
	}
	g.CurrentPlayer = 1
	g.Winner = 0
	g.Draw = false
}

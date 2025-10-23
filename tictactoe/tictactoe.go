package tictactoe

import (
	"crypto/sha256"
	"fmt"
	"gomcts/mcts"
)

type TicTacToeBoard struct {
	board        [3][3]int
	move         []int
	turnsElapsed int
	toPlay       int
	winner       int
}

func NewTicTacToeBoard() *TicTacToeBoard {
	return &TicTacToeBoard{
		toPlay: 1,
	}
}

func (t *TicTacToeBoard) WinnerValue() int {
	return t.WinnerHeuristic()
}

func (t *TicTacToeBoard) WinnerHeuristic() int {
	//TODO implement me
	panic("implement me")
}

func (t *TicTacToeBoard) GetMove() []int {
	return t.move
}

func (t *TicTacToeBoard) ApplyMove(move []int) mcts.Board {
	newBoard := &TicTacToeBoard{
		board:        cloneBoard(t.board),
		move:         move,
		turnsElapsed: t.turnsElapsed + 1,
		toPlay:       3 - t.toPlay,
	}
	newBoard.board[move[0]][move[1]] = t.toPlay
	newBoard.checkWinner()
	return newBoard
}

func (t *TicTacToeBoard) ToPlay() int {
	return t.toPlay
}

func (t *TicTacToeBoard) Hash() []byte {
	h := sha256.New()
	for i := range t.board {
		for j := range t.board[i] {
			h.Write([]byte{byte(t.board[i][j])})
		}
	}
	return h.Sum(nil)
}

func (t *TicTacToeBoard) Winner() int {
	return t.winner
}

func (t *TicTacToeBoard) checkWinner() {
	// Horiz
	if t.board[0][0] != 0 && t.board[0][0] == t.board[0][1] && t.board[0][0] == t.board[0][2] {
		t.winner = t.board[0][0]
		return
	}
	if t.board[1][0] != 0 && t.board[1][0] == t.board[1][1] && t.board[1][0] == t.board[1][2] {
		t.winner = t.board[1][0]
		return
	}
	if t.board[2][0] != 0 && t.board[2][0] == t.board[2][1] && t.board[2][0] == t.board[2][2] {
		t.winner = t.board[2][0]
		return
	}
	// Vert
	if t.board[0][0] != 0 && t.board[0][0] == t.board[1][0] && t.board[0][0] == t.board[2][0] {
		t.winner = t.board[0][0]
		return
	}
	if t.board[0][1] != 0 && t.board[0][1] == t.board[1][1] && t.board[0][1] == t.board[2][1] {
		t.winner = t.board[0][1]
		return
	}
	if t.board[0][2] != 0 && t.board[0][2] == t.board[1][2] && t.board[0][2] == t.board[2][2] {
		t.winner = t.board[0][2]
		return
	}
	// Diag
	if t.board[0][0] != 0 && t.board[0][0] == t.board[1][1] && t.board[0][0] == t.board[2][2] {
		t.winner = t.board[0][0]
		return
	}
	if t.board[0][2] != 0 && t.board[0][2] == t.board[1][1] && t.board[0][2] == t.board[2][0] {
		t.winner = t.board[0][2]
		return
	}

	// Tie
	if t.turnsElapsed == 9 {
		t.winner = -1
		return
	}
}

func (t *TicTacToeBoard) ExpandChildren() []mcts.Board {
	children := make([]mcts.Board, 0)
	nextToPlay := 3 - t.toPlay
	for i := range t.board {
		for j := range t.board[i] {
			if t.board[i][j] == 0 {
				newBoard := &TicTacToeBoard{
					board:        cloneBoard(t.board),
					move:         []int{i, j},
					turnsElapsed: t.turnsElapsed + 1,
					toPlay:       nextToPlay,
				}
				newBoard.board[i][j] = t.toPlay
				newBoard.checkWinner()
				children = append(children, newBoard)
			}
		}
	}
	return children
}

func cloneBoard(board [3][3]int) [3][3]int {
	result := [3][3]int{
		{board[0][0], board[0][1], board[0][2]},
		{board[1][0], board[1][1], board[1][2]},
		{board[2][0], board[2][1], board[2][2]},
	}
	return result
}

func toPiece(player int) string {
	if player == 0 {
		return "."
	} else if player == 1 {
		return "X"
	} else {
		return "O"
	}
}

func (t *TicTacToeBoard) ToString() string {
	return fmt.Sprintf("%s %s %s\n%s %s %s\n%s %s %s -> %s to play",
		toPiece(t.board[0][0]), toPiece(t.board[0][1]), toPiece(t.board[0][2]),
		toPiece(t.board[1][0]), toPiece(t.board[1][1]), toPiece(t.board[1][2]),
		toPiece(t.board[2][0]), toPiece(t.board[2][1]), toPiece(t.board[2][2]),
		toPiece(t.toPlay))
}

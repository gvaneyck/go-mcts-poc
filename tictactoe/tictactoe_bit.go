package tictactoe

import (
	"crypto/sha256"
	"fmt"
	"gomcts/mcts"
)

var masks = [...]uint64{
	(1 << 0) + (1 << 1) + (1 << 2),
	(1 << 3) + (1 << 4) + (1 << 5),
	(1 << 6) + (1 << 7) + (1 << 8),
	(1 << 0) + (1 << 3) + (1 << 6),
	(1 << 1) + (1 << 4) + (1 << 7),
	(1 << 2) + (1 << 5) + (1 << 8),
	(1 << 0) + (1 << 4) + (1 << 8),
	(1 << 2) + (1 << 4) + (1 << 6),
}

type TicTacToeBitBoard struct {
	boardX       uint64
	boardO       uint64
	move         []int
	turnsElapsed int
	toPlay       int
	winner       int
}

func NewTicTacToeBitBoard() *TicTacToeBitBoard {
	return &TicTacToeBitBoard{
		toPlay: 1,
	}
}

func (t *TicTacToeBitBoard) WinnerValue() int {
	return t.WinnerHeuristic()
}

func (t *TicTacToeBitBoard) WinnerHeuristic() int {
	//TODO implement me
	panic("implement me")
}

func (t *TicTacToeBitBoard) GetMove() []int {
	return t.move
}

func (t *TicTacToeBitBoard) ApplyMove(move []int) mcts.Board {
	newBoard := &TicTacToeBitBoard{
		boardX:       t.boardX,
		boardO:       t.boardO,
		move:         move,
		turnsElapsed: t.turnsElapsed + 1,
		toPlay:       3 - t.toPlay,
	}
	mask := uint64(1) << (move[0] + 3*move[1])
	if t.toPlay == 1 {
		newBoard.boardX = newBoard.boardX | mask
	} else {
		newBoard.boardO = newBoard.boardO | mask
	}
	newBoard.checkWinner()
	return newBoard
}

func (t *TicTacToeBitBoard) ToPlay() int {
	return t.toPlay
}

func (t *TicTacToeBitBoard) Hash() []byte {
	h := sha256.New()
	for i := range 9 {
		mask := uint64(1) << i
		if t.boardX&mask != 0 {
			h.Write([]byte{byte(1)})
		} else if t.boardO&mask != 0 {
			h.Write([]byte{byte(2)})
		} else {
			h.Write([]byte{byte(0)})
		}
	}
	return h.Sum(nil)
}

func (t *TicTacToeBitBoard) Winner() int {
	return t.winner
}

func (t *TicTacToeBitBoard) checkWinner() {
	for _, mask := range masks {
		if t.boardX&mask == mask {
			t.winner = 1
			return
		}
		if t.boardO&mask == mask {
			t.winner = 2
			return
		}
	}

	// Tie
	if t.turnsElapsed == 9 {
		t.winner = -1
		return
	}
}

func (t *TicTacToeBitBoard) ExpandChildren() []mcts.Board {
	children := make([]mcts.Board, 0)
	nextToPlay := 3 - t.toPlay
	for i := range 9 {
		mask := uint64(1) << i
		if t.boardX&mask == 0 && t.boardO&mask == 0 {
			newBoard := &TicTacToeBitBoard{
				boardX:       t.boardX,
				boardO:       t.boardO,
				move:         []int{i % 3, i / 3},
				turnsElapsed: t.turnsElapsed + 1,
				toPlay:       nextToPlay,
			}
			if t.toPlay == 1 {
				newBoard.boardX = newBoard.boardX | mask
			} else {
				newBoard.boardO = newBoard.boardO | mask
			}
			newBoard.checkWinner()
			children = append(children, newBoard)
		}
	}
	return children
}

func (t *TicTacToeBitBoard) ToString() string {
	return fmt.Sprintf("%s %s %s\n%s %s %s\n%s %s %s -> %s to play",
		toPieceBit(t.boardX, t.boardO, 0), toPieceBit(t.boardX, t.boardO, 1), toPieceBit(t.boardX, t.boardO, 2),
		toPieceBit(t.boardX, t.boardO, 3), toPieceBit(t.boardX, t.boardO, 4), toPieceBit(t.boardX, t.boardO, 5),
		toPieceBit(t.boardX, t.boardO, 6), toPieceBit(t.boardX, t.boardO, 7), toPieceBit(t.boardX, t.boardO, 8),
		toPiece(t.toPlay))
}

func toPieceBit(boardX uint64, boardO uint64, pos int) string {
	mask := uint64(1) << pos
	if boardX&mask != 0 {
		return toPiece(1)
	} else if boardO&mask != 0 {
		return toPiece(2)
	} else {
		return toPiece(0)
	}
}

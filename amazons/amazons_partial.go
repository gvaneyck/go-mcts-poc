package amazons

import (
	"crypto/sha256"
	"gomcts/mcts"
	"math/rand/v2"
	"strconv"
	"strings"
)

type AmazonsPartialBoard struct {
	mode   int
	board  uint64
	board2 uint64
	qpos   [8]int
	move   []int
	toPlay int
	winner int
}

func (t *AmazonsPartialBoard) WinnerValue() int {
	return strings.Count(t.ToString(), ".")
}

func (t *AmazonsPartialBoard) WinnerHeuristic() int {
	if t.mode == RANDOM {
		r := rand.IntN(3)
		if r == 0 {
			return mcts.TIE
		} else {
			return r
		}
	} else if t.mode == ALWAYS_WIN {
		return t.toPlay
	} else if t.mode == ALWAYS_LOSE {
		return 3 - t.toPlay
	} else if t.mode == ALWAYS_TIE {
		return mcts.TIE
	} else if t.mode == P1_WIN {
		return 1
	} else if t.mode == P2_WIN {
		return 2
	} else if t.mode == CONTROL || t.mode == CONTROL_BONUS || t.mode == CONTROL_BONUS2 {
		b1 := t.board
		b2 := t.board2
		p1score := 0
		p2score := 0
		p1moves := make(chan int, 200)
		for i := range 4 {
			p1moves <- t.qpos[i]
		}
		p2moves := make(chan int, 200)
		for i := range 4 {
			p2moves <- t.qpos[i+4]
		}
		for len(p1moves) > 0 || len(p2moves) > 0 {
			accumulateMoves(b1, b2, p1moves)
			accumulateMoves(b1, b2, p2moves)
			b1, b2 = fillMoves(b1, b2, p1moves)
			b1, b2 = fillMoves(b1, b2, p2moves)
			p1score += len(p1moves)
			p2score += len(p2moves)
		}

		if t.mode == CONTROL_BONUS {
			if t.toPlay == 1 {
				p1score = int(1.5 * float64(p1score))
			} else {
				p2score = int(1.5 * float64(p2score))
			}
		}

		if t.mode == CONTROL_BONUS2 {
			if t.toPlay == 1 {
				p1score = int(2 * float64(p1score))
			} else {
				p2score = int(2 * float64(p2score))
			}
		}

		if p1score > p2score {
			return 1
		} else if p1score < p2score {
			return 2
		} else if t.toPlay == 1 {
			return 2
		} else if t.toPlay == 2 {
			return 1
		} else {
			return mcts.TIE
		}
	} else {
		panic("Invalid heuristic mode")
	}
}

func NewAmazonsPartialBoard(heuristic int) *AmazonsPartialBoard {
	return &AmazonsPartialBoard{
		mode:   heuristic,
		board:  (1 << 3) + (1 << 6) + (1 << 30) + (1 << 39) + (1 << 60),
		board2: (1 << 5) + (1 << 29) + (1 << 32),
		qpos:   [8]int{3, 6, 30, 39, 60, 69, 93, 96},
		toPlay: 1,
	}
}

func FromAmazonsPartialBoard(board string, heuristic int) *AmazonsPartialBoard {
	b1 := uint64(0)
	b2 := uint64(0)
	qpos := [8]int{}
	q1 := 0
	q2 := 4
	xs := 0
	space := 0
	for _, c := range board {
		if c == 'A' {
			if q1 < 4 {
				qpos[q1] = space
			}
			q1++
		} else if c == 'B' {
			if q2 < 8 {
				qpos[q2] = space
			}
			q2++
		} else if c == 'x' {
			xs++
		} else if c == '.' {
			space++
			continue
		} else {
			continue
		}

		if space < 64 {
			b1 += 1 << space
		} else {
			b2 += 1 << (space - 64)
		}

		space++
	}
	if q1 != 4 {
		panic("Incorrect number of A queens")
	}
	if q2 != 8 {
		panic("Incorrect number of B queens")
	}
	if space != 100 {
		panic("Incorrect number of board spaces: " + strconv.Itoa(space))
	}
	return &AmazonsPartialBoard{
		mode:   heuristic,
		board:  b1,
		board2: b2,
		qpos:   qpos,
		toPlay: (xs % 2) + 1,
	}
}

func (t *AmazonsPartialBoard) GetMove() []int {
	return t.move
}

func (t *AmazonsPartialBoard) ToPlay() int {
	return t.toPlay
}

func (t *AmazonsPartialBoard) Winner() int {
	return t.winner
}

func (t *AmazonsPartialBoard) ExpandChildren() []mcts.Board {
	var children []mcts.Board
	if t.move == nil || t.move[0] > 0 {
		// Pick a queen
		for i := range 4 {
			q := i
			if t.ToPlay() == 2 {
				q += 4
			}
			newBoard := &AmazonsPartialBoard{
				mode:   t.mode,
				board:  t.board,
				board2: t.board2,
				move:   []int{-1, q},
				toPlay: t.toPlay,
			}
			for idx := range 8 {
				newBoard.qpos[idx] = t.qpos[idx]
			}
			children = append(children, newBoard)
		}
	} else if t.move[0] == -1 {
		// Pick a queen move direction [ qidx ]
		for i := range 8 {
			newBoard := &AmazonsPartialBoard{
				mode:   t.mode,
				board:  t.board,
				board2: t.board2,
				move:   []int{-2, t.move[1], i},
				toPlay: t.toPlay,
			}
			for idx := range 8 {
				newBoard.qpos[idx] = t.qpos[idx]
			}
			children = append(children, newBoard)
		}
	} else if t.move[0] == -2 {
		// Queen move in direction [ qidx, dir ]
		qidx := t.move[1]
		q := t.qpos[qidx]
		qdir := deltas[t.move[2]]
		qrow := q/10 + qdir[0]
		qcol := q%10 + qdir[1]
		qpos := q + qdir[2]
		var qopen bool
		if qpos < 0 || qpos >= 100 {
			qopen = false
		} else if qpos < 64 {
			qopen = t.board&(1<<qpos) == 0
		} else {
			qopen = t.board2&(1<<(qpos-64)) == 0
		}

		// Clear q pos
		sb1 := t.board
		sb2 := t.board2
		if q < 64 {
			sb1 -= 1 << q
		} else {
			sb2 -= 1 << (q - 64)
		}
		for qrow >= 0 && qrow < 10 && qcol >= 0 && qcol < 10 && qopen {
			newBoard := &AmazonsPartialBoard{
				mode:   t.mode,
				board:  sb1,
				board2: sb2,
				move:   []int{-3, t.move[1], qpos},
				toPlay: t.toPlay,
			}
			for idx := range 8 {
				newBoard.qpos[idx] = t.qpos[idx]
			}
			newBoard.qpos[qidx] = qpos
			children = append(children, newBoard)

			// Step queen
			qrow += qdir[0]
			qcol += qdir[1]
			qpos += qdir[2]
			if qpos < 0 || qpos >= 100 {
				qopen = false
			} else if qpos < 64 {
				qopen = sb1&(1<<qpos) == 0
			} else {
				qopen = sb2&(1<<(qpos-64)) == 0
			}
		}
	} else if t.move[0] == -3 {
		// Pick an arrow direction [ qidx, newpos ]
		for i := range 8 {
			newBoard := &AmazonsPartialBoard{
				mode:   t.mode,
				board:  t.board,
				board2: t.board2,
				move:   []int{-4, t.move[1], t.move[2], i},
				toPlay: t.toPlay,
			}
			for idx := range 8 {
				newBoard.qpos[idx] = t.qpos[idx]
			}
			children = append(children, newBoard)
		}
	} else if t.move[0] == -4 {
		// Shoot arrow (full move) [ qidx, newpos, dir ]
		qpos := t.move[2]
		a := t.move[2]
		adir := deltas[t.move[3]]
		arow := a/10 + adir[0]
		acol := a%10 + adir[1]
		apos := a + adir[2]
		var aopen bool
		if apos < 0 || apos >= 100 {
			aopen = false
		} else if apos < 64 {
			aopen = t.board&(1<<apos) == 0
		} else {
			aopen = t.board2&(1<<(apos-64)) == 0
		}
		for arow >= 0 && arow < 10 && acol >= 0 && acol < 10 && aopen {
			newBoard := &AmazonsPartialBoard{
				mode:   t.mode,
				board:  t.board,
				board2: t.board2,
				move:   []int{t.move[1], t.move[2], apos},
				toPlay: 3 - t.toPlay,
			}
			for idx := range 8 {
				newBoard.qpos[idx] = t.qpos[idx]
			}
			if qpos < 64 {
				newBoard.board += 1 << qpos
			} else {
				newBoard.board2 += 1 << (qpos - 64)
			}
			if apos < 64 {
				newBoard.board += 1 << apos
			} else {
				newBoard.board2 += 1 << (apos - 64)
			}
			children = append(children, newBoard)

			// Step arrow
			arow += adir[0]
			acol += adir[1]
			apos += adir[2]
			if apos < 0 || apos >= 100 {
				aopen = false
			} else if apos < 64 {
				aopen = t.board&(1<<apos) == 0
			} else {
				aopen = t.board2&(1<<(apos-64)) == 0
			}
		}
	} else {
		panic("Invalid move")
	}
	return children
}

func (t *AmazonsPartialBoard) ApplyMove(move []int) mcts.Board {
	newBoard := &AmazonsPartialBoard{
		board:  t.board,
		board2: t.board2,
		move:   move,
		toPlay: 3 - t.toPlay,
	}
	for idx := range 8 {
		newBoard.qpos[idx] = t.qpos[idx]
	}
	i := move[0]
	q := newBoard.qpos[i]
	qpos := move[1]
	apos := move[2]
	if q < 64 {
		newBoard.board -= 1 << q
	} else {
		newBoard.board2 -= 1 << (q - 64)
	}
	newBoard.qpos[i] = qpos
	if qpos < 64 {
		if newBoard.board&(1<<qpos) != 0 {
			panic("Invalid queen move")
		}
		newBoard.board += 1 << qpos
	} else {
		if newBoard.board2&(1<<(qpos-64)) != 0 {
			panic("Invalid queen move")
		}
		newBoard.board2 += 1 << (qpos - 64)
	}
	if apos < 64 {
		if newBoard.board&(1<<apos) != 0 {
			panic("Invalid arrow move")
		}
		newBoard.board += 1 << apos
	} else {
		if newBoard.board2&(1<<(apos-64)) != 0 {
			panic("Invalid arrow move")
		}
		newBoard.board2 += 1 << (apos - 64)
	}
	return newBoard
}

func (t *AmazonsPartialBoard) Hash() []byte {
	h := sha256.New()
	write64(h, t.board)
	write64(h, t.board2)
	for i := range 8 {
		write8(h, t.qpos[i])
	}
	return h.Sum(nil)
}

func (t *AmazonsPartialBoard) ToString() string {
	result := boardString(t.board, t.board2, false)
	for i, q := range t.qpos {
		if i < 4 {
			result = result[:q] + "A" + result[q+1:]
		} else {
			result = result[:q] + "B" + result[q+1:]
		}
	}
	for i := range 9 {
		idx := i*11 + 10
		result = result[:idx] + "\n" + result[idx:]
	}
	return result
}

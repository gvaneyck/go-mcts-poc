package mcts

import (
	"bytes"
	"fmt"
	"math"
	"math/rand/v2"
	"sync"
	"sync/atomic"
	"time"
)

const (
	NO_WIN = 0
	TIE    = -1
)

type MCTSConfig struct {
	// Unset (0) means ignore
	MaxIter            int64
	MaxTimeMs          int64
	LimitPlayoutDepth  int // Includes expanded child, so 1 means instantly use the heuristic
	LimitPlayoutPlayer int // If set to a player, only stops limited playouts when that player is to play
	Threads            int
	Seed               uint64
	r                  *rand.Rand
}

type TreeNode struct {
	children      []*TreeNode
	childrenMutex sync.Mutex
	Board         Board
	visits        atomic.Int64
	wins          atomic.Int64
	isSolved      bool
	SolvedWinner  int
}

func (t *TreeNode) reset() {
	t.children = nil
	t.Board = nil
	t.visits.Store(int64(0))
	t.wins.Store(int64(0))
	t.isSolved = false
	t.SolvedWinner = 0
}

type Board interface {
	ToPlay() int
	Winner() int          // 0 indicates tie, -1 is no winner yet
	WinnerValue() int     // final score if board is terminal
	WinnerHeuristic() int // score for the to move player, -1 loss, 0 tie, 1 win
	ExpandChildren() []Board
	GetMove() []int        // Must return a common representation for full moves
	ApplyMove([]int) Board // Must use a common representation
	Hash() []byte          // Must hash a common representation
	ToString() string
}

var nodePool sync.Pool = sync.Pool{
	New: func() any {
		return &TreeNode{}
	},
}

func InitTree(board Board) *TreeNode {
	node := nodePool.Get().(*TreeNode)
	node.reset()
	node.Board = board
	return node
}

func CleanupTree(t *TreeNode, exclude *TreeNode) {
	if t == exclude {
		return
	}
	if t.children != nil {
		for _, child := range t.children {
			CleanupTree(child, exclude)
		}
	}
	nodePool.Put(t)
}

func Search(root *TreeNode, config *MCTSConfig) (int64, int64) {
	if config.r == nil {
		config.r = rand.New(rand.NewPCG(config.Seed, 1))
	}

	var iter atomic.Int64
	t0 := time.Now()

	simulateLoop := func(rand *rand.Rand) {
		for true {
			if config.MaxIter > 0 && iter.Load() >= config.MaxIter {
				break
			}
			if config.MaxTimeMs > 0 && time.Since(t0).Milliseconds() >= config.MaxTimeMs {
				break
			}
			if root.isSolved {
				break
			}

			simulate(root, true, config, rand)
			iter.Add(1)
		}
	}
	if config.Threads > 0 {
		var wg sync.WaitGroup
		for range config.Threads {
			threadRand := rand.New(rand.NewPCG(config.r.Uint64(), 1))
			wg.Go(func() { simulateLoop(threadRand) })
		}
		wg.Wait()
	} else {
		simulateLoop(config.r)
	}

	return time.Now().Sub(t0).Microseconds(), iter.Load()
}

func PrintBest(node *TreeNode) {
	if node.children == nil || len(node.children) == 0 {
		return
	}

	fmt.Printf("(%t %d)\n", node.isSolved, node.SolvedWinner)
	bestChild, bestChildScore := getBestChild(node)
	fmt.Printf("Picked (%f, %d)\n%s\n\n", bestChildScore, bestChild.SolvedWinner, bestChild.Board.ToString())

	PrintBest(bestChild)
}

func getBestChild(node *TreeNode) (*TreeNode, float64) {
	// Prefer children in this order
	// - (1) Only child
	// - (2) Solved winning child
	// - (3) Child with most visits and positive score
	// - (4) Solved tie child
	// - (5) Child with most visits
	var bestChild *TreeNode
	var bestChildVisits float64
	bestChildQuality := 5
	for _, child := range node.children {
		visits := float64(child.visits.Load())
		score := float64(child.wins.Load()) / visits
		if bestChild == nil {
			bestChild = child
			bestChildVisits = visits
			// Don't set quality, just let loop terminate if only child
		} else if child.isSolved && child.SolvedWinner == node.Board.ToPlay() {
			if bestChildQuality != 2 || child.Board.WinnerValue() > bestChild.Board.WinnerValue() {
				bestChild = child
				bestChildVisits = visits
				bestChildQuality = 2
			}
		} else if bestChildQuality >= 3 && score > 0 && visits > bestChildVisits {
			bestChild = child
			bestChildVisits = visits
			bestChildQuality = 3
		} else if bestChildQuality >= 4 && child.isSolved && child.SolvedWinner == TIE {
			bestChild = child
			bestChildVisits = visits
			bestChildQuality = 4
		} else if bestChildQuality >= 5 && visits > bestChildVisits {
			bestChild = child
			bestChildVisits = visits
			bestChildQuality = 5
		}
	}

	return bestChild, bestChildVisits
}

func simulate(node *TreeNode, expand bool, config *MCTSConfig, rand *rand.Rand) int {
	// Selection priority
	// - This node is already solved, return winner
	// - Children not initialized and we've already expanded once, random playout & track stats & return
	// Expand children here
	// - No children, mark solved (other player wins, checkmate) & return
	// - Child is solved and is current player winner, mark solved (current player) & return
	// - All children are solved, mark solved (tie if present otherwise loss) & return
	// - Some or no children are solved, UCB select unsolved child & track stats & return

	if node.isSolved {
		// Already solved
		return node.SolvedWinner
	} else if node.children == nil && !expand {
		// Random sim
		node.visits.Add(1)
		winner := randomPlayout(node.Board, config, rand)
		if winner > 0 {
			if winner == node.Board.ToPlay() {
				node.wins.Add(int64(1))
			} else {
				node.wins.Add(int64(-1))
			}
		}
		return winner
	}

	// Expand children
	if node.children == nil {
		node.childrenMutex.Lock()
		if node.children == nil {
			childBoards := node.Board.ExpandChildren()
			childNodes := make([]*TreeNode, len(childBoards))
			for i, childBoard := range childBoards {
				childNode := nodePool.Get().(*TreeNode)
				childNode.reset()
				childNode.Board = childBoard
				childNodes[i] = childNode

				childWinner := childBoard.Winner()
				if childWinner != NO_WIN {
					childNodes[i].isSolved = true
					childNodes[i].SolvedWinner = childWinner
				}
			}
			node.children = childNodes

			// Stop future expansion this simulation
			expand = false
		}
		node.childrenMutex.Unlock()
	}

	if len(node.children) == 0 {
		// Current player has no moves and loses
		node.isSolved = true
		node.SolvedWinner = 3 - node.Board.ToPlay()
		return node.SolvedWinner
	}

	// Check for solved children
	allChildrenSolved := true
	bestChildWinner := NO_WIN
	for _, child := range node.children {
		if child.isSolved {
			if child.SolvedWinner == node.Board.ToPlay() {
				node.isSolved = true
				node.SolvedWinner = node.Board.ToPlay()
				return node.SolvedWinner
			} else if bestChildWinner == 0 {
				// First solved child
				bestChildWinner = child.SolvedWinner
			} else if child.SolvedWinner == TIE {
				// Prefer ties
				bestChildWinner = TIE
			}
		} else {
			allChildrenSolved = false
		}
	}
	if allChildrenSolved {
		node.isSolved = true
		node.SolvedWinner = bestChildWinner
		return node.SolvedWinner
	}

	// Pick child (UCB), non-solved only
	parentVisits := math.Log(float64(node.visits.Add(1)))
	var bestChild *TreeNode
	var bestChildScore float64
	for _, child := range node.children {
		if child.isSolved {
			continue
		}

		childVisits := float64(child.visits.Load())
		if childVisits == 0 {
			bestChild = child
			break
		}
		childWins := float64(child.wins.Load())
		score := childWins/childVisits + math.Sqrt2*math.Sqrt(parentVisits/childVisits)
		if score > bestChildScore || bestChildScore == 0 {
			bestChild = child
			bestChildScore = score
		}
	}

	if bestChild == nil {
		// Node was solved by another thread, return tie to be safe-ish
		return -1
	}

	winner := simulate(bestChild, expand, config, rand)
	if winner > 0 {
		if winner == node.Board.ToPlay() {
			node.wins.Add(int64(1))
		} else {
			node.wins.Add(int64(-1))
		}
	}
	return winner
}

func randomPlayout(board Board, config *MCTSConfig, rand *rand.Rand) int {
	var children []Board
	cur := board
	depth := 0
	lastPlayer := board.ToPlay()
	for true {
		if cur.Winner() != 0 {
			return cur.Winner()
		}

		children = cur.ExpandChildren()
		if len(children) == 0 {
			// Checkmate, other player wins
			return 3 - cur.ToPlay()
		}

		if children[0].ToPlay() != lastPlayer {
			lastPlayer = children[0].ToPlay()
			depth++
			if config.LimitPlayoutDepth > 0 && depth >= config.LimitPlayoutDepth {
				if config.LimitPlayoutPlayer != 0 {
					if config.LimitPlayoutPlayer == cur.ToPlay() {
						return cur.WinnerHeuristic()
					}
				} else {
					return cur.WinnerHeuristic()
				}
			}
		}

		cur = children[rand.IntN(len(children))]
	}

	panic("Bad random playout")
}

func BestMove(tree *TreeNode) []int {
	var move []int
	toPlay := tree.Board.ToPlay()
	cur := tree
	for cur.Board.ToPlay() == toPlay {
		cur, _ = getBestChild(cur)
		if cur == nil {
			// May return nil if no full move found (likely due to not enough sims)
			return move
		}
	}
	return cur.Board.GetMove()
}

func ApplyMove(tree *TreeNode, move []int) *TreeNode {
	targetBoard := tree.Board.ApplyMove(move)
	targetHash := targetBoard.Hash()
	result := dfs(tree, targetHash, targetBoard.ToPlay())
	if result != nil {
		CleanupTree(tree, result)
		return result
	} else {
		// Move not found
		return InitTree(targetBoard)
	}
}

func dfs(node *TreeNode, hash []byte, toPlay int) *TreeNode {
	for _, child := range node.children {
		if child.Board.ToPlay() == toPlay {
			if bytes.Equal(hash, child.Board.Hash()) {
				return child
			}
		} else {
			dfs(child, hash, toPlay)
		}
	}
	return nil
}

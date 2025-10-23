package main

import (
	"fmt"
	"gomcts/amazons"
	"gomcts/mcts"
	"log"
	"os"
	"runtime/debug"
	"runtime/pprof"
	"time"
)

// TODO
// Perf/QOL/Feature
// - Board pooling
// - Init SolvedWinner correctly
// - Best move should always return something if there is a move (1 sim returns nil)
// - Playout depth counts player changes, not expansions
// - Finish partial move amazons/mcts
// - Memory reuse/allocation/pooling
// - Profiling
// Run tournament
// - Sim variation
// - Time variation (plus thread variation)
// - Board variation
// - Playout depth (plus to play option)
// - Winner heuristic variation
// Go-ify
// - Each board gets its own package
// - Better var names
// - Structs instead of array of arrays
// - Constants
// - Errors instead of panics/nils

type TestScenario struct {
	board  string
	winner int
}

func main() {
	debug.SetGCPercent(300)
	f, err := os.Create("test.pprof")
	if err != nil {
		log.Fatal(err)
	}
	pprof.StartCPUProfile(f)
	defer pprof.StopCPUProfile()

	//test := TestScenario{board: "xxxxxxxxxA\nxxxxxxxxxA\nxxxxxxxxxA\nxxxxxxxxxB\nx....xxxxB\nx.A.BxxxxB\nx....xxxxx\nxxxxxxxxxx\nxxxxxxxxxx\nxxxxxxxxxx", winner: 1}
	test := TestScenario{board: "xxxxxxxxxA\nxxxxxxxxxA\nxxxxxxxxxA\nxxxxxxxxxB\nx....xxxxB\nx.AB.xxxxB\nx....xxxxx\nxxxxxxxxxx\nxxxxxxxxxx\nxxxxxxxxxx", winner: 2}
	//test := TestScenario{board: "xxxxxxxxxA\nxxxxxxxxxA\nxxxxxxxxxA\nxxxxxxxxxB\n......xxxB\n..AB..xxxB\n......xxxx\nxxxxxxxxxx\nxxxxxxxxxx\nxxxxxxxxxx", winner: 2}
	//test := TestScenario{board: ".xxxx.xxxA\n.xxxx.xxxA\n.xxxx.xxxA\n.xxxx.xxxB\n......xxxB\n..AB..xxxB\n......xxxx\nxxxxxxxxxx\nxxxxxxxxxx\nxxxxxxxxxx", winner: 2}
	//test := TestScenario{board: "..xxxx..xA\n..xxxx..xA\n..xxxx..xA\n..xxxx..xB\n........xB\n...AB...xB\n........xx\nxxxxxxxxxx\nxxxxxxxxxx\nxxxxxxxxxx", winner: 2}
	//test := TestScenario{board: "..xxxx..xA\n..xxxx..xA\n..xxxx..xA\n..xxxx..xB\n..xxxx..xB\n..xxxx..xB\n..xxxx..xx\n........xx\n...AB...xx\n........xx", winner: 2}
	//test := TestScenario{board: "...xx...xA\n...xx...xA\n...xx...xA\n...xx...xB\n...xx...xB\n...xx...xB\n..xxxx..xx\n........xx\n...AB...xx\n........xx", winner: 2}

	competitors := [][]int{}
	for heuristic := range 3 {
		for depth := range 3 {
			for depthPlayer := range 3 {
				competitors = append(competitors, []int{heuristic + 6, (depth + 1) * (depth + 1), depthPlayer})
			}
		}
	}
	competitors = append(competitors, []int{0, 0, 0})

	iter := 100000
	games := 100
	wins := []int{}
	for i, c1 := range competitors {
		for j, c2 := range competitors {
			if i == j {
				continue
			}
			t0 := time.Now()
			winResult := compete(test, games, iter, c1, c2)
			fmt.Printf("%v,%v,%d,%f\n", c1, c2, winResult, time.Since(t0).Seconds())
			wins = append(wins, winResult)
		}
	}

	//for heuristic := range 9 {
	//	for depth := range 3 {
	//		for depthPlayer := range 3 {
	//			stabilize(testBoardString, (depth+1)*(depth+1), depthPlayer, heuristic)
	//		}
	//	}
	//}
	//
	//// Full playouts
	//stabilize(testBoardString, 0, 0, 0)
}

func compete(test TestScenario, games int, iter int, c1 []int, c2 []int) int {
	wins := 0
	for seed := range games {
		config1 := &mcts.MCTSConfig{MaxTimeMs: 200, LimitPlayoutDepth: c1[1], LimitPlayoutPlayer: c1[2], Threads: 20, Seed: uint64(seed)}
		board1 := amazons.FromAmazonsPartialBoard(test.board, c1[0])
		tree1 := mcts.InitTree(board1)

		config2 := &mcts.MCTSConfig{MaxTimeMs: 200, LimitPlayoutDepth: c2[1], LimitPlayoutPlayer: c2[2], Threads: 20, Seed: uint64(seed)}
		board2 := amazons.FromAmazonsPartialBoard(test.board, c2[0])
		tree2 := mcts.InitTree(board2)

		var move []int
		for true {
			mcts.Search(tree1, config1)
			//a, b := mcts.Search(tree1, config1)
			//fmt.Printf("%v %v\n", a, b)
			move = mcts.BestMove(tree1)
			if move == nil {
				mcts.CleanupTree(tree1, nil)
				mcts.CleanupTree(tree2, nil)
				break
			}

			tree1 = mcts.ApplyMove(tree1, move)
			tree2 = mcts.ApplyMove(tree2, move)

			mcts.Search(tree2, config2)
			move = mcts.BestMove(tree2)
			if move == nil {
				mcts.CleanupTree(tree1, nil)
				mcts.CleanupTree(tree2, nil)
				break
			}

			tree1 = mcts.ApplyMove(tree1, move)
			tree2 = mcts.ApplyMove(tree2, move)
		}

		if tree1.SolvedWinner == test.winner || tree1.SolvedWinner == 0 && tree1.Board.ToPlay() != test.winner {
			wins++
		}
	}
	return wins
}

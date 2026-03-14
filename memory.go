package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"memory/solvers"
)

type SolverInput struct {
	name   string
	solve  func(int) float64
	active bool
}

type SolverResponse struct {
	name          string
	pairs         int
	expectedTurns float64
	runtime       time.Duration
}

func (response SolverResponse) String() string {
	return strings.Join([]string{
		response.name,
		"computed",
		strconv.FormatFloat(response.expectedTurns, 'f', 3, 64),
		"expected turns for a",
		strconv.Itoa(response.pairs),
		"pair game in",
		response.runtime.String(),
	}, " ")
}

func main() {
	pairsPtr := flag.Int("pairs", 5, "how many pairs are in the game")
	simPtr := flag.Bool("s", false, "solve using simulation")
	bfPtr := flag.Bool("b", false, "solve using brute force")
	recurPtr := flag.Bool("r", false, "solve using recursion")
	memoPtr := flag.Bool("m", false, "solve using memoization")
	dpPtr := flag.Bool("d", false, "solve using dynamic programming")

	flag.Parse()

	pairs := *pairsPtr
	if pairs < 1 {
		fmt.Printf("invalid nonpositive value %d for pairs\n", pairs)
		os.Exit(1)
	}

	inputs := [...]SolverInput{
		{"Simulation", solvers.Simulation, *simPtr},
		{"Brute Force", solvers.BruteForce, *bfPtr},
		{"Recursion", solvers.Recursion, *recurPtr},
		{"Memoization", solvers.Memoization, *memoPtr},
		{"Dynamic Programming", solvers.DynamicProgramming, *dpPtr},
	}

	responses := make(chan SolverResponse)
	var wg sync.WaitGroup
	for _, input := range inputs {
		if input.active {
			wg.Add(1)
			go func(input SolverInput) {
				defer wg.Done()
				start := time.Now()
				expectedTurns := input.solve(pairs)
				duration := time.Since(start)
				responses <- SolverResponse{input.name, pairs, expectedTurns, duration}
			}(input)
		}
	}

	go func() {
		wg.Wait()
		close(responses)
	}()

	for response := range responses {
		fmt.Println(response)
	}
}

package solvers

import (
	"strconv"

	"memory/deck"
)

const (
	numSimulations = 200
)

func Simulation(pairs int) (expectedTurns float64) {
	d := deck.New(pairs)

	var totalTurns, numGames int
	for range numSimulations {
		d.Shuffle()
		totalTurns += d.PlayGame()
		numGames++
	}

	return float64(totalTurns) / float64(numGames)
}

func BruteForce(pairs int) (expectedTurns float64) {
	d := deck.New(pairs)

	var totalTurns, numGames int
	for {
		totalTurns += d.PlayGame()
		numGames++
		if ok := d.NextPermutation(); !ok {
			break
		}
	}

	return float64(totalTurns) / float64(numGames)
}

type State struct {
	pairsLeft, seen int
}

func (s State) Hash() string {
	return strconv.Itoa(s.pairsLeft) + "-" + strconv.Itoa(s.seen)
}

func Recursion(pairs int) (expectedTurns float64) {
	return recurHelper(State{pairs, 0})
}

func recurHelper(s State) (expectedTurns float64) {
	pairsLeft := s.pairsLeft
	seen := s.seen

	// base cases
	if pairsLeft == 1 || pairsLeft == seen {
		return float64(pairsLeft)
	}

	remaining := 2*pairsLeft - seen

	// pick first card, chance to match from memory
	probMatchFromMemory := float64(seen) / float64(remaining)
	if seen > 0 {
		expectedTurns += probMatchFromMemory * (1 + recurHelper(State{pairsLeft - 1, seen - 1}))
	}
	remaining--

	// if no match from memory, pick second card, 3 possible outcomes
	//   lucky match -> 1 less pair to match
	//   repeat card -> 1 less pair to match but we waste a turn
	//   new card    -> same # of pairs, but 2 more cards seen
	probLuckyMatch := (1 - probMatchFromMemory) * float64(1) / float64(remaining)
	expectedTurns += probLuckyMatch * (1 + recurHelper(State{pairsLeft - 1, seen}))

	probRepeat := (1 - probMatchFromMemory) * float64(seen) / float64(remaining)
	if seen > 0 {
		expectedTurns += probRepeat * (2 + recurHelper(State{pairsLeft - 1, seen}))
	}

	probNew := (1 - probMatchFromMemory) * float64(remaining-seen-1) / float64(remaining)
	if remaining-seen-1 > 0 {
		expectedTurns += probNew * (1 + recurHelper(State{pairsLeft, seen + 2}))
	}

	return expectedTurns
}

func Memoization(pairs int) (expectedTurns float64) {
	return memoHelper(State{pairs, 0}, make(map[string]float64))
}

func memoHelper(s State, memo map[string]float64) (expectedTurns float64) {
	pairsLeft := s.pairsLeft
	seen := s.seen

	// base cases
	if pairsLeft == 1 || pairsLeft == seen {
		return float64(pairsLeft)
	}

	hash := s.Hash()

	val, ok := memo[hash]
	if ok {
		return val
	}

	remaining := 2*pairsLeft - seen

	// pick first card, chance to match from memory
	probMatchFromMemory := float64(seen) / float64(remaining)
	if seen > 0 {
		expectedTurns += probMatchFromMemory * (1 + memoHelper(State{pairsLeft - 1, seen - 1}, memo))
	}
	remaining--

	// if no match from memory, pick second card, 3 possible outcomes
	//   lucky match -> 1 less pair to match
	//   repeat card -> 1 less pair to match but we waste a turn
	//   new card    -> same # of pairs, but 2 more cards seen
	probLuckyMatch := (1 - probMatchFromMemory) * float64(1) / float64(remaining)
	expectedTurns += probLuckyMatch * (1 + memoHelper(State{pairsLeft - 1, seen}, memo))

	probRepeat := (1 - probMatchFromMemory) * float64(seen) / float64(remaining)
	if seen > 0 {
		expectedTurns += probRepeat * (2 + memoHelper(State{pairsLeft - 1, seen}, memo))
	}

	probNew := (1 - probMatchFromMemory) * float64(remaining-seen-1) / float64(remaining)
	if remaining-seen-1 > 0 {
		expectedTurns += probNew * (1 + memoHelper(State{pairsLeft, seen + 2}, memo))
	}

	memo[hash] = expectedTurns
	return expectedTurns
}

func DynamicProgramming(pairs int) (expectedTurns float64) {
	dp := make(map[string]float64)
	for pairsLeft := 1; pairsLeft <= pairs; pairsLeft++ {
		for seen := pairsLeft; seen >= 0; seen-- {
			s := State{pairsLeft, seen}
			hash := s.Hash()

			// base cases
			if pairsLeft == 1 || pairsLeft == seen {
				dp[hash] = float64(pairsLeft)
				continue
			}

			remaining := 2*pairsLeft - seen

			// pick first card, chance to match from memory
			probMatchFromMemory := float64(seen) / float64(remaining)
			dp[hash] += probMatchFromMemory * (1 + dp[State{pairsLeft - 1, seen - 1}.Hash()])
			remaining--

			// if no match from memory, pick second card, 3 possible outcomes
			//   lucky match -> 1 less pair to match
			//   repeat card -> 1 less pair to match but we waste a turn
			//   new card    -> same # of pairs, but 2 more cards seen
			probLuckyMatch := (1 - probMatchFromMemory) * float64(1) / float64(remaining)
			dp[hash] += probLuckyMatch * (1 + dp[State{pairsLeft - 1, seen}.Hash()])

			probRepeat := (1 - probMatchFromMemory) * float64(seen) / float64(remaining)
			dp[hash] += probRepeat * (2 + dp[State{pairsLeft - 1, seen}.Hash()])

			probNew := (1 - probMatchFromMemory) * float64(remaining-seen-1) / float64(remaining)
			dp[hash] += probNew * (1 + dp[State{pairsLeft, seen + 2}.Hash()])
		}
	}
	return dp[State{pairs, 0}.Hash()]
}

package deck

import (
	"math/rand"
	"slices"
	"time"
)

const (
	invalidIcon = -1
)

type Card int

func (c Card) Icon() int {
	return int(c) / 2
}

type Deck []Card

func New(pairs int) Deck {
	d := make(Deck, 2*pairs)

	for i := range d {
		d[i] = Card(i)
	}

	return d
}

// Fisher-Yates Shuffle
func (d Deck) Shuffle() {
	src := rand.NewSource(time.Now().UnixNano())
	r := rand.New(src)

	for idx := len(d) - 1; idx > 0; idx-- {
		randIdx := r.Intn(idx + 1)
		d[idx], d[randIdx] = d[randIdx], d[idx]
	}
}

func (d Deck) NextPermutation() (ok bool) {
	n := len(d)

	pivot := -1
	for i := n - 2; i >= 0; i-- {
		if d[i] < d[i+1] {
			pivot = i
			break
		}
	}

	// last permutation
	if pivot == -1 {
		return false
	}

	for i := n - 1; i > pivot; i-- {
		if d[i] > d[pivot] {
			d[i], d[pivot] = d[pivot], d[i]
			break
		}
	}

	subslice := d[pivot+1:]
	slices.Reverse(subslice)
	return true
}

func (d Deck) PlayGame() (turnsTaken int) {
	n := len(d)

	firstPick := true
	lastIcon := invalidIcon
	seenIconSet := make(map[int]bool)
	for i := range n {
		cardIcon := d[i].Icon()
		if !seenIconSet[cardIcon] {
			seenIconSet[cardIcon] = true
			if !firstPick {
				turnsTaken++ // no match this turn
			}
		} else if firstPick { // pick match from memory
			turnsTaken++
			firstPick = false
		} else if lastIcon == cardIcon { // lucky match
			turnsTaken++
		} else { // use next turn to match from memory
			turnsTaken += 2
		}

		if firstPick {
			lastIcon = cardIcon
		} else {
			lastIcon = invalidIcon
		}
		firstPick = !firstPick
	}

	return turnsTaken
}

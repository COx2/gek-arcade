package rules

import (
    "math/bits"
    "math/rand/v2"
)

// Level is the strength of the computer.
type Level int

const (
    Easy Level = iota
    Normal
    Hard
    Levels = 3
)

// Choose returns the square the computer plays. There has to be a move. If rest isn't nil, it's called again and again
// while the computer thinks, so that other things can go on.
func Choose(s State, level Level, rnd *rand.Rand, rest func()) int {
    mine, theirs := s.Board[s.Turn], s.Board[s.Turn.Other()]
    options := squares(moves(mine, theirs))
    rnd.Shuffle(len(options), func(i, j int) { options[i], options[j] = options[j], options[i] })
    if level == Easy && rnd.IntN(3) == 0 {
        return options[0]
    }
    depth := [Levels]int{0, 2, 7}[level]
    // Near the end, the hard computer looks at every possible game
    if empty := 64 - bits.OnesCount64(mine|theirs); level == Hard && empty <= 13 {
        depth = empty + 2 // passes need a step, too
    }
    t := thinker{rest: rest}
    best, alpha := options[0], -limit
    for _, square := range options {
        turned := flips(mine, theirs, square)
        if v := -t.search(theirs&^turned, mine|turned|1<<square, depth, -limit, -alpha, false); v > alpha {
            best, alpha = square, v
        }
    }
    return best
}

func squares(set uint64) (list []int) {
    for ; set != 0; set &= set - 1 {
        list = append(list, bits.TrailingZeros64(set))
    }
    return list
}

const (
    limit = 1 << 30
    win   = 1 << 20 // the value of a finished game, plus the difference in discs
)

// thinker looks at positions, and takes a rest after every few hundred.
type thinker struct {
    seen int
    rest func()
}

// search returns how good the position is for the owner of mine, who is to move (negamax with alpha-beta cuts).
func (t *thinker) search(mine, theirs uint64, depth, alpha, beta int, passed bool) int {
    if t.seen++; t.rest != nil && t.seen%256 == 0 {
        t.rest()
    }
    options := moves(mine, theirs)
    if options == 0 {
        if passed || moves(theirs, mine) == 0 {
            d := bits.OnesCount64(mine) - bits.OnesCount64(theirs)
            switch {
            case d > 0:
                return win + d
            case d < 0:
                return -win + d
            }
            return 0
        }
        return -t.search(theirs, mine, depth, -beta, -alpha, true)
    }
    if depth <= 0 {
        return value(mine, theirs, options)
    }
    // Corners first, because good moves early cut off more of the rest
    for _, set := range [2]uint64{options & corners, options &^ corners} {
        for ; set != 0; set &= set - 1 {
            square := bits.TrailingZeros64(set)
            turned := flips(mine, theirs, square)
            alpha = max(alpha, -t.search(theirs&^turned, mine|turned|1<<square, depth-1, -beta, -alpha, false))
            if alpha >= beta {
                return alpha
            }
        }
    }
    return alpha
}

const corners = 1 | 1<<7 | 1<<56 | 1<<63

// zones are groups of squares with the same worth.
var zones = []struct {
    squares uint64
    worth   int
}{
    {corners, 120},
    {1<<9 | 1<<14 | 1<<49 | 1<<54, -45}, // diagonally next to a corner
    {1<<1 | 1<<6 | 1<<8 | 1<<15 | 1<<48 | 1<<55 | 1<<57 | 1<<62, -18}, // next to a corner on the edge
    {0x3c | 0x3c<<56 | 0x0000818181810000, 6},                         // the rest of the edge
    {0x00003c3c3c3c0000 &^ (1<<27 | 1<<28 | 1<<35 | 1<<36), 1},        // the middle
}

// value guesses how good a position is: the squares taken, and how free each side is to move.
func value(mine, theirs, options uint64) int {
    v := 7 * (bits.OnesCount64(options) - bits.OnesCount64(moves(theirs, mine)))
    for _, z := range zones {
        v += z.worth * (bits.OnesCount64(mine&z.squares) - bits.OnesCount64(theirs&z.squares))
    }
    return v
}

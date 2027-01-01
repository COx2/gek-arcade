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

// Choose returns the move of the computer. There has to be one.
func Choose(s State, level Level, rnd *rand.Rand) Move {
    at := position{s.Board[s.Turn], s.Board[s.Turn.Other()], s.Charges[s.Turn], s.Charges[s.Turn.Other()]}
    list := squares(moves(at.mine, at.theirs))
    rnd.Shuffle(len(list), func(i, j int) { list[i], list[j] = list[j], list[i] })
    if level == Easy && rnd.IntN(3) == 0 {
        return Move{Square: list[0]}
    }
    var options []Move
    for _, square := range list {
        _, links := chain(at.mine, at.theirs, square, at.charges)
        for n := range links + 1 {
            options = append(options, Move{square, n})
        }
    }
    if level != Hard {
        look := search{left: limit}
        return options[look.best(at, options, [Hard]int{0, 2}[level])]
    }
    // Chains make the number of possible moves very different from turn to turn. So look one move further each time until
    // it has been enough, or until every possible game has been seen
    look := search{left: patience}
    for depth := 2; ; depth++ {
        look.cut = false
        i := look.best(at, options, depth)
        if look.left <= 0 {
            break // this time isn't complete
        }
        // The best one goes first, because the search is faster then
        best := options[i]
        copy(options[1:i+1], options[:i])
        options[0] = best
        if !look.cut {
            break
        }
    }
    return options[0]
}

func squares(set uint64) (list []int) {
    for ; set != 0; set &= set - 1 {
        list = append(list, bits.TrailingZeros64(set))
    }
    return list
}

const (
    limit    = 1 << 30
    win      = 1 << 20 // the value of a finished game, plus the difference in discs
    patience = 400_000 // positions the hard computer looks at for a move
    charge   = 50      // the worth of a charge that isn't used yet
)

// position is a State from the view of the side that is to move.
type position struct {
    mine, theirs        uint64
    charges, theirsLeft int
}

func (p position) pass() position { return position{p.theirs, p.mine, p.theirsLeft, p.charges} }

// play returns the position after a move with the first waves of a chain.
func (p position) play(square int, w *waves, links int) position {
    turned := uint64(1) << square
    for _, set := range w[:links+1] {
        turned |= set
    }
    return position{p.theirs &^ turned, p.mine | turned, p.theirsLeft, p.charges - links}
}

// search looks ahead.
type search struct {
    left int  // how many positions it may still look at
    cut  bool // it had to guess the value of a position, because the game wasn't over there
}

// best returns the index of the best move.
func (s *search) best(p position, options []Move, depth int) int {
    best, alpha := 0, -limit
    for i, m := range options {
        w, _ := chain(p.mine, p.theirs, m.Square, m.Links)
        if v := -s.value(p.play(m.Square, &w, m.Links), depth, -limit, -alpha, false); v > alpha {
            best, alpha = i, v
        }
    }
    return best
}

// value returns how good a position is for the side that is to move (negamax with alpha-beta cuts).
func (s *search) value(p position, depth, alpha, beta int, passed bool) int {
    if s.left--; s.left <= 0 {
        return 0
    }
    options := moves(p.mine, p.theirs)
    if options == 0 {
        if passed || moves(p.theirs, p.mine) == 0 {
            d := bits.OnesCount64(p.mine) - bits.OnesCount64(p.theirs)
            switch {
            case d > 0:
                return win + d
            case d < 0:
                return -win + d
            }
            return 0
        }
        return -s.value(p.pass(), depth, -beta, -alpha, true)
    }
    if depth <= 0 {
        s.cut = true
        return guess(p, options)
    }
    // Corners first, because good moves early cut off more of the rest
    for _, set := range [2]uint64{options & corners, options &^ corners} {
        for ; set != 0; set &= set - 1 {
            square := bits.TrailingZeros64(set)
            w, most := chain(p.mine, p.theirs, square, p.charges)
            for links := range most + 1 {
                alpha = max(alpha, -s.value(p.play(square, &w, links), depth-1, -beta, -alpha, false))
                if alpha >= beta {
                    return alpha
                }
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

// guess returns how good a position looks: the squares taken, how free each side is to move, and the charges left.
func guess(p position, options uint64) int {
    v := 7*(bits.OnesCount64(options)-bits.OnesCount64(moves(p.theirs, p.mine))) + charge*(p.charges-p.theirsLeft)
    for _, z := range zones {
        v += z.worth * (bits.OnesCount64(p.mine&z.squares) - bits.OnesCount64(p.theirs&z.squares))
    }
    return v
}

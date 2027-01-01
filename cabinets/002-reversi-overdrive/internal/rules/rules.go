// Package rules holds the rules of the game and the computer player. It uses no graphics or sound, so it can be tested
// without a screen.
//
// It's reversi with one more rule, the reversi chain: the discs that were just turned over work like discs that were just
// put down, so they turn over others, too. Each of these links costs a charge, and a side has only a few in a whole game.
// They can go into one long chain or into several short ones.
package rules

import (
    "math/bits"
    "slices"
)

// Charges is how many links of chains each side has in a game. All of them fit into one move.
const Charges = 3

// Side is one of the two players.
type Side int

const (
    Black Side = iota
    White
)

// Other returns the opponent.
func (s Side) Other() Side { return 1 - s }

// Board has one bit for each disc. Bit 0 is the top left square, bit 7 the top right one and bit 63 the bottom right one.
type Board [2]uint64

// State is a position with the side to move.
type State struct {
    Board   Board
    Turn    Side
    Charges [2]int // the links that each side still has
}

// Move is a disc on a square, with the longest chain it may set off. A move takes only the charges for links that turn
// something over.
type Move struct{ Square, Links int }

// Hop is how a disc turns over: because of the disc on the square From.
type Hop struct{ From, To int }

// Start returns the position at the beginning of a game. Black moves first.
func Start() State {
    return State{Board: Board{Black: 1<<28 | 1<<35, White: 1<<27 | 1<<36}, Charges: [2]int{Charges, Charges}}
}

// At returns whose disc is on a square.
func (b Board) At(square int) (side Side, ok bool) {
    switch {
    case b[Black]>>square&1 == 1:
        return Black, true
    case b[White]>>square&1 == 1:
        return White, true
    }
    return 0, false
}

// Count returns the number of discs of a side.
func (b Board) Count(s Side) int { return bits.OnesCount64(b[s]) }

const (
    notLeft  = 0xfefefefefefefefe // every square but the left column
    notRight = 0x7f7f7f7f7f7f7f7f
)

// shift moves all discs one square in one of the 8 directions. Discs that leave the board are gone.
func shift(x uint64, direction int) uint64 {
    switch direction {
    case 0:
        return x << 1 & notLeft
    case 1:
        return x >> 1 & notRight
    case 2:
        return x << 8
    case 3:
        return x >> 8
    case 4:
        return x << 9 & notLeft
    case 5:
        return x >> 9 & notRight
    case 6:
        return x << 7 & notRight
    default:
        return x >> 7 & notLeft
    }
}

// moves returns the squares where the owner of mine can play.
func moves(mine, theirs uint64) uint64 {
    var found uint64
    empty := ^(mine | theirs)
    for d := range 8 {
        line := shift(mine, d) & theirs
        for range 5 {
            line |= shift(line, d) & theirs
        }
        found |= shift(line, d) & empty
    }
    return found
}

// flips returns the discs that turn over when the owner of mine plays on the square.
func flips(mine, theirs uint64, square int) uint64 {
    var all uint64
    for d := range 8 {
        var line uint64
        x := shift(1<<square, d)
        for x&theirs != 0 {
            line |= x
            x = shift(x, d)
        }
        if x&mine != 0 {
            all |= line
        }
    }
    return all
}

// waves are the discs that turn over: first those of an ordinary move, and then those of each link.
type waves [1 + Charges]uint64

// chain returns the waves of a move with at most this many links, and how many of the links turn something over. All discs
// of a wave work at the same time, so their order doesn't matter.
func chain(mine, theirs uint64, square, most int) (w waves, links int) {
    w[0] = flips(mine, theirs, square)
    mine |= 1 << square
    for links < most {
        mine, theirs = mine|w[links], theirs&^w[links]
        var next uint64
        for set := w[links]; set != 0; set &= set - 1 {
            next |= flips(mine, theirs, bits.TrailingZeros64(set))
        }
        if next == 0 {
            break
        }
        links++
        w[links] = next
    }
    return w, links
}

// Moves returns the squares where the side to move can play, one bit for each. Chains don't change them.
func (s State) Moves() uint64 { return moves(s.Board[s.Turn], s.Board[s.Turn.Other()]) }

// Over reports whether nobody can move anymore.
func (s State) Over() bool { return s.Moves() == 0 && s.Pass().Moves() == 0 }

// Hops returns how the discs turn over when the side to move plays: first those of an ordinary move, and then those of
// each link. In each of these waves, the shortest hops come first.
func (s State) Hops(m Move) [][]Hop {
    mine, theirs := s.Board[s.Turn], s.Board[s.Turn.Other()]
    w, links := chain(mine, theirs, m.Square, min(m.Links, s.Charges[s.Turn]))
    list := make([][]Hop, links+1)
    mine |= 1 << m.Square
    from := []int{m.Square}
    for i := range list {
        nearest := map[int]Hop{} // for each disc that turns over
        for _, f := range from {
            for _, to := range squares(flips(mine, theirs, f)) {
                h := Hop{f, to}
                if was, ok := nearest[to]; !ok || h.length() < was.length() {
                    nearest[to] = h
                }
            }
        }
        from = squares(w[i])
        for _, to := range from {
            list[i] = append(list[i], nearest[to])
        }
        slices.SortStableFunc(list[i], func(a, b Hop) int { return a.length() - b.length() })
        mine, theirs = mine|w[i], theirs&^w[i]
    }
    return list
}

// length returns how many squares a hop goes.
func (h Hop) length() int {
    x, y := h.To%8-h.From%8, h.To/8-h.From/8
    return max(x, -x, y, -y)
}

// Play puts a disc on a square that Moves allows, sets off its chain, and hands the turn to the opponent.
func (s State) Play(m Move) State {
    w, links := chain(s.Board[s.Turn], s.Board[s.Turn.Other()], m.Square, min(m.Links, s.Charges[s.Turn]))
    turned := w[0] | w[1] | w[2] | w[3]
    s.Board[s.Turn] |= turned | 1<<m.Square
    s.Board[s.Turn.Other()] &^= turned
    s.Charges[s.Turn] -= links
    return s.Pass()
}

// Pass only hands the turn to the opponent.
func (s State) Pass() State {
    s.Turn = s.Turn.Other()
    return s
}

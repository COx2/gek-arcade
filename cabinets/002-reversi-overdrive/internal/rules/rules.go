// Package rules holds the rules of reversi and the computer player. It uses no graphics or sound, so it can be tested
// without a screen.
package rules

import "math/bits"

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
    Board Board
    Turn  Side
}

// Start returns the position at the beginning of a game. Black moves first.
func Start() State {
    return State{Board: Board{Black: 1<<28 | 1<<35, White: 1<<27 | 1<<36}}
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

// Moves returns the squares where the side to move can play, one bit for each.
func (s State) Moves() uint64 { return moves(s.Board[s.Turn], s.Board[s.Turn.Other()]) }

// Over reports whether nobody can move anymore.
func (s State) Over() bool {
    return s.Moves() == 0 && State{s.Board, s.Turn.Other()}.Moves() == 0
}

// Flips returns the discs that turn over when the side to move plays on the square.
func (s State) Flips(square int) uint64 {
    return flips(s.Board[s.Turn], s.Board[s.Turn.Other()], square)
}

// Play puts a disc on a square that Moves allows, and hands the turn to the opponent.
func (s State) Play(square int) State {
    turned := s.Flips(square)
    s.Board[s.Turn] |= turned | 1<<square
    s.Board[s.Turn.Other()] &^= turned
    return s.Pass()
}

// Pass only hands the turn to the opponent.
func (s State) Pass() State {
    s.Turn = s.Turn.Other()
    return s
}

package rules

import (
    "fmt"
    "math/bits"
    "math/rand/v2"
    "reflect"
    "strings"
    "sync/atomic"
    "testing"
)

// perft counts the games of a length, with a pass as one move.
func perft(s State, depth int) int {
    if depth == 0 {
        return 1
    }
    set := s.Moves()
    if set == 0 {
        if s.Over() {
            return 1
        }
        return perft(s.Pass(), depth-1)
    }
    n := 0
    for _, square := range squares(set) {
        n += perft(s.Play(Move{Square: square}), depth-1)
    }
    return n
}

// The numbers of possible games are well known, so they check moves and flips in all directions
func TestNumberOfGames(t *testing.T) {
    for i, want := range []int{1, 4, 12, 56, 244, 1396, 8200, 55092} {
        if got := perft(Start(), i); got != want {
            t.Errorf("%d moves: %d games, not %d", i, got, want)
        }
    }
}

// draw makes a position from 8 lines of text. X is black, which moves next, and O is white.
func draw(lines ...string) State {
    s := Start()
    s.Board = Board{}
    for i, c := range strings.Join(lines, "") {
        switch c {
        case 'X':
            s.Board[Black] |= 1 << i
        case 'O':
            s.Board[White] |= 1 << i
        }
    }
    return s
}

// A disc on the top left square turns over the one next to it, and that one turns over the one below
func TestChain(t *testing.T) {
    s := draw(
        ".OX.....",
        ".O......",
        ".XOOX...",
        "..O.....",
        "..X.....",
        "........",
        "........",
        ".......O",
    )
    s.Board[White] |= 1 << 10 // on the diagonal from 1 to 19, which has no black disc at its end
    hops := [][]Hop{{{0, 1}}, {{1, 9}}}
    for links, want := range map[int][][]Hop{0: hops[:1], 1: hops, 3: hops} {
        if got := s.Hops(Move{0, links}); !reflect.DeepEqual(got, want) {
            t.Errorf("%d links: %v, not %v", links, got, want)
        }
    }
    if s.Play(Move{0, 3}).Charges != [2]int{2, 3} {
        t.Error("links that turn nothing over have to be free")
    }
}

// Whatever the moves are, the charges are never overdrawn, and the hops say the same as the board
func TestChainsInRandomGames(t *testing.T) {
    rnd := rand.New(rand.NewPCG(5, 5))
    longest := 0
    for range 500 {
        s := Start()
        for !s.Over() {
            set := squares(s.Moves())
            if len(set) == 0 {
                s = s.Pass()
                continue
            }
            m := Move{set[rnd.IntN(len(set))], rnd.IntN(Charges + 2)}
            hops, next := s.Hops(m), s.Play(m)
            links := len(hops) - 1
            longest = max(longest, links)
            if links > m.Links || next.Charges[s.Turn] != s.Charges[s.Turn]-links || next.Charges[s.Turn] < 0 {
                t.Fatalf("%v with %d charges took %d links, and %d are left", m, s.Charges[s.Turn], links, next.Charges[s.Turn])
            }
            board, from := s.Board, uint64(1)<<m.Square
            board[s.Turn] |= from
            for _, wave := range hops {
                var turned uint64
                for _, h := range wave {
                    if from>>h.From&1 == 0 || board[s.Turn.Other()]>>h.To&1 == 0 || turned>>h.To&1 == 1 {
                        t.Fatalf("%v: wrong hop %v in %v", m, h, hops)
                    }
                    turned |= 1 << h.To
                }
                if turned == 0 {
                    t.Fatalf("%v: an empty wave in %v", m, hops)
                }
                board[s.Turn] |= turned
                board[s.Turn.Other()] &^= turned
                from = turned
            }
            if board != next.Board {
                t.Fatalf("%v: the hops lead to another board", m)
            }
            s = next
        }
    }
    if longest != Charges {
        t.Errorf("the longest chain had %d links", longest)
    }
}

func play(t *testing.T, black, white Level, seed uint64) State {
    rnd := rand.New(rand.NewPCG(seed, 1))
    s := Start()
    for !s.Over() {
        set := s.Moves()
        if set == 0 {
            s = s.Pass()
            continue
        }
        m := Choose(s, [2]Level{black, white}[s.Turn], rnd)
        if set>>m.Square&1 == 0 {
            t.Fatalf("the computer chose %v, which isn't allowed", m)
        }
        if spent := s.Charges[s.Turn] - s.Play(m).Charges[s.Turn]; spent != m.Links {
            t.Fatalf("the computer chose %v, but only %d links turn something over", m, spent)
        }
        before := bits.OnesCount64(s.Board[0] | s.Board[1])
        s = s.Play(m)
        if s.Board[0]&s.Board[1] != 0 || bits.OnesCount64(s.Board[0]|s.Board[1]) != before+1 {
            t.Fatal("the board is broken")
        }
    }
    return s
}

func TestHigherLevelsAreStronger(t *testing.T) {
    for _, pair := range [][2]Level{{Normal, Easy}, {Hard, Normal}} {
        t.Run(fmt.Sprint(pair), func(t *testing.T) {
            const games = 10
            var wins atomic.Int32
            t.Cleanup(func() { // after all games
                if wins.Load() < 7 {
                    t.Errorf("level %d won only %d of %d games against level %d", pair[0], wins.Load(), games, pair[1])
                }
            })
            for i := range games {
                t.Run(fmt.Sprint(i), func(t *testing.T) {
                    t.Parallel()
                    strong := Side(i % 2)
                    levels := [2]Level{pair[1], pair[1]}
                    levels[strong] = pair[0]
                    s := play(t, levels[0], levels[1], uint64(i))
                    if s.Board.Count(strong) > s.Board.Count(strong.Other()) {
                        wins.Add(1)
                    }
                })
            }
        })
    }
}

func BenchmarkHard(b *testing.B) {
    rnd := rand.New(rand.NewPCG(1, 1))
    for b.Loop() {
        s := Start()
        for !s.Over() {
            if s.Moves() == 0 {
                s = s.Pass()
            } else if s.Turn == Black {
                s = s.Play(Choose(s, Hard, rnd))
            } else {
                s = s.Play(Choose(s, Easy, rnd))
            }
        }
    }
}

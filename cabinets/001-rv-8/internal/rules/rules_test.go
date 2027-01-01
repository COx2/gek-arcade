package rules

import (
    "math/bits"
    "math/rand/v2"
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
        n += perft(s.Play(square), depth-1)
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

func play(t *testing.T, black, white Level, seed uint64) State {
    rnd := rand.New(rand.NewPCG(seed, 1))
    s := Start()
    for !s.Over() {
        set := s.Moves()
        if set == 0 {
            s = s.Pass()
            continue
        }
        square := Choose(s, [2]Level{black, white}[s.Turn], rnd, nil)
        if set>>square&1 == 0 {
            t.Fatalf("the computer chose %d, which isn't allowed", square)
        }
        before := bits.OnesCount64(s.Board[0] | s.Board[1])
        s = s.Play(square)
        if s.Board[0]&s.Board[1] != 0 || bits.OnesCount64(s.Board[0]|s.Board[1]) != before+1 {
            t.Fatal("the board is broken")
        }
    }
    return s
}

func TestHigherLevelsAreStronger(t *testing.T) {
    for _, pair := range [][2]Level{{Normal, Easy}, {Hard, Normal}} {
        wins := 0
        const games = 10
        for i := range games {
            strong := Side(i % 2)
            levels := [2]Level{pair[1], pair[1]}
            levels[strong] = pair[0]
            s := play(t, levels[0], levels[1], uint64(i))
            if s.Board.Count(strong) > s.Board.Count(strong.Other()) {
                wins++
            }
        }
        if wins < 7 {
            t.Errorf("level %d won only %d of %d games against level %d", pair[0], wins, games, pair[1])
        }
    }
}

func TestRestsChangeNothing(t *testing.T) {
    rests := 0
    s := Start()
    for range 12 {
        want := Choose(s, Hard, rand.New(rand.NewPCG(5, 5)), nil)
        if got := Choose(s, Hard, rand.New(rand.NewPCG(5, 5)), func() { rests++ }); got != want {
            t.Fatalf("square %d, not %d", got, want)
        }
        s = s.Play(want)
    }
    if rests == 0 {
        t.Error("it never took a rest")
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
                s = s.Play(Choose(s, Hard, rnd, nil))
            } else {
                s = s.Play(Choose(s, Easy, rnd, nil))
            }
        }
    }
}

package main

// menu is the state of the launcher. It uses neither drawing nor input, so it can be tested without a screen.
type menu struct {
    scan func() ([]cabinet, error)
    play func(id string) error

    cabinets []cabinet
    selected int
    playing  string // ID of the running game, or empty
    problem  string // the error to show
    done     chan error
}

func newMenu(scan func() ([]cabinet, error), play func(string) error) *menu {
    m := &menu{scan: scan, play: play, done: make(chan error, 1)}
    m.reload()
    return m
}

// reload reads the list again. The selected game stays selected even if the order changes.
func (m *menu) reload() {
    id := ""
    if m.selected < len(m.cabinets) {
        id = m.cabinets[m.selected].ID
    }
    all, err := m.scan()
    if err != nil {
        m.problem = "can't look for games: " + err.Error()
        return
    }
    m.cabinets = all
    m.selected = min(m.selected, max(len(all)-1, 0))
    for i, c := range all {
        if c.ID == id {
            m.selected = i
        }
    }
}

func (m *menu) move(by int) {
    if n := len(m.cabinets); n > 0 && m.playing == "" {
        m.selected = (m.selected + by + n) % n
        m.problem = ""
    }
}

// start starts the selected game. It doesn't wait for the end.
func (m *menu) start() {
    if m.playing != "" || len(m.cabinets) == 0 {
        return
    }
    c := m.cabinets[m.selected]
    m.problem = c.Problem
    if c.Problem != "" {
        return
    }
    m.playing = c.ID
    go func() { m.done <- m.play(c.ID) }()
}

// update checks whether the game has ended. If it failed, the reason goes on the screen.
func (m *menu) update() {
    select {
    case err := <-m.done:
        m.playing = ""
        if err != nil {
            m.problem = err.Error()
        }
        m.reload()
    default:
    }
}

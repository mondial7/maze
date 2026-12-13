package engine

import "fmt"

// Difficulty is a rough rating from how hard the solver had to search.
type Difficulty uint8

const (
	Unsolvable Difficulty = iota
	Easy
	Medium
	Hard
	Expert
)

func (d Difficulty) String() string {
	return [...]string{"unsolvable", "easy", "medium", "hard", "expert"}[d]
}

// analyzeLimit is one more than the most solutions a maze may have, so "too many" shows.
const analyzeLimit = 4

// analyzeBudget keeps analysis quick enough to run on every edit.
const analyzeBudget = 2_000_000

// Report describes a maze for its designer: what the solver found and how the board is used.
type Report struct {
	OpenCells  int        `json:"openCells"`  // every cell that is not a wall
	Solutions  int        `json:"solutions"`  // capped at 4
	Complete   bool       `json:"complete"`   // false when the search ran out of budget
	PathCells  int        `json:"pathCells"`  // cells on the shortest solution found
	Coverage   float64    `json:"coverage"`   // PathCells / OpenCells
	DecoyCells int        `json:"decoyCells"` // open cells on no solution found
	Decisions  int        `json:"decisions"`  // cells on the solution where the player has a choice
	Effort     float64    `json:"effort"`     // search steps per solution cell
	Difficulty Difficulty `json:"difficulty"`
}

// TooMany reports whether the maze has more solutions than the rules allow.
func (r Report) TooMany() bool { return r.Solutions >= analyzeLimit }

// Analyze solves m and measures it.
func Analyze(m *Maze) Report {
	res := Search(m, SearchOptions{Limit: analyzeLimit, MaxNodes: analyzeBudget})
	r := Report{OpenCells: openCells(m), Solutions: len(res.Paths), Complete: res.Complete}
	if r.Solutions == 0 {
		return r
	}
	onPath := map[Pos]bool{}
	shortest := res.Paths[0]
	for _, p := range res.Paths {
		if len(p) < len(shortest) {
			shortest = p
		}
		for _, q := range p {
			onPath[q] = true
		}
	}
	r.PathCells = len(shortest)
	r.Coverage = float64(r.PathCells) / float64(r.OpenCells)
	r.DecoyCells = r.OpenCells - len(onPath)
	r.Decisions = decisions(m, shortest)
	r.Effort = float64(res.Nodes) / float64(r.PathCells)
	r.Difficulty = rate(r.Effort, res.Complete)
	return r
}

func openCells(m *Maze) int {
	n := 0
	for r := range m.Rows() {
		for c := range m.Cols() {
			if m.At(Pos{r, c}) != Wall {
				n++
			}
		}
	}
	return n
}

// decisions replays path and counts the steps where more than one move was open.
func decisions(m *Maze, path []Pos) int {
	g := NewGame(m)
	n := 0
	for _, p := range path[1:] {
		if len(g.Moves()) > 1 {
			n++
		}
		if err := g.Move(p); err != nil {
			break
		}
	}
	return n
}

// rate turns search effort into a rating. Marco's hand-made mazes sit at 6 to 8: hard.
func rate(effort float64, complete bool) Difficulty {
	switch {
	case !complete || effort >= 12:
		return Expert
	case effort >= 5:
		return Hard
	case effort >= 2:
		return Medium
	default:
		return Easy
	}
}

// MarshalText writes the rating as its word, so JSON reads "hard" and not 3.
func (d Difficulty) MarshalText() ([]byte, error) { return []byte(d.String()), nil }

// UnmarshalText reads the rating back from its word.
func (d *Difficulty) UnmarshalText(text []byte) error {
	for i := Unsolvable; i <= Expert; i++ {
		if i.String() == string(text) {
			*d = i
			return nil
		}
	}
	return fmt.Errorf("unknown difficulty %q", text)
}

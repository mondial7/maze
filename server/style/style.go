// Package style sums up how the owner builds mazes, so AI roles can match it.
package style

import "github.com/mondial7/maze/engine"

// Range is the spread of one measure over the owner's mazes.
type Range struct {
	Min float64 `json:"min"`
	Max float64 `json:"max"`
	Avg float64 `json:"avg"`
}

// Profile is the owner's style, measured with the engine.
type Profile struct {
	Mazes      int            `json:"mazes"`
	Rows       Range          `json:"rows"`
	Cols       Range          `json:"cols"`
	Goals      Range          `json:"goals"`
	Coverage   Range          `json:"coverage"`   // share of open cells on the solution
	DecoyShare Range          `json:"decoyShare"` // share of open cells on no solution
	Decisions  Range          `json:"decisions"`
	Difficulty map[string]int `json:"difficulty"` // mazes per rating
}

// Compute measures mazes. Unsolvable mazes count in size and goals only.
func Compute(mazes []*engine.Maze) Profile {
	p := Profile{Mazes: len(mazes), Difficulty: map[string]int{}}
	var rows, cols, goals, cov, decoys, dec acc
	for _, m := range mazes {
		r := engine.Analyze(m)
		rows.add(float64(m.Rows()))
		cols.add(float64(m.Cols()))
		goals.add(float64(m.Goals()))
		p.Difficulty[r.Difficulty.String()]++
		if r.Solutions == 0 {
			continue
		}
		cov.add(r.Coverage)
		decoys.add(float64(r.DecoyCells) / float64(r.OpenCells))
		dec.add(float64(r.Decisions))
	}
	p.Rows, p.Cols, p.Goals = rows.rng(), cols.rng(), goals.rng()
	p.Coverage, p.DecoyShare, p.Decisions = cov.rng(), decoys.rng(), dec.rng()
	return p
}

type acc struct {
	n             int
	min, max, sum float64
}

func (a *acc) add(v float64) {
	if a.n == 0 || v < a.min {
		a.min = v
	}
	if a.n == 0 || v > a.max {
		a.max = v
	}
	a.n++
	a.sum += v
}

func (a acc) rng() Range {
	if a.n == 0 {
		return Range{}
	}
	return Range{Min: a.min, Max: a.max, Avg: a.sum / float64(a.n)}
}

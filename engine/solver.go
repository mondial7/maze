package engine

// SearchOptions bounds a solver run.
type SearchOptions struct {
	Limit    int // stop after this many solutions
	MaxNodes int // stop after visiting this many cells; 0 means no budget
}

// SearchResult is what a solver run found.
type SearchResult struct {
	Paths    [][]Pos // winning paths, start and finish included
	Nodes    int     // cells visited by the search
	Complete bool    // false when the node budget ran out before the search ended
}

// Solve returns up to limit winning paths, each from the start to the finish inclusive.
// Mazes allow one to three solutions, so callers ask for four to tell "too many" apart.
func Solve(m *Maze, limit int) [][]Pos {
	return Search(m, SearchOptions{Limit: limit}).Paths
}

// Search runs the solver within the given bounds.
func Search(m *Maze, opts SearchOptions) SearchResult {
	s := solver{m: m, opts: opts, visited: map[Pos]bool{m.Start(): true}}
	s.walk(m.Start(), m.Goals(), []Pos{m.Start()})
	return SearchResult{Paths: s.found, Nodes: s.nodes, Complete: !s.outOfBudget}
}

type solver struct {
	m           *Maze
	opts        SearchOptions
	visited     map[Pos]bool
	found       [][]Pos
	nodes       int
	outOfBudget bool
}

func (s *solver) done() bool {
	return len(s.found) >= s.opts.Limit || s.outOfBudget
}

func (s *solver) walk(p Pos, goalsLeft int, path []Pos) {
	if s.opts.MaxNodes > 0 && s.nodes >= s.opts.MaxNodes {
		s.outOfBudget = true
		return
	}
	s.nodes++
	if !s.stillReachable(p, goalsLeft) {
		return
	}
	for _, q := range s.m.Neighbours(p) {
		if s.done() {
			return
		}
		cell := s.m.At(q)
		if cell == Wall || s.visited[q] {
			continue
		}
		next := append(path, q)
		if cell == Finish {
			if goalsLeft == 0 {
				s.found = append(s.found, append([]Pos(nil), next...))
			}
			continue
		}
		left := goalsLeft
		if cell == Goal {
			left--
		}
		s.visited[q] = true
		s.walk(q, left, next)
		s.visited[q] = false
	}
}

// stillReachable reports whether the finish and every goal left can still be reached from p.
// The finish ends the walk, so it is a destination and never a way through.
func (s *solver) stillReachable(p Pos, goalsLeft int) bool {
	seen := map[Pos]bool{p: true}
	queue := []Pos{p}
	goals, finish := 0, false
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, q := range s.m.Neighbours(cur) {
			if seen[q] || s.visited[q] {
				continue
			}
			switch s.m.At(q) {
			case Wall:
				continue
			case Finish:
				finish = true
				seen[q] = true
				continue
			case Goal:
				goals++
			}
			seen[q] = true
			queue = append(queue, q)
		}
	}
	return finish && goals == goalsLeft
}

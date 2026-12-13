package engine

// Solve returns up to limit winning paths, each from the start to the finish inclusive.
// Mazes allow one to three solutions, so callers ask for four to tell "too many" apart.
func Solve(m *Maze, limit int) [][]Pos {
	s := solver{m: m, limit: limit, visited: map[Pos]bool{m.Start(): true}}
	s.walk(m.Start(), m.Goals(), []Pos{m.Start()})
	return s.found
}

type solver struct {
	m       *Maze
	limit   int
	visited map[Pos]bool
	found   [][]Pos
}

func (s *solver) walk(p Pos, goalsLeft int, path []Pos) {
	for _, q := range s.m.Neighbours(p) {
		if len(s.found) >= s.limit {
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

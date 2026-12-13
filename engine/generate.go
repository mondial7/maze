package engine

import (
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
)

// ErrBadParams means a generation request can never be met.
var ErrBadParams = errors.New("bad generation parameters")

// ErrNoMaze means no maze met the request within the attempts allowed.
var ErrNoMaze = errors.New("no maze met the request")

// MaxSolutions is the most solutions a maze may have.
const MaxSolutions = 3

// generateAttempts bounds how many candidates Generate tries before giving up.
const generateAttempts = 60

// Params is a generation request.
type Params struct {
	Name         string       `json:"name"`
	Rows         int          `json:"rows"`
	Cols         int          `json:"cols"`
	Goals        int          `json:"goals"`
	MinSolutions int          `json:"minSolutions"`
	MaxSolutions int          `json:"maxSolutions"`
	Length       float64      `json:"length"` // 0..1: how far along the longest route the finish sits
	Decoys       float64      `json:"decoys"` // 0..1: share of dead-end side branches kept
	Locked       map[Pos]Cell `json:"-"`      // cells the designer fixed; they are kept as they are
	Seed         uint64       `json:"seed"`
}

// Validate reports whether the request can ever be met, wrapping ErrBadParams when not.
func (p Params) Validate() error {
	switch {
	case p.Rows < 5 || p.Cols < 5:
		return fmt.Errorf("%dx%d is below 5x5: %w", p.Rows, p.Cols, ErrBadParams)
	case p.MinSolutions < 1 || p.MaxSolutions > MaxSolutions || p.MinSolutions > p.MaxSolutions:
		return fmt.Errorf("solutions %d to %d, want within 1 to %d: %w", p.MinSolutions, p.MaxSolutions, MaxSolutions, ErrBadParams)
	case p.Goals < 0:
		return fmt.Errorf("%d goals: %w", p.Goals, ErrBadParams)
	case p.Length < 0 || p.Length > 1 || p.Decoys < 0 || p.Decoys > 1:
		return fmt.Errorf("length %.2f and decoys %.2f must be within 0 to 1: %w", p.Length, p.Decoys, ErrBadParams)
	}
	return nil
}

// Generate builds a maze solution first: it carves a tree of corridors, so the route from start to
// finish is the only one, puts the goals on that route, trims the dead-end side branches to the
// decoys asked for, and opens loops when more than one solution is wanted. The solver checks
// every candidate; the same Params always give the same maze.
func Generate(p Params) (*Maze, error) {
	if err := p.Validate(); err != nil {
		return nil, err
	}
	if p.Name == "" {
		p.Name = "Generated"
	}
	rng := rand.New(rand.NewPCG(p.Seed, 0x9e3779b97f4a7c15))
	for range generateAttempts {
		if m := (&builder{p: p, rng: rng}).build(); m != nil {
			return m, nil
		}
	}
	return nil, ErrNoMaze
}

type builder struct {
	p    Params
	rng  *rand.Rand
	grid [][]Cell
}

func (b *builder) build() *Maze {
	b.grid = make([][]Cell, b.p.Rows)
	for r := range b.grid {
		b.grid[r] = make([]Cell, b.p.Cols)
		for c := range b.grid[r] {
			b.grid[r][c] = Wall
		}
	}
	root, ok := b.pick(b.latticeEdge())
	if !ok {
		return nil
	}
	b.carve(root)
	path := b.routeFrom(root)
	if len(path) < 2 {
		return nil
	}
	b.trimDecoys(path)
	path = b.placeDoors(path)
	if !b.placeGoals(path) {
		return nil
	}
	b.openLoops()
	for pos, cell := range b.p.Locked {
		if b.inside(pos) {
			b.grid[pos.Row][pos.Col] = cell
		}
	}
	m, err := NewMaze(b.p.Name, b.grid)
	if err != nil {
		return nil
	}
	if n := b.solutions(m); n < b.p.MinSolutions || n > b.p.MaxSolutions {
		return nil
	}
	return m
}

// The lattice is the cells at odd coordinates; corridors join neighbouring lattice cells.
func (b *builder) isLattice(p Pos) bool {
	lr, lc := b.latticeBounds()
	return p.Row%2 == 1 && p.Col%2 == 1 && p.Row <= lr && p.Col <= lc
}

// latticeBounds returns the last lattice row and column, which stay off the outer border.
func (b *builder) latticeBounds() (int, int) {
	lr, lc := b.p.Rows-2, b.p.Cols-2
	if lr%2 == 0 {
		lr--
	}
	if lc%2 == 0 {
		lc--
	}
	return lr, lc
}

func (b *builder) onLatticeEdge(p Pos) bool {
	lr, lc := b.latticeBounds()
	return b.isLattice(p) && (p.Row == 1 || p.Col == 1 || p.Row == lr || p.Col == lc)
}

func (b *builder) latticeEdge() []Pos {
	var out []Pos
	lr, lc := b.latticeBounds()
	for r := 1; r <= lr; r += 2 {
		for c := 1; c <= lc; c += 2 {
			p := Pos{r, c}
			if b.onLatticeEdge(p) && !b.locked(p, Wall) {
				out = append(out, p)
			}
		}
	}
	return out
}

func (b *builder) inside(p Pos) bool {
	return p.Row >= 0 && p.Row < b.p.Rows && p.Col >= 0 && p.Col < b.p.Cols
}

func (b *builder) locked(p Pos, cell Cell) bool {
	c, ok := b.p.Locked[p]
	return ok && c == cell
}

func (b *builder) open(p Pos) bool { return b.inside(p) && b.grid[p.Row][p.Col] != Wall }

func (b *builder) set(p Pos, c Cell) { b.grid[p.Row][p.Col] = c }

func (b *builder) pick(ps []Pos) (Pos, bool) {
	if len(ps) == 0 {
		return Pos{}, false
	}
	return ps[b.rng.IntN(len(ps))], true
}

var steps = [4]Pos{{-1, 0}, {0, 1}, {1, 0}, {0, -1}}

// carve grows a random spanning tree over the lattice from root (a recursive backtracker).
func (b *builder) carve(root Pos) {
	b.set(root, Path)
	stack := []Pos{root}
	for len(stack) > 0 {
		cur := stack[len(stack)-1]
		var next []Pos
		for _, d := range steps {
			n := Pos{cur.Row + 2*d.Row, cur.Col + 2*d.Col}
			link := Pos{cur.Row + d.Row, cur.Col + d.Col}
			if b.isLattice(n) && !b.open(n) && !b.locked(n, Wall) && !b.locked(link, Wall) {
				next = append(next, n)
			}
		}
		n, ok := b.pick(next)
		if !ok {
			stack = stack[:len(stack)-1]
			continue
		}
		b.set(Pos{(cur.Row + n.Row) / 2, (cur.Col + n.Col) / 2}, Path)
		b.set(n, Path)
		stack = append(stack, n)
	}
}

// routeFrom picks the end of the route by Length and returns the tree path from root to it.
func (b *builder) routeFrom(root Pos) []Pos {
	dist, parent := map[Pos]int{root: 0}, map[Pos]Pos{}
	queue := []Pos{root}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, d := range steps {
			n := Pos{cur.Row + d.Row, cur.Col + d.Col}
			if _, seen := dist[n]; seen || !b.open(n) {
				continue
			}
			dist[n], parent[n] = dist[cur]+1, cur
			queue = append(queue, n)
		}
	}
	far := 0
	for p, d := range dist {
		if b.isLattice(p) && d > far {
			far = d
		}
	}
	target := int(math.Round(b.p.Length * float64(far)))
	var ends []Pos
	best := math.MaxInt
	for r := 1; r < b.p.Rows; r += 2 {
		for c := 1; c < b.p.Cols; c += 2 {
			p := Pos{r, c}
			d, ok := dist[p]
			if !ok || p == root {
				continue
			}
			gap := abs(d - target)
			if gap < best {
				best, ends = gap, nil
			}
			if gap == best {
				ends = append(ends, p)
			}
		}
	}
	end, ok := b.pick(ends)
	if !ok {
		return nil
	}
	path := []Pos{end}
	for path[len(path)-1] != root {
		path = append(path, parent[path[len(path)-1]])
	}
	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}
	return path
}

// trimDecoys walls off dead-end leaves off the route until only the share asked for is left.
func (b *builder) trimDecoys(path []Pos) {
	onPath := map[Pos]bool{}
	for _, p := range path {
		onPath[p] = true
	}
	decoys := 0
	for r := range b.p.Rows {
		for c := range b.p.Cols {
			if p := (Pos{r, c}); b.open(p) && !onPath[p] {
				decoys++
			}
		}
	}
	keep := int(math.Round(b.p.Decoys * float64(decoys)))
	for decoys > keep {
		var leaves []Pos
		for r := range b.p.Rows {
			for c := range b.p.Cols {
				p := Pos{r, c}
				if b.open(p) && !onPath[p] && b.openNeighbours(p) <= 1 {
					leaves = append(leaves, p)
				}
			}
		}
		leaf, ok := b.pick(leaves)
		if !ok {
			return
		}
		b.set(leaf, Wall)
		decoys--
	}
}

func (b *builder) openNeighbours(p Pos) int {
	n := 0
	for _, d := range steps {
		if b.open(Pos{p.Row + d.Row, p.Col + d.Col}) {
			n++
		}
	}
	return n
}

// doors returns the outer-wall cells next to p, leaving out not.
func (b *builder) doors(p Pos, not Pos) []Pos {
	var out []Pos
	for _, d := range steps {
		q := Pos{p.Row + d.Row, p.Col + d.Col}
		onBorder := q.Row == 0 || q.Col == 0 || q.Row == b.p.Rows-1 || q.Col == b.p.Cols-1
		if b.inside(q) && onBorder && q != not && !b.open(q) {
			out = append(out, q)
		}
	}
	return out
}

// placeDoors puts the start in the outer wall by the root, as in the original mazes, and the
// finish in the outer wall too when the route ends by it; otherwise the finish is the route's end.
func (b *builder) placeDoors(path []Pos) []Pos {
	start, _ := b.pick(b.doors(path[0], Pos{-1, -1}))
	b.set(start, Start)
	path = append([]Pos{start}, path...)
	end := path[len(path)-1]
	if finish, ok := b.pick(b.doors(end, start)); ok && b.onLatticeEdge(end) {
		b.set(finish, Finish)
		return append(path, finish)
	}
	b.set(end, Finish)
	return path
}

// placeGoals spreads the goals along the route, one in each equal stretch of it.
func (b *builder) placeGoals(path []Pos) bool {
	inner := path[1 : len(path)-1]
	if len(inner) < b.p.Goals {
		return false
	}
	for i := range b.p.Goals {
		from, to := i*len(inner)/b.p.Goals, (i+1)*len(inner)/b.p.Goals
		b.set(inner[from+b.rng.IntN(to-from)], Goal)
	}
	return true
}

// openLoops knocks through inner walls between two open cells until enough solutions exist.
func (b *builder) openLoops() {
	if b.p.MinSolutions <= 1 {
		return
	}
	var walls []Pos
	for r := 1; r < b.p.Rows-1; r++ {
		for c := 1; c < b.p.Cols-1; c++ {
			p := Pos{r, c}
			if !b.open(p) && !b.locked(p, Wall) && b.openNeighbours(p) >= 2 {
				walls = append(walls, p)
			}
		}
	}
	b.rng.Shuffle(len(walls), func(i, j int) { walls[i], walls[j] = walls[j], walls[i] })
	for _, w := range walls {
		b.set(w, Path)
		m, err := NewMaze(b.p.Name, b.grid)
		if err != nil {
			b.set(w, Wall)
			continue
		}
		n := b.solutions(m)
		if n > b.p.MaxSolutions || n == 0 {
			b.set(w, Wall)
			continue
		}
		if n >= b.p.MinSolutions {
			return
		}
	}
}

// solutions counts solutions up to one past the most allowed; -1 when the search runs out of budget.
func (b *builder) solutions(m *Maze) int {
	res := Search(m, SearchOptions{Limit: b.p.MaxSolutions + 1, MaxNodes: analyzeBudget})
	if !res.Complete && len(res.Paths) <= b.p.MaxSolutions {
		return -1
	}
	return len(res.Paths)
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

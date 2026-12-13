package engine

import (
	"errors"
	"slices"
	"testing"
)

func defaultParams() Params {
	return Params{Rows: 11, Cols: 11, Goals: 3, MinSolutions: 1, MaxSolutions: 1, Length: 0.8, Decoys: 0.5, Seed: 7}
}

func mustGenerate(t *testing.T, p Params) *Maze {
	t.Helper()
	m, err := Generate(p)
	if err != nil {
		t.Fatalf("Generate(%+v): %v", p, err)
	}
	return m
}

func TestGenerate_MeetsTheRequest(t *testing.T) {
	for seed := range uint64(20) {
		p := defaultParams()
		p.Seed = seed
		m := mustGenerate(t, p)
		if m.Rows() != 11 || m.Cols() != 11 {
			t.Fatalf("seed %d: size %dx%d, want 11x11", seed, m.Rows(), m.Cols())
		}
		if m.Goals() != 3 {
			t.Errorf("seed %d: %d goals, want 3", seed, m.Goals())
		}
		if r := Analyze(m); r.Solutions != 1 {
			t.Errorf("seed %d: %d solutions, want 1\n%v", seed, r.Solutions, m.Text())
		}
	}
}

func TestGenerate_IsDeterministicPerSeed(t *testing.T) {
	a := mustGenerate(t, defaultParams())
	b := mustGenerate(t, defaultParams())
	if !slices.Equal(a.Text(), b.Text()) {
		t.Errorf("same seed gave different mazes:\n%v\n%v", a.Text(), b.Text())
	}
	p := defaultParams()
	p.Seed = 8
	if c := mustGenerate(t, p); slices.Equal(a.Text(), c.Text()) {
		t.Errorf("seeds 7 and 8 gave the same maze")
	}
}

func TestGenerate_DecoysControlTheUnusedCells(t *testing.T) {
	p := defaultParams()
	p.Decoys = 0
	if r := Analyze(mustGenerate(t, p)); r.DecoyCells != 0 {
		t.Errorf("Decoys 0: %d decoy cells, want 0", r.DecoyCells)
	}
	p.Decoys = 1
	if r := Analyze(mustGenerate(t, p)); r.DecoyCells == 0 {
		t.Errorf("Decoys 1: no decoy cells")
	}
}

func TestGenerate_LengthControlsHowFarTheFinishIs(t *testing.T) {
	short, long := 0, 0
	for seed := range uint64(10) {
		p := defaultParams()
		p.Seed = seed
		p.Length = 0.2
		short += Analyze(mustGenerate(t, p)).PathCells
		p.Length = 1
		long += Analyze(mustGenerate(t, p)).PathCells
	}
	if long <= short {
		t.Errorf("total path cells: Length 1 gave %d, Length 0.2 gave %d, want longer", long, short)
	}
}

func TestGenerate_CanAllowSeveralSolutions(t *testing.T) {
	for seed := range uint64(10) {
		p := defaultParams()
		p.Seed = seed
		p.MinSolutions, p.MaxSolutions = 2, 3
		r := Analyze(mustGenerate(t, p))
		if r.Solutions < 2 || r.Solutions > 3 {
			t.Errorf("seed %d: %d solutions, want 2 to 3", seed, r.Solutions)
		}
	}
}

func TestGenerate_KeepsLockedCells(t *testing.T) {
	p := defaultParams()
	p.Locked = map[Pos]Cell{{5, 5}: Wall, {1, 1}: Path}
	for seed := range uint64(10) {
		p.Seed = seed
		m := mustGenerate(t, p)
		if m.At(Pos{5, 5}) != Wall || m.At(Pos{1, 1}) == Wall {
			t.Errorf("seed %d: locked cells changed:\n%v", seed, m.Text())
		}
	}
}

func TestGenerate_RejectsImpossibleRequests(t *testing.T) {
	tests := []struct {
		name   string
		change func(*Params)
	}{
		{"too small", func(p *Params) { p.Rows = 4 }},
		{"more than three solutions", func(p *Params) { p.MaxSolutions = 4 }},
		{"no solutions", func(p *Params) { p.MinSolutions = 0 }},
		{"min above max", func(p *Params) { p.MinSolutions, p.MaxSolutions = 3, 2 }},
		{"negative goals", func(p *Params) { p.Goals = -1 }},
		{"length out of range", func(p *Params) { p.Length = 1.5 }},
		{"decoys out of range", func(p *Params) { p.Decoys = -0.1 }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := defaultParams()
			tt.change(&p)
			if _, err := Generate(p); !errors.Is(err, ErrBadParams) {
				t.Errorf("Generate(%+v) error = %v, want ErrBadParams", p, err)
			}
		})
	}
}

func TestParams_Validate(t *testing.T) {
	if err := defaultParams().Validate(); err != nil {
		t.Errorf("Validate(default) = %v, want nil", err)
	}
	p := defaultParams()
	p.MaxSolutions = 9
	if err := p.Validate(); !errors.Is(err, ErrBadParams) {
		t.Errorf("Validate(max 9) = %v, want ErrBadParams", err)
	}
}

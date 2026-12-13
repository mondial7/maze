package engine

import (
	"encoding/json"
	"errors"
	"slices"
	"testing"
)

func TestParseRows_RoundTripsThroughText(t *testing.T) {
	rows := []string{
		"#S###",
		"#.o.#",
		"###F#",
	}
	m, err := ParseRows("text", rows)
	if err != nil {
		t.Fatalf("ParseRows: %v", err)
	}
	if got := m.Text(); !slices.Equal(got, rows) {
		t.Errorf("Text() = %q, want %q", got, rows)
	}
}

func TestParseRows_RejectsUnknownCharacters(t *testing.T) {
	_, err := ParseRows("bad", []string{"S?F"})
	if !errors.Is(err, ErrUnknownCell) {
		t.Errorf("error = %v, want ErrUnknownCell", err)
	}
}

func TestMaze_JSONRoundTrip(t *testing.T) {
	m, err := ParseRows("Spiral", []string{"SoF"})
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if got, want := string(data), `{"v":1,"name":"Spiral","rows":["SoF"]}`; got != want {
		t.Errorf("Marshal = %s, want %s", got, want)
	}
	var back Maze
	if err := json.Unmarshal(data, &back); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if back.Name() != "Spiral" || back.Goals() != 1 || back.Finish() != (Pos{0, 2}) {
		t.Errorf("Unmarshal gave %q goals=%d finish=%v", back.Name(), back.Goals(), back.Finish())
	}
}

func TestMaze_UnmarshalRejectsUnknownVersionsAndBadGrids(t *testing.T) {
	tests := []struct{ name, in string }{
		{"future version", `{"v":2,"name":"x","rows":["SF"]}`},
		{"no start", `{"v":1,"name":"x","rows":["..F"]}`},
		{"not json", `nope`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var m Maze
			if err := json.Unmarshal([]byte(tt.in), &m); err == nil {
				t.Errorf("Unmarshal(%s) = nil error, want one", tt.in)
			}
		})
	}
}

func TestCellFromChar(t *testing.T) {
	for i, ch := range "#.oSF" {
		want := []Cell{Wall, Path, Goal, Start, Finish}[i]
		if got, err := CellFromChar(ch); err != nil || got != want {
			t.Errorf("CellFromChar(%q) = %v, %v, want %v", ch, got, err, want)
		}
	}
	if _, err := CellFromChar('?'); !errors.Is(err, ErrUnknownCell) {
		t.Errorf("CellFromChar('?') error = %v, want ErrUnknownCell", err)
	}
}

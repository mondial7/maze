package engine

import (
	"encoding/json"
	"fmt"
	"strings"
)

// FormatVersion is the version of the maze JSON format.
const FormatVersion = 1

// cellChars is the text form of each cell: one character per cell, one string per row.
const cellChars = ".#oSF"

// ParseRows builds a maze from its text form: # wall, . path, o goal, S start, F finish.
func ParseRows(name string, rows []string) (*Maze, error) {
	grid := make([][]Cell, len(rows))
	for r, row := range rows {
		for c, ch := range row {
			i := strings.IndexRune(cellChars, ch)
			if i < 0 {
				return nil, fmt.Errorf("cell %d,%d = %q: %w", r, c, ch, ErrUnknownCell)
			}
			grid[r] = append(grid[r], Cell(i))
		}
	}
	return NewMaze(name, grid)
}

// Text returns the maze in its text form.
func (m *Maze) Text() []string {
	rows := make([]string, len(m.grid))
	for r, row := range m.grid {
		var b strings.Builder
		for _, cell := range row {
			b.WriteByte(cellChars[cell])
		}
		rows[r] = b.String()
	}
	return rows
}

type mazeJSON struct {
	V    int      `json:"v"`
	Name string   `json:"name"`
	Rows []string `json:"rows"`
}

func (m *Maze) MarshalJSON() ([]byte, error) {
	return json.Marshal(mazeJSON{V: FormatVersion, Name: m.name, Rows: m.Text()})
}

func (m *Maze) UnmarshalJSON(data []byte) error {
	var j mazeJSON
	if err := json.Unmarshal(data, &j); err != nil {
		return err
	}
	if j.V != FormatVersion {
		return fmt.Errorf("maze format v%d, want v%d", j.V, FormatVersion)
	}
	parsed, err := ParseRows(j.Name, j.Rows)
	if err != nil {
		return err
	}
	*m = *parsed
	return nil
}

package engine

import (
	"encoding/json"
	"fmt"
)

// legacyMaze is one entry of the original app's maze list. Firestore stored the matrix as a JSON string.
type legacyMaze struct {
	Name   string          `json:"name"`
	Matrix json.RawMessage `json:"matrix"`
}

// legacyLit maps the original app's "lit" cells, saved by mistake into the data, back to plain ones.
var legacyLit = map[int]Cell{5: Path, 6: Goal, 7: Finish}

// ImportLegacy reads a maze list from the original AngularJS app.
func ImportLegacy(data []byte) ([]*Maze, error) {
	var list []legacyMaze
	if err := json.Unmarshal(data, &list); err != nil {
		return nil, fmt.Errorf("legacy list: %w", err)
	}
	mazes := make([]*Maze, 0, len(list))
	for _, lm := range list {
		matrix, err := legacyMatrix(lm.Matrix)
		if err != nil {
			return nil, fmt.Errorf("legacy maze %q: %w", lm.Name, err)
		}
		m, err := NewMaze(lm.Name, legacyGrid(matrix))
		if err != nil {
			return nil, fmt.Errorf("legacy maze %q: %w", lm.Name, err)
		}
		mazes = append(mazes, m)
	}
	return mazes, nil
}

func legacyMatrix(raw json.RawMessage) ([][]int, error) {
	var matrix [][]int
	if err := json.Unmarshal(raw, &matrix); err == nil {
		return matrix, nil
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return nil, fmt.Errorf("matrix is neither a grid nor a string: %w", err)
	}
	if err := json.Unmarshal([]byte(s), &matrix); err != nil {
		return nil, fmt.Errorf("matrix string: %w", err)
	}
	return matrix, nil
}

func legacyGrid(matrix [][]int) [][]Cell {
	grid := make([][]Cell, len(matrix))
	for r, row := range matrix {
		grid[r] = make([]Cell, len(row))
		for c, v := range row {
			cell, lit := legacyLit[v]
			if !lit {
				cell = Cell(v)
			}
			grid[r][c] = cell
		}
	}
	return grid
}

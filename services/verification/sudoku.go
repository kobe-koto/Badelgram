package verification

import (
	"crypto/hmac"
	"crypto/sha256"
	"fmt"
	"math/bits"
	"math/rand/v2"
)

var levels = []string{"easy", "medium", "hard"}

type puzzle struct {
	Size     int    `json:"size"`
	BoxRows  int    `json:"boxRows"`
	Grid     string `json:"grid"`
	solution string
}

func newPuzzle(secret string, challenge uint64, level string) puzzle {
	size, boxRows, blanks := 4, 2, 8
	switch level {
	case "medium":
		size, boxRows, blanks = 6, 2, 21
	case "hard":
		size, boxRows, blanks = 9, 3, 50
	}
	mac := hmac.New(sha256.New, []byte(secret))
	fmt.Fprintf(mac, "sudoku/%d/%s", challenge, level)
	random := rand.New(rand.NewChaCha8([32]byte(mac.Sum(nil))))
	order := func(span int) []int {
		indices := make([]int, 0, size)
		for _, block := range random.Perm(size / span) {
			for _, offset := range random.Perm(span) {
				indices = append(indices, block*span+offset)
			}
		}
		return indices
	}
	boxCols := size / boxRows
	rows, columns, digits := order(boxRows), order(boxCols), random.Perm(size)
	grid := make([]byte, 0, size*size)
	for _, row := range rows {
		for _, column := range columns {
			index := (row*boxCols + row/boxRows + column) % size
			grid = append(grid, byte('1'+digits[index]))
		}
	}
	result := puzzle{Size: size, BoxRows: boxRows, solution: string(grid)}
	for _, index := range random.Perm(len(grid)) {
		original := grid[index]
		grid[index] = '0'
		if !solvesBySingles(grid, size, boxRows) {
			grid[index] = original
			continue
		}
		blanks--
		if blanks == 0 {
			break
		}
	}
	result.Grid = string(grid)
	return result
}

func solvesBySingles(grid []byte, size, boxRows int) bool {
	var rows, columns, boxes [9]uint16
	box := func(row, column int) int { return row/boxRows*boxRows + column/(size/boxRows) }
	cells := append([]byte(nil), grid...)
	for index, digit := range cells {
		if digit != '0' {
			row, column := index/size, index%size
			mask := uint16(1) << (digit - '1')
			rows[row] |= mask
			columns[column] |= mask
			boxes[box(row, column)] |= mask
		}
	}
	for {
		progress, remaining := false, false
		for index, digit := range cells {
			if digit != '0' {
				continue
			}
			row, column := index/size, index%size
			block := box(row, column)
			choices := uint16(1<<size-1) &^ (rows[row] | columns[column] | boxes[block])
			if bits.OnesCount16(choices) != 1 {
				remaining = true
				continue
			}
			rows[row] |= choices
			columns[column] |= choices
			boxes[block] |= choices
			cells[index] = '1'
			progress = true
		}
		if !progress {
			return !remaining
		}
	}
}

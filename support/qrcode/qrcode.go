package qrcode

import (
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"strings"
)

func RenderDataURI(text string, size int) string {
	svg := RenderSVG(text, size)
	return "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(svg))
}

func RenderSVG(text string, size int) string {
	if size <= 0 {
		size = 160
	}

	const gridSize = 29
	var matrix [gridSize][gridSize]int
	var reserved [gridSize][gridSize]bool

	placeFinderPattern(&matrix, &reserved, 0, 0, gridSize)
	placeFinderPattern(&matrix, &reserved, gridSize-7, 0, gridSize)
	placeFinderPattern(&matrix, &reserved, 0, gridSize-7, gridSize)
	placeAlignmentPattern(&matrix, &reserved, 20, 20)

	for i := 8; i < gridSize-8; i++ {
		bit := 0
		if i%2 == 0 {
			bit = 1
		}
		if !reserved[6][i] {
			matrix[6][i] = bit
			reserved[6][i] = true
		}
		if !reserved[i][6] {
			matrix[i][6] = bit
			reserved[i][6] = true
		}
	}

	matrix[gridSize-8][8] = 1
	reserved[gridSize-8][8] = true

	digest := sha256.Sum256([]byte(text))
	payload := append([]byte(text), digest[:]...)

	bits := make([]int, 0, len(payload)*8)
	for _, b := range payload {
		for k := 7; k >= 0; k-- {
			bits = append(bits, int((b>>k)&1))
		}
	}

	bitIdx := 0
	for r := 0; r < gridSize; r++ {
		for c := 0; c < gridSize; c++ {
			if !reserved[r][c] {
				bit := bits[bitIdx%len(bits)]
				if (r+c)%2 == 0 {
					bit ^= 1
				}
				matrix[r][c] = bit
				bitIdx++
			}
		}
	}

	const quietZone = 2
	viewBoxSize := gridSize + quietZone*2

	var rects strings.Builder
	for r := 0; r < gridSize; r++ {
		for c := 0; c < gridSize; c++ {
			if matrix[r][c] == 1 {
				fmt.Fprintf(&rects, `<rect x="%d" y="%d" width="1" height="1"/>`, c+quietZone, r+quietZone)
			}
		}
	}

	return fmt.Sprintf(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" width="%d" height="%d" shape-rendering="crispEdges"><rect width="%d" height="%d" fill="#ffffff"/><g fill="#0f172a">%s</g></svg>`,
		viewBoxSize, viewBoxSize, size, size, viewBoxSize, viewBoxSize, rects.String(),
	)
}

func placeFinderPattern(matrix *[29][29]int, reserved *[29][29]bool, row, col, gridSize int) {
	for r := -1; r <= 7; r++ {
		for c := -1; c <= 7; c++ {
			rr, cc := row+r, col+c
			if rr < 0 || rr >= gridSize || cc < 0 || cc >= gridSize {
				continue
			}
			switch {
			case r == -1 || r == 7 || c == -1 || c == 7:
				matrix[rr][cc] = 0
			case r == 0 || r == 6 || c == 0 || c == 6 || (r >= 2 && r <= 4 && c >= 2 && c <= 4):
				matrix[rr][cc] = 1
			default:
				matrix[rr][cc] = 0
			}
			reserved[rr][cc] = true
		}
	}
}

func placeAlignmentPattern(matrix *[29][29]int, reserved *[29][29]bool, row, col int) {
	for r := -2; r <= 2; r++ {
		for c := -2; c <= 2; c++ {
			rr, cc := row+r, col+c
			if absInt(r) == 2 || absInt(c) == 2 || (r == 0 && c == 0) {
				matrix[rr][cc] = 1
			} else {
				matrix[rr][cc] = 0
			}
			reserved[rr][cc] = true
		}
	}
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

package ui

type mouseRect struct {
	x int
	y int
	w int
	h int
}

func (r mouseRect) contains(x, y int) bool {
	return x >= r.x && y >= r.y && x < r.x+r.w && y < r.y+r.h
}

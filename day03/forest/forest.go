package forest

import "fmt"

type Point [2]int

type Square struct {
	NW Point
	NE Point
	SW Point
	SE Point
}

func (s *Square) CompleteSquare() {
	size := s.NE[0] - s.NW[0]
	s.SW = s.NW 
	s.SW[1] += size;
	s.SE = s.NE 
	s.SE[1] += size;
}

type Forest struct {
	Width  int
	Height int
	Pos    Point
	Grid   [][]byte
}

func (f Forest) String() {
	fmt.Printf("width: %d\n", f.Width)
	fmt.Printf("height: %d\n", f.Height)
	fmt.Printf("Pos: %d,%d\n", f.Pos[0], f.Pos[1])
}

func (f *Forest) MoveRight() bool {
	if f.Pos[0] == f.Width-1 {
		return false
	}
	f.Pos[0]++
	return true
}

func (f *Forest) MoveDown() bool {
	if f.Pos[1] == f.Height-1 {
		return false
	}
	f.Pos[1]++
	return true
}

func (f *Forest) MoveNext() bool {
	if !f.MoveRight() {
		if !f.MoveDown() {
			return false
		}
		f.Pos[0] = 0
		return true
	}
	return true
}

const tree = 35

func (f Forest) IsTree() bool {
	return f.Grid[f.Pos[0]][f.Pos[1]] == tree
}

func (f Forest) IsTreeAt(p Point) bool {
	x := p[0]
	y := p[1]

	if x >= f.Width {
		return false
	}

	if y >= f.Height {
		return false
	}

	return f.Grid[x][y] == tree
}

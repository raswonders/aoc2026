package forest

import "fmt"

type Point struct {
	X int
	Y int
}

func (p *Point) AddVector(v Vector) {
	p.X += v.X
	p.Y += v.Y
}

type Vector struct {
	X int
	Y int
}

// rotate by 90 deg clockwise
func Rotate(v Vector) Vector {
	return Vector{
		X: -v.Y,
		Y: v.X,
	}
}

func NewVector(start, end Point) Vector {
	return Vector{end.X - start.X, end.Y - start.Y}
}

type Forest struct {
	Width  int
	Height int
	Spot   Point
	Grid   [][]byte
}

func (f Forest) String() {
	fmt.Printf("width: %d\n", f.Width)
	fmt.Printf("height: %d\n", f.Height)
	fmt.Printf("Pos: %d,%d\n", f.Spot.X, f.Spot.Y)
}

func (f *Forest) MoveInRow() bool {
	if f.Spot.X == f.Width-1 {
		return false
	}
	f.Spot.X++
	return true
}

func (f *Forest) MoveInRect(start int) bool {
	if !f.MoveInRow() {
		if !f.MoveDown() {
			return false
		}
		f.Spot.X = start 
		return true
	}
	return true
}

func (f *Forest) MoveDown() bool {
	if f.Spot.Y == f.Height-1 {
		return false
	}
	f.Spot.Y++
	return true
}

func (f *Forest) MoveNext() bool {
	if !f.MoveInRow() {
		if !f.MoveDown() {
			return false
		}
		f.Spot.X = 0
		return true
	}
	return true
}

const tree = 35

func (f Forest) IsTree() bool {
	return f.Grid[f.Spot.X][f.Spot.Y] == tree
}

func (f Forest) IsTreeAt(p Point) bool {
	if p.X >= f.Width || p.X < 0 {
		return false
	}
	if p.Y >= f.Height || p.Y < 0 {
		return false
	}

	return f.Grid[p.X][p.Y] == tree
}

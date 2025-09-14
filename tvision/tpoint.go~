package tvision

type TPoint struct {
	X int
	Y int
}

func NewTPoint(x, y int) TPoint {
	return TPoint{X: x, Y: y}
}

func (p TPoint) Add(other TPoint) TPoint {
	return TPoint{
		X: p.X + other.X,
		Y: p.Y + other.Y,
	}
}

func (p TPoint) Sub(other TPoint) TPoint {
	return TPoint{
		X: p.X - other.X,
		Y: p.Y - other.Y,
	}
}

func (p *TPoint) AddAssign(other TPoint) *TPoint {
	p.X += other.X
	p.Y += other.Y
	return p
}

func (p *TPoint) SubAssign(other TPoint) *TPoint {
	p.X -= other.X
	p.Y -= other.Y
	return p
}

func (p TPoint) Equals(other TPoint) bool {
	return p.X == other.X && p.Y == other.Y
}
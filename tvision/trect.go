package tvision

type TRect struct {
	A TPoint
	B TPoint
}

func NewTRect(ax, ay, bx, by int) TRect {
	return TRect{
		A: TPoint{X: ax, Y: ay},
		B: TPoint{X: bx, Y: by},
	}
}

func NewTRectFromPoints(p1, p2 TPoint) TRect {
	return TRect{A: p1, B: p2}
}

func (r *TRect) Move(dx, dy int) *TRect {
	r.A.X += dx
	r.A.Y += dy
	r.B.X += dx
	r.B.Y += dy
	return r
}

func (r *TRect) Grow(dx, dy int) *TRect {
	r.A.X -= dx
	r.A.Y -= dy
	r.B.X += dx
	r.B.Y += dy
	return r
}

func (r *TRect) Intersect(other TRect) *TRect {
	if r.A.X < other.A.X {
		r.A.X = other.A.X
	}
	if r.A.Y < other.A.Y {
		r.A.Y = other.A.Y
	}
	if r.B.X > other.B.X {
		r.B.X = other.B.X
	}
	if r.B.Y > other.B.Y {
		r.B.Y = other.B.Y
	}
	return r
}

func (r *TRect) Union(other TRect) *TRect {
	if r.A.X > other.A.X {
		r.A.X = other.A.X
	}
	if r.A.Y > other.A.Y {
		r.A.Y = other.A.Y
	}
	if r.B.X < other.B.X {
		r.B.X = other.B.X
	}
	if r.B.Y < other.B.Y {
		r.B.Y = other.B.Y
	}
	return r
}

func (r TRect) Contains(p TPoint) bool {
	return p.X >= r.A.X && p.X < r.B.X && p.Y >= r.A.Y && p.Y < r.B.Y
}

func (r TRect) Equals(other TRect) bool {
	return r.A.Equals(other.A) && r.B.Equals(other.B)
}

func (r TRect) IsEmpty() bool {
	return r.A.X >= r.B.X || r.A.Y >= r.B.Y
}

func (r TRect) Width() int {
	return r.B.X - r.A.X
}

func (r TRect) Height() int {
	return r.B.Y - r.A.Y
}

func (r TRect) Size() TPoint {
	return TPoint{
		X: r.B.X - r.A.X,
		Y: r.B.Y - r.A.Y,
	}
}
package tvision

import (
	"testing"
)

// TestTPoint tests the TPoint type and its methods
func TestTPoint(t *testing.T) {
	tests := []struct {
		name string
		test func(t *testing.T)
	}{
		{"Creation", testPointCreation},
		{"Equality", testPointEquality},
		{"Addition", testPointAddition},
		{"Subtraction", testPointSubtraction},
	}

	for _, tc := range tests {
		t.Run(tc.name, tc.test)
	}
}

func testPointCreation(t *testing.T) {
	p := TPoint{X: 10, Y: 20}
	if p.X != 10 || p.Y != 20 {
		t.Errorf("TPoint creation failed: got (%d, %d), want (10, 20)", p.X, p.Y)
	}
}

func testPointEquality(t *testing.T) {
	p1 := TPoint{X: 10, Y: 20}
	p2 := TPoint{X: 10, Y: 20}
	p3 := TPoint{X: 5, Y: 20}

	if !p1.Equals(p2) {
		t.Error("Equal points not recognized as equal")
	}
	if p1.Equals(p3) {
		t.Error("Different points incorrectly recognized as equal")
	}
}

func testPointAddition(t *testing.T) {
	p1 := TPoint{X: 10, Y: 20}
	p2 := TPoint{X: 5, Y: 7}
	result := p1.Add(p2)

	if result.X != 15 || result.Y != 27 {
		t.Errorf("Point addition failed: got (%d, %d), want (15, 27)", result.X, result.Y)
	}
}

func testPointSubtraction(t *testing.T) {
	p1 := TPoint{X: 10, Y: 20}
	p2 := TPoint{X: 5, Y: 7}
	result := p1.Sub(p2)

	if result.X != 5 || result.Y != 13 {
		t.Errorf("Point subtraction failed: got (%d, %d), want (5, 13)", result.X, result.Y)
	}
}

// TestTRect tests the TRect type and its methods
func TestTRect(t *testing.T) {
	tests := []struct {
		name string
		test func(t *testing.T)
	}{
		{"Creation", testRectCreation},
		{"NewTRect", testNewTRect},
		{"Empty", testRectEmpty},
		{"Contains", testRectContains},
		{"Intersect", testRectIntersect},
		{"Union", testRectUnion},
		{"Move", testRectMove},
		{"Grow", testRectGrow},
		{"Equals", testRectEquals},
	}

	for _, tc := range tests {
		t.Run(tc.name, tc.test)
	}
}

func testRectCreation(t *testing.T) {
	r := TRect{
		A: TPoint{X: 10, Y: 20},
		B: TPoint{X: 30, Y: 40},
	}

	if r.A.X != 10 || r.A.Y != 20 || r.B.X != 30 || r.B.Y != 40 {
		t.Errorf("TRect creation failed: got %+v", r)
	}
}

func testNewTRect(t *testing.T) {
	r := NewTRect(10, 20, 30, 40)
	
	if r.A.X != 10 || r.A.Y != 20 || r.B.X != 30 || r.B.Y != 40 {
		t.Errorf("NewTRect failed: got %+v, want TRect{(10,20), (30,40)}", r)
	}
}

func testRectEmpty(t *testing.T) {
	tests := []struct {
		rect  TRect
		empty bool
	}{
		{NewTRect(10, 20, 10, 40), true},  // Zero width
		{NewTRect(10, 20, 30, 20), true},  // Zero height
		{NewTRect(10, 20, 5, 40), true},   // Negative width
		{NewTRect(10, 20, 30, 15), true},  // Negative height
		{NewTRect(10, 20, 30, 40), false}, // Valid rect
	}

	for i, tc := range tests {
		if tc.rect.IsEmpty() != tc.empty {
			t.Errorf("Case %d: IsEmpty() = %v, want %v for rect %+v", 
				i, tc.rect.IsEmpty(), tc.empty, tc.rect)
		}
	}
}

func testRectContains(t *testing.T) {
	r := NewTRect(10, 20, 30, 40)

	tests := []struct {
		point    TPoint
		contains bool
	}{
		{TPoint{X: 20, Y: 30}, true},  // Inside
		{TPoint{X: 10, Y: 20}, true},  // Top-left corner
		{TPoint{X: 29, Y: 39}, true},  // Just inside bottom-right
		{TPoint{X: 30, Y: 40}, false}, // Bottom-right corner (exclusive)
		{TPoint{X: 5, Y: 30}, false},  // Outside left
		{TPoint{X: 35, Y: 30}, false}, // Outside right
		{TPoint{X: 20, Y: 15}, false}, // Outside top
		{TPoint{X: 20, Y: 45}, false}, // Outside bottom
	}

	for i, tc := range tests {
		if r.Contains(tc.point) != tc.contains {
			t.Errorf("Case %d: Contains(%+v) = %v, want %v", 
				i, tc.point, r.Contains(tc.point), tc.contains)
		}
	}
}

func testRectIntersect(t *testing.T) {
	r1 := NewTRect(10, 20, 30, 40)
	
	tests := []struct {
		r2         TRect
		intersects bool
		result     TRect
	}{
		{
			NewTRect(20, 30, 40, 50),
			true,
			NewTRect(20, 30, 30, 40),
		},
		{
			NewTRect(5, 15, 15, 25),
			true,
			NewTRect(10, 20, 15, 25),
		},
		{
			NewTRect(35, 45, 50, 60),
			false,
			NewTRect(35, 45, 30, 40), // Empty rect
		},
	}

	for i, tc := range tests {
		r1Copy := r1 // Work with copy
		r1Copy.Intersect(tc.r2)
		
		if tc.intersects && r1Copy.IsEmpty() {
			t.Errorf("Case %d: Expected intersection but got empty rect", i)
		}
		if !tc.intersects && !r1Copy.IsEmpty() {
			t.Errorf("Case %d: Expected no intersection but got %+v", i, r1Copy)
		}
		if tc.intersects && !r1Copy.Equals(tc.result) {
			t.Errorf("Case %d: Intersect result = %+v, want %+v", 
				i, r1Copy, tc.result)
		}
	}
}

func testRectUnion(t *testing.T) {
	r1 := NewTRect(10, 20, 30, 40)
	r2 := NewTRect(20, 30, 40, 50)
	
	r1.Union(r2)
	expected := NewTRect(10, 20, 40, 50)
	
	if !r1.Equals(expected) {
		t.Errorf("Union failed: got %+v, want %+v", r1, expected)
	}
}

func testRectMove(t *testing.T) {
	r := NewTRect(10, 20, 30, 40)
	r.Move(5, -10)
	
	expected := NewTRect(15, 10, 35, 30)
	if !r.Equals(expected) {
		t.Errorf("Move failed: got %+v, want %+v", r, expected)
	}
}

func testRectGrow(t *testing.T) {
	r := NewTRect(10, 20, 30, 40)
	r.Grow(5, -5)
	
	expected := NewTRect(5, 25, 35, 35)
	if !r.Equals(expected) {
		t.Errorf("Grow failed: got %+v, want %+v", r, expected)
	}
}

func testRectEquals(t *testing.T) {
	r1 := NewTRect(10, 20, 30, 40)
	r2 := NewTRect(10, 20, 30, 40)
	r3 := NewTRect(10, 20, 30, 41)
	
	if !r1.Equals(r2) {
		t.Error("Equal rectangles not recognized as equal")
	}
	if r1.Equals(r3) {
		t.Error("Different rectangles incorrectly recognized as equal")
	}
}
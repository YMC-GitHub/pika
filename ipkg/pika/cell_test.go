// ipkg/pika/cell_test.go
package pika

import (
	"math"
	"testing"
)

func TestNewCell(t *testing.T) {
	cell := NewCell(10, 20, 100, 80)
	if cell.X != 10 || cell.Y != 20 || cell.Width != 100 || cell.Height != 80 {
		t.Errorf("NewCell(10, 20, 100, 80) = (%v, %v, %v, %v), 期望 (10, 20, 100, 80)",
			cell.X, cell.Y, cell.Width, cell.Height)
	}
}

func TestCell_Center(t *testing.T) {
	cell := NewCell(10, 20, 100, 80)
	center := cell.Center()
	
	if math.Abs(center.X-60) > 0.0001 || math.Abs(center.Y-60) > 0.0001 {
		t.Errorf("Center() = (%.2f, %.2f), 期望 (60, 60)", center.X, center.Y)
	}
}

func TestCell_Left(t *testing.T) {
	cell := NewCell(10, 20, 100, 80)
	if cell.Left() != 10 {
		t.Errorf("Left() = %v, 期望 10", cell.Left())
	}
}

func TestCell_Right(t *testing.T) {
	cell := NewCell(10, 20, 100, 80)
	if cell.Right() != 110 {
		t.Errorf("Right() = %v, 期望 110", cell.Right())
	}
}

func TestCell_Top(t *testing.T) {
	cell := NewCell(10, 20, 100, 80)
	if cell.Top() != 20 {
		t.Errorf("Top() = %v, 期望 20", cell.Top())
	}
}

func TestCell_Bottom(t *testing.T) {
	cell := NewCell(10, 20, 100, 80)
	if cell.Bottom() != 100 {
		t.Errorf("Bottom() = %v, 期望 100", cell.Bottom())
	}
}

func TestCell_Size(t *testing.T) {
	cell := NewCell(10, 20, 100, 80)
	size := cell.Size()
	if size.Width != 100 || size.Height != 80 {
		t.Errorf("Size() = (%v, %v), 期望 (100, 80)", size.Width, size.Height)
	}
}

func TestCell_GetPosition(t *testing.T) {
	cell := NewCell(10, 20, 100, 80)
	
	tests := []struct {
		pos      PositionType
		expectedX float64
		expectedY float64
	}{
		{PosCenter, 60, 60},
		{PosLeft, 10, 60},
		{PosRight, 110, 60},
		{PosTop, 60, 20},
		{PosBottom, 60, 100},
		{PosTopLeft, 10, 20},
		{PosTopRight, 110, 20},
		{PosBottomLeft, 10, 100},
		{PosBottomRight, 110, 100},
	}
	
	for _, tt := range tests {
		t.Run(string(tt.pos), func(t *testing.T) {
			p := cell.GetPosition(tt.pos)
			if math.Abs(p.X-tt.expectedX) > 0.0001 || math.Abs(p.Y-tt.expectedY) > 0.0001 {
				t.Errorf("GetPosition(%s) = (%.2f, %.2f), 期望 (%.2f, %.2f)",
					tt.pos, p.X, p.Y, tt.expectedX, tt.expectedY)
			}
		})
	}
}

func TestCell_Contains(t *testing.T) {
	cell := NewCell(10, 20, 100, 80)
	
	tests := []struct {
		px       float64
		py       float64
		expected bool
	}{
		{50, 60, true},
		{10, 20, true},
		{110, 100, true},
		{0, 50, false},
		{50, 0, false},
		{120, 50, false},
		{50, 110, false},
	}
	
	for _, tt := range tests {
		result := cell.Contains(tt.px, tt.py)
		if result != tt.expected {
			t.Errorf("Contains(%.2f, %.2f) = %v, 期望 %v", tt.px, tt.py, result, tt.expected)
		}
	}
}
func TestCell_Intersects(t *testing.T) {
	// cell1: (10, 20) 到 (110, 100)
	cell1 := NewCell(10, 20, 100, 80)

	tests := []struct {
		name     string
		other    *Cell
		expected bool
	}{
		{
			name:     "完全在内部",
			other:    NewCell(50, 60, 30, 30),
			expected: true,
		},
		{
			name:     "重叠左上角",
			other:    NewCell(0, 0, 30, 30),
			expected: true, // (0,0)-(30,30) 与 (10,20)-(110,100) 重叠 (10,20)-(30,30)
		},
		{
			name:     "重叠右边",
			other:    NewCell(80, 20, 30, 30),
			expected: true, // (80,20)-(110,50) 在 cell1 内部
		},
		{
			name:     "重叠下边",
			other:    NewCell(10, 60, 30, 30),
			expected: true, // (10,60)-(40,90) 在 cell1 内部
		},
		{
			name:     "右边相邻但不重叠",
			other:    NewCell(110, 20, 30, 30),
			expected: false, // other.X = 110, cell1.X+cell1.Width = 110，边界接触不算重叠
		},
		{
			name:     "下边相邻但不重叠",
			other:    NewCell(10, 100, 30, 30),
			expected: false, // other.Y = 100, cell1.Y+cell1.Height = 100，边界接触不算重叠
		},
		{
			name:     "完全在外部（右下）",
			other:    NewCell(120, 120, 30, 30),
			expected: false,
		},
		{
			name:     "完全在外部（左上）",
			other:    NewCell(-20, -20, 10, 10),
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := cell1.Intersects(tt.other)
			if result != tt.expected {
				t.Errorf("Intersects() = %v, 期望 %v", result, tt.expected)
			}
		})
	}
}

func TestCell_Move(t *testing.T) {
	cell := NewCell(10, 20, 100, 80)
	cell.Move(30, 40)
	
	if cell.X != 40 || cell.Y != 60 {
		t.Errorf("Move(30, 40) 后 = (%v, %v), 期望 (40, 60)", cell.X, cell.Y)
	}
}

func TestCell_Resize(t *testing.T) {
	cell := NewCell(10, 20, 100, 80)
	cell.Resize(20, 10)
	
	if cell.Width != 120 || cell.Height != 90 {
		t.Errorf("Resize(20, 10) 后 = (%v, %v), 期望 (120, 90)", cell.Width, cell.Height)
	}
}

func TestCell_Clone(t *testing.T) {
	cell := NewCell(10, 20, 100, 80)
	clone := cell.Clone()
	
	if clone.X != cell.X || clone.Y != cell.Y ||
		clone.Width != cell.Width || clone.Height != cell.Height {
		t.Error("Clone() 与原始不匹配")
	}
	
	// 修改克隆不影响原始
	clone.Move(100, 100)
	if cell.X == clone.X {
		t.Error("修改克隆影响原始")
	}
}

func TestCell_CalcX(t *testing.T) {
	cell := NewCell(10, 20, 200, 100)
	
	result := cell.CalcX("50%+10px", 16)
	if math.Abs(result-110) > 0.0001 {
		t.Errorf("CalcX(50%%+10px) = %v, 期望 110", result)
	}
}

func TestCell_CalcY(t *testing.T) {
	cell := NewCell(10, 20, 200, 100)
	
	result := cell.CalcY("50%-5px", 16)
	if math.Abs(result-45) > 0.0001 {
		t.Errorf("CalcY(50%%-5px) = %v, 期望 45", result)
	}
}
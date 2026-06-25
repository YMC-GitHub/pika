// ipkg/pika/align_test.go
package pika

import (
	"math"
	"testing"
)

func TestNewAlignment(t *testing.T) {
	align := NewAlignment("left", "top")
	if align.Horizontal != "left" || align.Vertical != "top" {
		t.Errorf("NewAlignment(left, top) = (%v, %v), 期望 (left, top)",
			align.Horizontal, align.Vertical)
	}
	if align.OffsetX != 0 || align.OffsetY != 0 {
		t.Errorf("NewAlignment() 偏移 = (%v, %v), 期望 (0, 0)", align.OffsetX, align.OffsetY)
	}
}

func TestNewAlignmentWithOffset(t *testing.T) {
	align := NewAlignmentWithOffset("center", "middle", 10, -5)
	if align.Horizontal != "center" || align.Vertical != "middle" {
		t.Errorf("NewAlignmentWithOffset() = (%v, %v), 期望 (center, middle)",
			align.Horizontal, align.Vertical)
	}
	if align.OffsetX != 10 || align.OffsetY != -5 {
		t.Errorf("NewAlignmentWithOffset() 偏移 = (%v, %v), 期望 (10, -5)",
			align.OffsetX, align.OffsetY)
	}
}

func TestAlignment_SetOffset(t *testing.T) {
	align := NewAlignment("left", "top")
	align.SetOffset(15, -10)
	if align.OffsetX != 15 || align.OffsetY != -10 {
		t.Errorf("SetOffset(15, -10) 后 = (%v, %v), 期望 (15, -10)", align.OffsetX, align.OffsetY)
	}
}

func TestAlignment_Align(t *testing.T) {
	tests := []struct {
		name     string
		align    *Alignment
		containerW float64
		containerH float64
		contentW   float64
		contentH   float64
		expectedX  float64
		expectedY  float64
	}{
		{
			name:     "居中",
			align:    AlignCenter,
			containerW: 200,
			containerH: 100,
			contentW:   60,
			contentH:   40,
			expectedX:  70,
			expectedY:  30,
		},
		{
			name:     "左上",
			align:    AlignTopLeft,
			containerW: 200,
			containerH: 100,
			contentW:   60,
			contentH:   40,
			expectedX:  0,
			expectedY:  0,
		},
		{
			name:     "右下",
			align:    AlignBottomRight,
			containerW: 200,
			containerH: 100,
			contentW:   60,
			contentH:   40,
			expectedX:  140,
			expectedY:  60,
		},
		{
			name:     "左中偏移",
			align:    NewAlignmentWithOffset("left", "middle", 10, 5),
			containerW: 200,
			containerH: 100,
			contentW:   60,
			contentH:   40,
			expectedX:  10,
			expectedY:  35,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			x, y := tt.align.Align(tt.containerW, tt.containerH, tt.contentW, tt.contentH)
			if math.Abs(x-tt.expectedX) > 0.0001 || math.Abs(y-tt.expectedY) > 0.0001 {
				t.Errorf("Align() = (%.2f, %.2f), 期望 (%.2f, %.2f)",
					x, y, tt.expectedX, tt.expectedY)
			}
		})
	}
}

func TestCell_AlignContent(t *testing.T) {
	cell := NewCell(10, 20, 200, 100)
	contentW, contentH := 60.0, 40.0
	
	tests := []struct {
		name     string
		align    *Alignment
		expectedX float64
		expectedY float64
	}{
		{"居中", AlignCenter, 80, 50},
		{"左上", AlignTopLeft, 10, 20},
		{"右下", AlignBottomRight, 150, 80},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			x, y := cell.AlignContent(contentW, contentH, tt.align)
			if math.Abs(x-tt.expectedX) > 0.0001 || math.Abs(y-tt.expectedY) > 0.0001 {
				t.Errorf("AlignContent() = (%.2f, %.2f), 期望 (%.2f, %.2f)",
					x, y, tt.expectedX, tt.expectedY)
			}
		})
	}
}

func TestPredefinedAlignments(t *testing.T) {
	// 验证所有预定义对齐不为 nil
	alignments := []*Alignment{
		AlignCenter, AlignTopLeft, AlignTopCenter, AlignTopRight,
		AlignMiddleLeft, AlignMiddleRight,
		AlignBottomLeft, AlignBottomCenter, AlignBottomRight,
	}
	
	for _, align := range alignments {
		if align == nil {
			t.Errorf("预定义对齐 %v 为 nil", align)
		}
	}
}
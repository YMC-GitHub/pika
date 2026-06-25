// ipkg/pika/focus_test.go
package pika

import (
	"math"
	"testing"
)

func TestNewFocusConfig(t *testing.T) {
	config := NewFocusConfig("left", "top")
	if config.XAlign != "left" || config.YAlign != "top" {
		t.Errorf("NewFocusConfig(left, top) = (%v, %v), 期望 (left, top)",
			config.XAlign, config.YAlign)
	}
	if config.XOffset != 0 || config.YOffset != 0 {
		t.Errorf("NewFocusConfig() 偏移 = (%v, %v), 期望 (0, 0)",
			config.XOffset, config.YOffset)
	}
}

func TestNewFocusConfigWithOffset(t *testing.T) {
	config := NewFocusConfigWithOffset("center", "middle", 10, -5)
	if config.XAlign != "center" || config.YAlign != "middle" {
		t.Errorf("NewFocusConfigWithOffset() = (%v, %v), 期望 (center, middle)",
			config.XAlign, config.YAlign)
	}
	if config.XOffset != 10 || config.YOffset != -5 {
		t.Errorf("NewFocusConfigWithOffset() 偏移 = (%v, %v), 期望 (10, -5)",
			config.XOffset, config.YOffset)
	}
}

func TestFocusConfig_SetOffset(t *testing.T) {
	config := NewFocusConfig("left", "top")
	config.SetOffset(15, -10)
	if config.XOffset != 15 || config.YOffset != -10 {
		t.Errorf("SetOffset(15, -10) 后 = (%v, %v), 期望 (15, -10)",
			config.XOffset, config.YOffset)
	}
}

func TestCell_GetFocus(t *testing.T) {
	cell := NewCell(10, 20, 200, 100)
	focus := cell.GetFocus()

	if math.Abs(focus.X-110) > 0.0001 || math.Abs(focus.Y-70) > 0.0001 {
		t.Errorf("GetFocus() = (%.2f, %.2f), 期望 (110, 70)", focus.X, focus.Y)
	}
}

func TestCell_GetFocusWithConfig(t *testing.T) {
	cell := NewCell(10, 20, 200, 100)

	tests := []struct {
		name     string
		config   *FocusConfig
		expectedX float64
		expectedY float64
	}{
		{
			name:     "中心",
			config:   NewFocusConfig("center", "middle"),
			expectedX: 110,
			expectedY: 70,
		},
		{
			name:     "左上",
			config:   NewFocusConfig("left", "top"),
			expectedX: 10,
			expectedY: 20,
		},
		{
			name:     "右下",
			config:   NewFocusConfig("right", "bottom"),
			expectedX: 210,
			expectedY: 120,
		},
		{
			name:     "中心偏移",
			config:   NewFocusConfigWithOffset("center", "middle", 10, -5),
			expectedX: 120,
			expectedY: 65,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			focus := cell.GetFocusWithConfig(tt.config)
			if math.Abs(focus.X-tt.expectedX) > 0.0001 || math.Abs(focus.Y-tt.expectedY) > 0.0001 {
				t.Errorf("GetFocusWithConfig() = (%.2f, %.2f), 期望 (%.2f, %.2f)",
					focus.X, focus.Y, tt.expectedX, tt.expectedY)
			}
		})
	}
}

func TestCell_GetFocusWithOffset(t *testing.T) {
	cell := NewCell(10, 20, 200, 100)

	focus := cell.GetFocusWithOffset("left", "top", 10, 5)
	if math.Abs(focus.X-20) > 0.0001 || math.Abs(focus.Y-25) > 0.0001 {
		t.Errorf("GetFocusWithOffset(left, top, 10, 5) = (%.2f, %.2f), 期望 (20, 25)",
			focus.X, focus.Y)
	}

	focus = cell.GetFocusWithOffset("right", "bottom", -10, -5)
	if math.Abs(focus.X-200) > 0.0001 || math.Abs(focus.Y-115) > 0.0001 {
		t.Errorf("GetFocusWithOffset(right, bottom, -10, -5) = (%.2f, %.2f), 期望 (200, 115)",
			focus.X, focus.Y)
	}
}
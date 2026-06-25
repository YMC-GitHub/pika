// ipkg/pika/utils_test.go
package pika

import (
	"math"
	"testing"
)

func TestEvalExpr(t *testing.T) {
	tests := []struct {
		name          string
		expr          string
		containerSize float64
		fontSize      float64
		expected      float64
	}{
		{"百分比", "50%", 1000, 16, 500},
		{"像素", "100px", 1000, 16, 100},
		{"rem", "2rem", 1000, 16, 32},
		{"复合", "50%+10px", 1000, 16, 510},
		{"减法", "50%-10px", 1000, 16, 490},
		{"空字符串", "", 1000, 16, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := EvalExpr(tt.expr, tt.containerSize, tt.fontSize)
			if math.Abs(result-tt.expected) > 0.0001 {
				t.Errorf("EvalExpr(%s, %.0f, %.0f) = %v, 期望 %v",
					tt.expr, tt.containerSize, tt.fontSize, result, tt.expected)
			}
		})
	}
}

func TestToPixels(t *testing.T) {
	tests := []struct {
		name     string
		value    float64
		unit     Unit
		vw       float64
		vh       float64
		fontSize float64
		expected float64
	}{
		{"px", 100, UnitPx, 1000, 800, 16, 100},
		{"百分比", 50, UnitPct, 1000, 800, 16, 500},
		{"rem", 2, UnitRem, 1000, 800, 16, 32},
		{"em", 1.5, UnitEm, 1000, 800, 16, 24},
		{"vw", 10, UnitVw, 1000, 800, 16, 100},
		{"vh", 10, UnitVh, 1000, 800, 16, 80},
		{"默认", 100, "unknown", 1000, 800, 16, 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ToPixels(tt.value, tt.unit, tt.vw, tt.vh, tt.fontSize)
			if math.Abs(result-tt.expected) > 0.0001 {
				t.Errorf("ToPixels(%.2f, %s, %.0f, %.0f, %.0f) = %v, 期望 %v",
					tt.value, tt.unit, tt.vw, tt.vh, tt.fontSize, result, tt.expected)
			}
		})
	}
}

func TestToPixelsX(t *testing.T) {
	tests := []struct {
		name          string
		value         float64
		unit          Unit
		containerWidth float64
		fontSize      float64
		expected      float64
	}{
		{"百分比", 50, UnitPct, 1000, 16, 500},
		{"vw", 10, UnitVw, 1000, 16, 100},
		{"px", 100, UnitPx, 1000, 16, 100},
		{"rem", 2, UnitRem, 1000, 16, 32},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ToPixelsX(tt.value, tt.unit, tt.containerWidth, tt.fontSize)
			if math.Abs(result-tt.expected) > 0.0001 {
				t.Errorf("ToPixelsX(%.2f, %s, %.0f, %.0f) = %v, 期望 %v",
					tt.value, tt.unit, tt.containerWidth, tt.fontSize, result, tt.expected)
			}
		})
	}
}

func TestToPixelsY(t *testing.T) {
	tests := []struct {
		name           string
		value          float64
		unit           Unit
		containerHeight float64
		fontSize       float64
		expected       float64
	}{
		{"百分比", 50, UnitPct, 800, 16, 400},
		{"vh", 10, UnitVh, 800, 16, 80},
		{"px", 100, UnitPx, 800, 16, 100},
		{"rem", 2, UnitRem, 800, 16, 32},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ToPixelsY(tt.value, tt.unit, tt.containerHeight, tt.fontSize)
			if math.Abs(result-tt.expected) > 0.0001 {
				t.Errorf("ToPixelsY(%.2f, %s, %.0f, %.0f) = %v, 期望 %v",
					tt.value, tt.unit, tt.containerHeight, tt.fontSize, result, tt.expected)
			}
		})
	}
}
// ipkg/pika/utils.go
package pika

import (
	"github.com/YMC-GitHub/capo/ipkg/capo"
)

// EvalExpr 计算表达式值
func EvalExpr(expr string, containerSize, fontSize float64) float64 {
	return capo.CalcWithSize(expr, containerSize, fontSize)
}

// ToPixels 转换值为像素（支持传入宽高）
func ToPixels(value float64, unit Unit, vw, vh, fontSize float64) float64 {
	switch unit {
	case UnitPx:
		return value
	case UnitPct:
		return value * vw / 100
	case UnitRem, UnitEm:
		return value * fontSize
	case UnitVw:
		return value * vw / 100
	case UnitVh:
		return value * vh / 100
	default:
		return value
	}
}

// ToPixelsX 转换值为像素（X轴，使用宽度）
func ToPixelsX(value float64, unit Unit, containerWidth, fontSize float64) float64 {
	switch unit {
	case UnitPx:
		return value
	case UnitPct, UnitVw:
		return value * containerWidth / 100
	case UnitRem, UnitEm:
		return value * fontSize
	default:
		return value
	}
}

// ToPixelsY 转换值为像素（Y轴，使用高度）
// func ToPixelsY(value float64, unit Unit, containerHeight, fontSize float64) float64 {
// 	return ToPixels(value, unit, 0, containerHeight, fontSize)
// }
func ToPixelsY(value float64, unit Unit, containerHeight, fontSize float64) float64 {
	switch unit {
	case UnitPx:
		return value
	case UnitPct, UnitVh:
		return value * containerHeight / 100
	case UnitRem, UnitEm:
		return value * fontSize
	default:
		return value
	}
}
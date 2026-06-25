// ipkg/pika/viewport.go
package pika

import (
	"fmt"
)

// Viewport 视口
type Viewport struct {
	Width    float64
	Height   float64
	FontSize float64
	Scale    float64
}

// NewViewport 创建视口
func NewViewport(width, height float64) *Viewport {
	return &Viewport{
		Width:    width,
		Height:   height,
		FontSize: 16,
		Scale:    1.0,
	}
}

// ============ 基础属性 ============

// GetWidth 获取实际宽度（考虑缩放）
func (v *Viewport) GetWidth() float64 {
	return v.Width * v.Scale
}

// GetHeight 获取实际高度（考虑缩放）
func (v *Viewport) GetHeight() float64 {
	return v.Height * v.Scale
}

// Center 获取视口中心点
func (v *Viewport) Center() Point {
	return Point{
		X: v.GetWidth() / 2,
		Y: v.GetHeight() / 2,
	}
}

// ============ 设置方法 ============

// SetFontSize 设置字体大小
func (v *Viewport) SetFontSize(fontSize float64) *Viewport {
	v.FontSize = fontSize
	return v
}

// SetScale 设置缩放
func (v *Viewport) SetScale(scale float64) *Viewport {
	v.Scale = scale
	return v
}

// Resize 调整视口大小
func (v *Viewport) Resize(width, height float64) *Viewport {
	v.Width = width
	v.Height = height
	return v
}

// ============ 计算表达式 ============

// EvalX 计算 X 轴表达式
func (v *Viewport) EvalX(expr string) float64 {
	return EvalExpr(expr, v.GetWidth(), v.FontSize)
}

// EvalY 计算 Y 轴表达式
func (v *Viewport) EvalY(expr string) float64 {
	return EvalExpr(expr, v.GetHeight(), v.FontSize)
}

// ============ 单位转换 ============

// ToPixels 转换值为像素
func (v *Viewport) ToPixels(value float64, unit Unit) float64 {
	return ToPixels(value, unit, v.GetWidth(), v.GetHeight(), v.FontSize)
}

// ToPixelsX 转换值为像素（X轴）
func (v *Viewport) ToPixelsX(value float64, unit Unit) float64 {
	return ToPixelsX(value, unit, v.GetWidth(), v.FontSize)
}

// ToPixelsY 转换值为像素（Y轴）
func (v *Viewport) ToPixelsY(value float64, unit Unit) float64 {
	return ToPixelsY(value, unit, v.GetHeight(), v.FontSize)
}

// String 字符串表示
func (v *Viewport) String() string {
	return fmt.Sprintf("Viewport(w=%.2f, h=%.2f, fs=%.2f, scale=%.2f)",
		v.Width, v.Height, v.FontSize, v.Scale)
}

// Clone 克隆视口
func (v *Viewport) Clone() *Viewport {
	return &Viewport{
		Width:    v.Width,
		Height:   v.Height,
		FontSize: v.FontSize,
		Scale:    v.Scale,
	}
}
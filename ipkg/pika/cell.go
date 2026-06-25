// ipkg/pika/cell.go
package pika

import (
	"fmt"
)

// Cell 网格单元格
type Cell struct {
	X      float64
	Y      float64
	Width  float64
	Height float64
}

// NewCell 创建单元格
func NewCell(x, y, width, height float64) *Cell {
	return &Cell{
		X:      x,
		Y:      y,
		Width:  width,
		Height: height,
	}
}

// ============ 基础属性 ============

// CenterX 获取中心 X
func (c *Cell) CenterX() float64 {
	return c.X + c.Width/2
}

// CenterY 获取中心 Y
func (c *Cell) CenterY() float64 {
	return c.Y + c.Height/2
}

// Center 获取中心点
func (c *Cell) Center() Point {
	return Point{X: c.CenterX(), Y: c.CenterY()}
}

// Left 获取左边
func (c *Cell) Left() float64 {
	return c.X
}

// Right 获取右边
func (c *Cell) Right() float64 {
	return c.X + c.Width
}

// Top 获取上边
func (c *Cell) Top() float64 {
	return c.Y
}

// Bottom 获取下边
func (c *Cell) Bottom() float64 {
	return c.Y + c.Height
}

// Size 获取尺寸
func (c *Cell) Size() Size {
	return Size{Width: c.Width, Height: c.Height}
}

// ============ 位置获取 ============

// GetPosition 获取指定位置
func (c *Cell) GetPosition(pos PositionType) Point {
	switch pos {
	case PosCenter:
		return c.Center()
	case PosLeft:
		return Point{X: c.Left(), Y: c.CenterY()}
	case PosRight:
		return Point{X: c.Right(), Y: c.CenterY()}
	case PosTop:
		return Point{X: c.CenterX(), Y: c.Top()}
	case PosBottom:
		return Point{X: c.CenterX(), Y: c.Bottom()}
	case PosTopLeft:
		return Point{X: c.Left(), Y: c.Top()}
	case PosTopRight:
		return Point{X: c.Right(), Y: c.Top()}
	case PosBottomLeft:
		return Point{X: c.Left(), Y: c.Bottom()}
	case PosBottomRight:
		return Point{X: c.Right(), Y: c.Bottom()}
	default:
		return c.Center()
	}
}

// ============ 计算表达式 ============

// CalcX 计算 X 轴表达式（使用 Cell 宽度作为容器）
func (c *Cell) CalcX(expr string, fontSize float64) float64 {
	return EvalExpr(expr, c.Width, fontSize)
}

// CalcY 计算 Y 轴表达式（使用 Cell 高度作为容器）
func (c *Cell) CalcY(expr string, fontSize float64) float64 {
	return EvalExpr(expr, c.Height, fontSize)
}

// ============ 单位转换 ============

// ToPixels 转换值为像素（使用 Cell 尺寸作为容器）
func (c *Cell) ToPixels(value float64, unit Unit, fontSize float64) float64 {
	return ToPixels(value, unit, c.Width, c.Height, fontSize)
}

// ToPixelsX 转换值为像素（X轴，使用 Cell 宽度）
func (c *Cell) ToPixelsX(value float64, unit Unit, fontSize float64) float64 {
	return ToPixelsX(value, unit, c.Width, fontSize)
}

// ToPixelsY 转换值为像素（Y轴，使用 Cell 高度）
func (c *Cell) ToPixelsY(value float64, unit Unit, fontSize float64) float64 {
	return ToPixelsY(value, unit, c.Height, fontSize)
}

// ============ 判断方法 ============

// Contains 判断点是否在 Cell 内
func (c *Cell) Contains(px, py float64) bool {
	return px >= c.X && px <= c.X+c.Width &&
		py >= c.Y && py <= c.Y+c.Height
}

// ipkg/pika/cell.go (修复 Intersects 方法)
// Intersects 判断两个 Cell 是否相交
func (c *Cell) Intersects(other *Cell) bool {
	// 如果两个矩形在水平或垂直方向没有重叠，则不相交
	// 水平方向没有重叠：other 在 c 的左边 或 other 在 c 的右边
	// 垂直方向没有重叠：other 在 c 的上边 或 other 在 c 的下边
	if other.X+other.Width <= c.X || // other 在 c 的左边
		other.X >= c.X+c.Width || // other 在 c 的右边
		other.Y+other.Height <= c.Y || // other 在 c 的上边
		other.Y >= c.Y+c.Height { // other 在 c 的下边
		return false
	}
	return true
}

// ============ 操作方法 ============

// Move 移动
func (c *Cell) Move(dx, dy float64) *Cell {
	c.X += dx
	c.Y += dy
	return c
}

// Resize 调整大小
func (c *Cell) Resize(dw, dh float64) *Cell {
	c.Width += dw
	c.Height += dh
	return c
}

// Clone 克隆
func (c *Cell) Clone() *Cell {
	return &Cell{
		X:      c.X,
		Y:      c.Y,
		Width:  c.Width,
		Height: c.Height,
	}
}

// String 字符串表示
func (c *Cell) String() string {
	return fmt.Sprintf("Cell(x=%.2f, y=%.2f, w=%.2f, h=%.2f)",
		c.X, c.Y, c.Width, c.Height)
}
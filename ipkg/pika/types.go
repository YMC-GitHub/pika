// ipkg/pika/types.go
package pika

// Unit 单位类型
type Unit string

const (
	UnitPx  Unit = "px"
	UnitPct Unit = "%"
	UnitRem Unit = "rem"
	UnitEm  Unit = "em"
	UnitVw  Unit = "vw"
	UnitVh  Unit = "vh"
)

// Point 点（也可用作 Gap）
type Point struct {
	X float64
	Y float64
}

// Size 尺寸（也可用作 Cell 尺寸）
type Size struct {
	Width  float64
	Height float64
}

// Rect 矩形
type Rect struct {
	X      float64
	Y      float64
	Width  float64
	Height float64
}

// Padding 内边距
type Padding struct {
	Top    float64
	Right  float64
	Bottom float64
	Left   float64
}

// PositionType 位置类型
type PositionType string

const (
	PosCenter    PositionType = "center"
	PosLeft      PositionType = "left"
	PosRight     PositionType = "right"
	PosTop       PositionType = "top"
	PosBottom    PositionType = "bottom"
	PosTopLeft   PositionType = "top-left"
	PosTopRight  PositionType = "top-right"
	PosBottomLeft  PositionType = "bottom-left"
	PosBottomRight PositionType = "bottom-right"
)

// NewPoint 创建点
func NewPoint(x, y float64) Point {
	return Point{X: x, Y: y}
}

// NewSize 创建尺寸
func NewSize(w, h float64) Size {
	return Size{Width: w, Height: h}
}

// NewRect 创建矩形
func NewRect(x, y, w, h float64) Rect {
	return Rect{X: x, Y: y, Width: w, Height: h}
}

// NewPadding 创建内边距
func NewPadding(top, right, bottom, left float64) Padding {
	return Padding{
		Top:    top,
		Right:  right,
		Bottom: bottom,
		Left:   left,
	}
}

// NewPaddingSame 创建相同内边距
func NewPaddingSame(padding float64) Padding {
	return Padding{
		Top:    padding,
		Right:  padding,
		Bottom: padding,
		Left:   padding,
	}
}
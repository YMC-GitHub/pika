// ipkg/pika/align.go
package pika

// Alignment 对齐方式
type Alignment struct {
	Horizontal string  // left, center, right
	Vertical   string  // top, middle, bottom
	OffsetX    float64
	OffsetY    float64
}

// NewAlignment 创建对齐方式
func NewAlignment(horizontal, vertical string) *Alignment {
	return &Alignment{
		Horizontal: horizontal,
		Vertical:   vertical,
		OffsetX:    0,
		OffsetY:    0,
	}
}

// NewAlignmentWithOffset 创建带偏移的对齐方式
func NewAlignmentWithOffset(horizontal, vertical string, offsetX, offsetY float64) *Alignment {
	return &Alignment{
		Horizontal: horizontal,
		Vertical:   vertical,
		OffsetX:    offsetX,
		OffsetY:    offsetY,
	}
}

// SetOffset 设置偏移
func (a *Alignment) SetOffset(offsetX, offsetY float64) *Alignment {
	a.OffsetX = offsetX
	a.OffsetY = offsetY
	return a
}

// Align 计算对齐位置
func (a *Alignment) Align(containerWidth, containerHeight, contentWidth, contentHeight float64) (float64, float64) {
	x := 0.0
	y := 0.0

	switch a.Horizontal {
	case "left":
		x = 0
	case "right":
		x = containerWidth - contentWidth
	default: // center
		x = (containerWidth - contentWidth) / 2
	}

	switch a.Vertical {
	case "top":
		y = 0
	case "bottom":
		y = containerHeight - contentHeight
	default: // middle
		y = (containerHeight - contentHeight) / 2
	}

	x += a.OffsetX
	y += a.OffsetY

	return x, y
}

// ============ Cell 对齐方法 ============

// AlignContent 在 Cell 中对齐内容
func (c *Cell) AlignContent(contentWidth, contentHeight float64, align *Alignment) (float64, float64) {
	x, y := align.Align(c.Width, c.Height, contentWidth, contentHeight)
	return c.X + x, c.Y + y
}

// ============ 预定义对齐 ============

var (
	AlignCenter       = NewAlignment("center", "middle")
	AlignTopLeft      = NewAlignment("left", "top")
	AlignTopCenter    = NewAlignment("center", "top")
	AlignTopRight     = NewAlignment("right", "top")
	AlignMiddleLeft   = NewAlignment("left", "middle")
	AlignMiddleRight  = NewAlignment("right", "middle")
	AlignBottomLeft   = NewAlignment("left", "bottom")
	AlignBottomCenter = NewAlignment("center", "bottom")
	AlignBottomRight  = NewAlignment("right", "bottom")
)
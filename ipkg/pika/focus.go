// ipkg/pika/focus.go
package pika

import (
	"github.com/YMC-GitHub/capo/ipkg/capo"
)

// FocusConfig 焦点配置
type FocusConfig struct {
	XAlign  string  // left, center, right
	YAlign  string  // top, middle, bottom
	XOffset float64
	YOffset float64
}

// NewFocusConfig 创建焦点配置
func NewFocusConfig(xAlign, yAlign string) *FocusConfig {
	return &FocusConfig{
		XAlign:  xAlign,
		YAlign:  yAlign,
		XOffset: 0,
		YOffset: 0,
	}
}

// NewFocusConfigWithOffset 创建带偏移的焦点配置
func NewFocusConfigWithOffset(xAlign, yAlign string, xOffset, yOffset float64) *FocusConfig {
	return &FocusConfig{
		XAlign:  xAlign,
		YAlign:  yAlign,
		XOffset: xOffset,
		YOffset: yOffset,
	}
}

// SetOffset 设置偏移
func (f *FocusConfig) SetOffset(xOffset, yOffset float64) *FocusConfig {
	f.XOffset = xOffset
	f.YOffset = yOffset
	return f
}

// ============ 使用 capo 解析 ============

// NewFocusConfigFromExpr 从表达式创建焦点配置
func NewFocusConfigFromExpr(expr string, containerWidth, containerHeight, fontSize float64) *FocusConfig {
	// 使用 capo 解析位置
	pos, err := capo.ParsePosition(expr)
	if err != nil {
		return NewFocusConfig("center", "middle")
	}
	
	terms := pos.Terms()
	if len(terms) == 0 {
		return NewFocusConfig("center", "middle")
	}
	
	config := &FocusConfig{
		XAlign:  "center",
		YAlign:  "middle",
		XOffset: 0,
		YOffset: 0,
	}
	
	// 解析第一项
	term := terms[0]
	val := term.Value
	
	switch term.Unit {
	case "%":
		if val == 0 {
			config.XAlign = "left"
			config.YAlign = "top"
		} else if val == 100 {
			config.XAlign = "right"
			config.YAlign = "bottom"
		} else if val == 50 {
			config.XAlign = "center"
			config.YAlign = "middle"
		} else {
			// 百分比值转换为偏移
			config.XOffset = val * containerWidth / 100
			config.YOffset = val * containerHeight / 100
		}
	case "px", "rem", "em":
		// 像素值作为偏移
		pixels := ToPixels(val, Unit(term.Unit), containerWidth, containerHeight, fontSize)
		config.XOffset = pixels
		config.YOffset = pixels
	default:
		config.XOffset = val
		config.YOffset = val
	}
	
	// 解析偏移项（如果有）
	if len(terms) > 1 {
		offsetTerm := terms[1]
		if offsetTerm.Sign == 1 {
			config.XOffset += offsetTerm.Value
			config.YOffset += offsetTerm.Value
		} else {
			config.XOffset -= offsetTerm.Value
			config.YOffset -= offsetTerm.Value
		}
	}
	
	return config
}

// ============ Cell 焦点方法 ============

// GetFocus 获取默认焦点（中心）
func (c *Cell) GetFocus() Point {
	return c.Center()
}

// GetFocusWithConfig 根据配置获取焦点
func (c *Cell) GetFocusWithConfig(config *FocusConfig) Point {
	var x, y float64

	// X 轴
	switch config.XAlign {
	case "left":
		x = c.X + config.XOffset
	case "right":
		x = c.X + c.Width + config.XOffset
	default: // center
		x = c.X + c.Width/2 + config.XOffset
	}

	// Y 轴
	switch config.YAlign {
	case "top":
		y = c.Y + config.YOffset
	case "bottom":
		y = c.Y + c.Height + config.YOffset
	default: // middle
		y = c.Y + c.Height/2 + config.YOffset
	}

	return Point{X: x, Y: y}
}

// GetFocusWithAlign 根据对齐字符串获取焦点
func (c *Cell) GetFocusWithAlign(alignStr string, fontSize float64) Point {
	config := NewFocusConfigFromExpr(alignStr, c.Width, c.Height, fontSize)
	return c.GetFocusWithConfig(config)
}

// GetFocusWithOffset 获取带偏移的焦点
func (c *Cell) GetFocusWithOffset(xAlign, yAlign string, xOffset, yOffset float64) Point {
	config := NewFocusConfigWithOffset(xAlign, yAlign, xOffset, yOffset)
	return c.GetFocusWithConfig(config)
}

// ============ 预定义焦点 ============

// FocusCenter 中心焦点
func (c *Cell) FocusCenter() Point {
	return c.Center()
}

// FocusTopLeft 左上焦点
func (c *Cell) FocusTopLeft() Point {
	return Point{X: c.X, Y: c.Y}
}

// FocusTopRight 右上焦点
func (c *Cell) FocusTopRight() Point {
	return Point{X: c.X + c.Width, Y: c.Y}
}

// FocusBottomLeft 左下焦点
func (c *Cell) FocusBottomLeft() Point {
	return Point{X: c.X, Y: c.Y + c.Height}
}

// FocusBottomRight 右下焦点
func (c *Cell) FocusBottomRight() Point {
	return Point{X: c.X + c.Width, Y: c.Y + c.Height}
}
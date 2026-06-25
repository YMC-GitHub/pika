// ipkg/pika/grid.go
package pika

import (
	"fmt"
)

// Grid 网格布局
type Grid struct {
	Cols int
	Rows int
	CellSize Size  // 单元格尺寸
	Gap    Point   // X: 水平间距, Y: 垂直间距
	X      float64
	Y      float64
}

// NewGrid 创建网格
func NewGrid(cols, rows int, cellSize Size, gap Point, x, y float64) *Grid {
	return &Grid{
		Cols:     cols,
		Rows:     rows,
		CellSize: cellSize,
		Gap:      gap,
		X:        x,
		Y:        y,
	}
}

// ============ 获取 Cell ============

// GetCell 获取指定位置的 Cell
func (g *Grid) GetCell(col, row int) *Cell {
	if col < 0 || col >= g.Cols || row < 0 || row >= g.Rows {
		return nil
	}

	x := g.X + float64(col)*(g.CellSize.Width+g.Gap.X)
	y := g.Y + float64(row)*(g.CellSize.Height+g.Gap.Y)

	return NewCell(x, y, g.CellSize.Width, g.CellSize.Height)
}

// GetAllCells 获取所有 Cell（二维数组）
func (g *Grid) GetAllCells() [][]*Cell {
	cells := make([][]*Cell, g.Rows)
	for r := 0; r < g.Rows; r++ {
		cells[r] = make([]*Cell, g.Cols)
		for c := 0; c < g.Cols; c++ {
			cells[r][c] = g.GetCell(c, r)
		}
	}
	return cells
}

// GetAllCellsFlat 获取所有 Cell（一维数组）
func (g *Grid) GetAllCellsFlat() []*Cell {
	cells := make([]*Cell, g.Cols*g.Rows)
	for r := 0; r < g.Rows; r++ {
		for c := 0; c < g.Cols; c++ {
			cells[r*g.Cols+c] = g.GetCell(c, r)
		}
	}
	return cells
}

// ============ 网格信息 ============

// TotalWidth 获取网格总宽度
func (g *Grid) TotalWidth() float64 {
	return float64(g.Cols)*g.CellSize.Width + float64(g.Cols-1)*g.Gap.X
}

// TotalHeight 获取网格总高度
func (g *Grid) TotalHeight() float64 {
	return float64(g.Rows)*g.CellSize.Height + float64(g.Rows-1)*g.Gap.Y
}

// GetBounds 获取网格边界
func (g *Grid) GetBounds() Rect {
	return Rect{
		X:      g.X,
		Y:      g.Y,
		Width:  g.TotalWidth(),
		Height: g.TotalHeight(),
	}
}


// ============ 查找 Cell ============

// FindCell 查找包含指定点的 Cell
func (g *Grid) FindCell(px, py float64) *Cell {
	for r := 0; r < g.Rows; r++ {
		for c := 0; c < g.Cols; c++ {
			cell := g.GetCell(c, r)
			if cell.Contains(px, py) {
				return cell
			}
		}
	}
	return nil
}

// ============ 操作方法 ============

// Move 移动网格
func (g *Grid) Move(dx, dy float64) *Grid {
	g.X += dx
	g.Y += dy
	return g
}


// Clone 克隆网格
func (g *Grid) Clone() *Grid {
	return &Grid{
		Cols:     g.Cols,
		Rows:     g.Rows,
		CellSize: g.CellSize,
		Gap:      g.Gap,
		X:        g.X,
		Y:        g.Y,
	}
}

// String 字符串表示
func (g *Grid) String() string {
	return fmt.Sprintf("Grid(%dx%d, cell=%.2fx%.2f, gap=(%.2f, %.2f))",
		g.Cols, g.Rows, g.CellSize.Width, g.CellSize.Height, g.Gap.X, g.Gap.Y)
}
// ipkg/pika/grid_test.go
package pika

import (
	"math"
	"testing"
)

func TestNewGrid(t *testing.T) {
	cellSize := Size{Width: 100, Height: 80}
	grid := NewGrid(4, 3, cellSize, Point{X: 10, Y: 15}, 20, 30)

	if grid.Cols != 4 || grid.Rows != 3 {
		t.Errorf("NewGrid() Cols=%v, Rows=%v, 期望 4, 3", grid.Cols, grid.Rows)
	}
	if grid.CellSize.Width != 100 || grid.CellSize.Height != 80 {
		t.Errorf("NewGrid() CellSize.Width=%v, CellSize.Height=%v, 期望 100, 80",
			grid.CellSize.Width, grid.CellSize.Height)
	}
	if grid.Gap.X != 10 || grid.Gap.Y != 15 {
		t.Errorf("NewGrid() Gap.X=%v, Gap.Y=%v, 期望 10, 15", grid.Gap.X, grid.Gap.Y)
	}
	if grid.X != 20 || grid.Y != 30 {
		t.Errorf("NewGrid() X=%v, Y=%v, 期望 20, 30", grid.X, grid.Y)
	}
}

func TestGrid_GetCell(t *testing.T) {
	cellSize := Size{Width: 100, Height: 80}
	grid := NewGrid(4, 3, cellSize, Point{X: 10, Y: 15}, 20, 30)

	cell := grid.GetCell(2, 1)
	if cell == nil {
		t.Fatal("GetCell(2, 1) 返回 nil")
	}

	expectedX := 20.0 + 2*(100+10)
	expectedY := 30.0 + 1*(80+15)

	if math.Abs(cell.X-expectedX) > 0.0001 || math.Abs(cell.Y-expectedY) > 0.0001 {
		t.Errorf("GetCell(2,1) = (%.2f, %.2f), 期望 (%.2f, %.2f)",
			cell.X, cell.Y, expectedX, expectedY)
	}

	if cell.Width != 100 || cell.Height != 80 {
		t.Errorf("GetCell(2,1) 尺寸 = (%.2f, %.2f), 期望 (100, 80)", cell.Width, cell.Height)
	}

	if grid.GetCell(-1, 0) != nil {
		t.Error("GetCell(-1, 0) 应该返回 nil")
	}
	if grid.GetCell(4, 0) != nil {
		t.Error("GetCell(4, 0) 应该返回 nil")
	}
	if grid.GetCell(0, -1) != nil {
		t.Error("GetCell(0, -1) 应该返回 nil")
	}
	if grid.GetCell(0, 3) != nil {
		t.Error("GetCell(0, 3) 应该返回 nil")
	}
}

func TestGrid_GetAllCells(t *testing.T) {
	cellSize := Size{Width: 100, Height: 80}
	grid := NewGrid(4, 3, cellSize, Point{X: 10, Y: 15}, 20, 30)

	cells := grid.GetAllCells()
	if len(cells) != 3 {
		t.Errorf("GetAllCells() 行数 = %v, 期望 3", len(cells))
	}
	if len(cells[0]) != 4 {
		t.Errorf("GetAllCells() 列数 = %v, 期望 4", len(cells[0]))
	}

	for r := 0; r < 3; r++ {
		for c := 0; c < 4; c++ {
			if cells[r][c].Width != 100 || cells[r][c].Height != 80 {
				t.Errorf("Cell(%d,%d) 尺寸 = (%.2f, %.2f), 期望 (100, 80)",
					c, r, cells[r][c].Width, cells[r][c].Height)
			}
		}
	}
}

func TestGrid_GetAllCellsFlat(t *testing.T) {
	cellSize := Size{Width: 100, Height: 80}
	grid := NewGrid(4, 3, cellSize, Point{X: 10, Y: 15}, 20, 30)

	cells := grid.GetAllCellsFlat()
	if len(cells) != 12 {
		t.Errorf("GetAllCellsFlat() 长度 = %v, 期望 12", len(cells))
	}
}

func TestGrid_TotalWidth(t *testing.T) {
	cellSize := Size{Width: 100, Height: 80}
	grid := NewGrid(4, 3, cellSize, Point{X: 10, Y: 15}, 20, 30)
	expected := 4*100 + 3*10
	if math.Abs(grid.TotalWidth()-float64(expected)) > 0.0001 {
		t.Errorf("TotalWidth() = %v, 期望 %v", grid.TotalWidth(), expected)
	}
}

func TestGrid_TotalHeight(t *testing.T) {
	cellSize := Size{Width: 100, Height: 80}
	grid := NewGrid(4, 3, cellSize, Point{X: 10, Y: 15}, 20, 30)
	expected := 3*80 + 2*15
	if math.Abs(grid.TotalHeight()-float64(expected)) > 0.0001 {
		t.Errorf("TotalHeight() = %v, 期望 %v", grid.TotalHeight(), expected)
	}
}

func TestGrid_GetBounds(t *testing.T) {
	cellSize := Size{Width: 100, Height: 80}
	grid := NewGrid(4, 3, cellSize, Point{X: 10, Y: 15}, 20, 30)
	bounds := grid.GetBounds()

	if bounds.X != 20 || bounds.Y != 30 {
		t.Errorf("GetBounds() 起始 = (%v, %v), 期望 (20, 30)", bounds.X, bounds.Y)
	}
	if bounds.Width != grid.TotalWidth() || bounds.Height != grid.TotalHeight() {
		t.Errorf("GetBounds() 尺寸 = (%v, %v), 期望 (%v, %v)",
			bounds.Width, bounds.Height, grid.TotalWidth(), grid.TotalHeight())
	}
}

func TestGrid_FindCell(t *testing.T) {
	cellSize := Size{Width: 100, Height: 80}
	grid := NewGrid(4, 3, cellSize, Point{X: 10, Y: 15}, 20, 30)

	// 测试在 Cell 内的点 (col=1, row=1 的范围内)
	// Cell(1,1): x=130, y=125, w=100, h=80
	cell := grid.FindCell(160, 145)
	if cell == nil {
		t.Error("FindCell(160, 145) 应该返回 Cell(1,1)")
	}

	// 测试在间隙的点 (x=120 在 col=1 和 col=2 之间的间隙)
	cell = grid.FindCell(125, 150) // 在间隙中
	if cell != nil {
		t.Errorf("FindCell(125, 150) 应该返回 nil, 返回了 Cell")
	}

	// 测试在网格外的点
	cell = grid.FindCell(0, 0)
	if cell != nil {
		t.Error("FindCell(0, 0) 应该返回 nil")
	}
}

func TestGrid_Move(t *testing.T) {
	cellSize := Size{Width: 100, Height: 80}
	grid := NewGrid(4, 3, cellSize, Point{X: 10, Y: 15}, 20, 30)
	grid.Move(50, 60)

	if grid.X != 70 || grid.Y != 90 {
		t.Errorf("Move(50, 60) 后 = (%v, %v), 期望 (70, 90)", grid.X, grid.Y)
	}
}

func TestGrid_Clone(t *testing.T) {
	cellSize := Size{Width: 100, Height: 80}
	grid := NewGrid(4, 3, cellSize, Point{X: 10, Y: 15}, 20, 30)
	clone := grid.Clone()

	if clone.Cols != grid.Cols || clone.Rows != grid.Rows ||
		clone.CellSize.Width != grid.CellSize.Width ||
		clone.CellSize.Height != grid.CellSize.Height ||
		clone.Gap.X != grid.Gap.X || clone.Gap.Y != grid.Gap.Y ||
		clone.X != grid.X || clone.Y != grid.Y {
		t.Error("Clone() 与原始不匹配")
	}

	clone.Move(100, 100)
	if grid.X == clone.X {
		t.Error("修改克隆影响原始")
	}
}
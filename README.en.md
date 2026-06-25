# Pika - Lightweight Layout Calculation Library

[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)](https://golang.org/)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

Pika is a lightweight layout calculation library based on [Capo](https://github.com/YMC-GitHub/capo), providing Viewport, Grid, and Cell management, along with Alignment and Focus functionality.

## 📖 Relationship with Sister Libraries

Pika is one of three core libraries in the YMC-GitHub ecosystem. They have distinct responsibilities and work together seamlessly:

| Library | Positioning | Dependency | Core Functionality |
| :--- | :--- | :--- | :--- |
| **[Capo](https://github.com/YMC-GitHub/capo)** | **CSS Value Calculation Engine** | None | Parses and evaluates **string expressions** containing `px`, `%`, `rem`, `em` (e.g., `"50%+10px"`) |
| **Pika** | **Layout Calculation Library** | **Capo** | Provides **Viewport, Grid, Cell** layout concepts for **structured position, alignment, and size** calculations |
| **[Spatial](https://github.com/YMC-GitHub/spatial)** | **2D Spatial Computation Foundation** | None | Offers comprehensive geometry and spatial analysis capabilities: **Point, Cell, Circle, Polygon, Transform**, etc. |

**In short:**
*   Need to **calculate a CSS expression value**? Use **Capo**.
*   Need to **calculate element positions within a viewport or grid**? Use **Pika** (which internally calls Capo).
*   Need to perform **complex geometric operations (collision detection, transformations, polygon analysis)**? Use **Spatial**.

You can **combine these libraries** as needed for your project requirements.

## 📦 Installation

```bash
go get github.com/YMC-GitHub/pika
```

## 🚀 Quick Start

### Basic Usage

```go
import "github.com/YMC-GitHub/pika"

func main() {
    // Create viewport
    vp := pika.NewViewport(1200, 800)
    vp.SetFontSize(16)

    // Create grid
    cellSize := pika.Size{Width: 100, Height: 80}
    gap := pika.Point{X: 10, Y: 15}
    grid := pika.NewGrid(4, 3, cellSize, gap, 20, 30)

    // Get cell
    cell := grid.GetCell(2, 1)
    fmt.Println(cell) // Cell(x=230.00, y=125.00, w=100.00, h=80.00)
}
```

### Evaluate Expressions

```go
// Use Capo to evaluate CSS expressions
width := vp.EvalX("50%+10px")   // 610
height := vp.EvalY("50%-5px")   // 395
```

### Align Content

```go
// Align content within a Cell
contentW, contentH := 60.0, 40.0
x, y := cell.AlignContent(contentW, contentH, pika.AlignCenter)
// Center position: (250, 145)
```

### Get Focus

```go
// Get Cell focus point
focus := cell.GetFocusWithOffset("center", "middle", 10, -5)
// Focus position: (290, 160)
```

## 📚 Core Concepts

### 1. Viewport

Viewport is the layout container that manages width, height, font size, and scale.

```go
vp := pika.NewViewport(1200, 800)
vp.SetFontSize(16)
vp.SetScale(0.8)

width := vp.GetWidth()   // 960 (1200 * 0.8)
height := vp.GetHeight() // 640 (800 * 0.8)
center := vp.Center()    // (480, 320)
```

**Methods**:
- `NewViewport(width, height)` - Create a viewport
- `SetFontSize(fontSize)` - Set font size
- `SetScale(scale)` - Set scale
- `Resize(width, height)` - Resize the viewport
- `EvalX(expr)` - Evaluate X-axis expression
- `EvalY(expr)` - Evaluate Y-axis expression
- `ToPixels(value, unit)` - Convert unit to pixels

### 2. Grid

Grid is a row-column layout system that manages cell positions and sizes.

```go
cellSize := pika.Size{Width: 100, Height: 80}
gap := pika.Point{X: 10, Y: 15}
grid := pika.NewGrid(4, 3, cellSize, gap, 20, 30)

// Get information
totalWidth := grid.TotalWidth()   // 430
totalHeight := grid.TotalHeight() // 270
bounds := grid.GetBounds()        // (20, 30, 430, 270)

// Get cells
cell := grid.GetCell(2, 1)        // Column 3, Row 2
allCells := grid.GetAllCells()    // All cells
```

**Methods**:
- `NewGrid(cols, rows, cellSize, gap, x, y)` - Create a grid
- `GetCell(col, row)` - Get a cell
- `GetAllCells()` - Get all cells (2D array)
- `GetAllCellsFlat()` - Get all cells (1D array)
- `TotalWidth()` / `TotalHeight()` - Grid total size
- `GetBounds()` - Grid bounds
- `FindCell(px, py)` - Find cell containing a point
- `Move(dx, dy)` - Move the grid

### 3. Cell

Cell is the basic unit in a grid, providing position calculation and judgment methods.

```go
cell := pika.NewCell(10, 20, 100, 80)

// Positions
center := cell.Center()           // (60, 60)
left := cell.Left()               // 10
right := cell.Right()             // 110
top := cell.Top()                 // 20
bottom := cell.Bottom()           // 100

// Get specific position
pos := cell.GetPosition(pika.PosTopLeft)  // (10, 20)

// Judgments
contains := cell.Contains(50, 50)         // true
intersects := cell.Intersects(otherCell)  // true/false

// Operations
cell.Move(10, 10)       // Move
cell.Resize(20, 10)     // Resize
```

### 4. Alignment

Alignment functionality positions content within a container.

```go
// Use predefined alignment
align := pika.AlignCenter
x, y := align.Align(200, 100, 60, 40)  // (70, 30)

// Custom alignment
align := pika.NewAlignmentWithOffset("left", "top", 10, 5)
x, y := align.Align(200, 100, 60, 40)  // (10, 5)

// Align within Cell
x, y := cell.AlignContent(60, 40, pika.AlignCenter)
```

**Predefined Alignments**:
- `AlignCenter` - Center
- `AlignTopLeft` / `AlignTopCenter` / `AlignTopRight` - Top alignment
- `AlignMiddleLeft` / `AlignMiddleRight` - Middle alignment
- `AlignBottomLeft` / `AlignBottomCenter` / `AlignBottomRight` - Bottom alignment

### 5. Focus

Focus functionality retrieves specific position points within a Cell.

```go
// Default center
focus := cell.GetFocus()  // (60, 60)

// Focus with offset
focus := cell.GetFocusWithOffset("left", "top", 10, 5)  // (20, 25)

// Using config
config := pika.NewFocusConfigWithOffset("center", "middle", 10, -5)
focus := cell.GetFocusWithConfig(config)  // (70, 55)
```

## 📐 Supported Units

| Unit | Description |
|------|-------------|
| `px` | Pixels |
| `%` | Percentage |
| `rem` | Root element font size |
| `em` | Current element font size |
| `vw` | Viewport width percentage |
| `vh` | Viewport height percentage |

## 🔧 Utility Functions

```go
// Evaluate expression
result := pika.EvalExpr("50%+10px", 1000, 16)  // 510

// Unit conversion
px := pika.ToPixels(50, pika.UnitPct, 1000, 800, 16)  // 500
pxX := pika.ToPixelsX(50, pika.UnitPct, 1000, 16)     // 500
pxY := pika.ToPixelsY(50, pika.UnitPct, 800, 16)      // 400
```

## 📖 Complete Example

```go
package main

import (
    "fmt"
    "github.com/YMC-GitHub/pika"
)

func main() {
    // 1. Create viewport
    vp := pika.NewViewport(1920, 1080)
    vp.SetFontSize(16)

    // 2. Create grid (12 columns, 6 rows)
    cellW := (vp.GetWidth() - 11*20) / 12
    cellH := (vp.GetHeight() - 5*20) / 6
    grid := pika.NewGrid(12, 6, 
        pika.Size{Width: cellW, Height: cellH}, 
        pika.Point{X: 20, Y: 20}, 
        40, 40)

    // 3. Get target cell (column 6, row 3)
    cell := grid.GetCell(5, 2)

    // 4. Center align content in the cell
    contentW, contentH := 80.0, 50.0
    x, y := cell.AlignContent(contentW, contentH, pika.AlignCenter)

    // 5. Get focus (center, 10px above)
    focus := cell.GetFocusWithOffset("center", "middle", 0, -10)

    fmt.Printf("Content position: (%.2f, %.2f)\n", x, y)
    fmt.Printf("Focus position: (%.2f, %.2f)\n", focus.X, focus.Y)
}
```

## 📁 Directory Structure

```
ipkg/pika/
├── pika.go          # Main entry point
├── types.go         # Type definitions
├── utils.go         # Utility functions
├── viewport.go      # Viewport
├── grid.go          # Grid
├── cell.go          # Cell
├── align.go         # Alignment functionality
├── focus.go         # Focus functionality
└── examples/        # Example code
```

## 🤝 Dependencies

- [Capo](https://github.com/YMC-GitHub/capo) - Expression parsing engine

## 📄 License

MIT License or Apache License 2.0

## 🙏 Contributing

Issues and Pull Requests are welcome!
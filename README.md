# Pika - 轻量级布局计算库

[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)](https://golang.org/)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

Pika 是一个基于 [Capo](https://github.com/YMC-GitHub/capo) 的轻量级布局计算库，提供视口（Viewport）、网格（Grid）、单元格（Cell）管理，以及对齐（Align）和焦点（Focus）功能。

## 📖 与兄弟库的关系

Pika 是 YMC-GitHub 生态中三个核心库之一，它们分工明确，协同工作：

| 库 | 定位 | 依赖 | 核心功能 |
| :--- | :--- | :--- | :--- |
| **[Capo](https://github.com/YMC-GitHub/capo)** | **CSS 值计算引擎** | 无 | 解析和计算包含 `px`, `%`, `rem`, `em` 的**字符串表达式**（如 `"50%+10px"`） |
| **Pika** | **布局计算库** | **Capo** | 提供 **Viewport、Grid、Cell** 等布局概念，用于**位置、对齐、尺寸**的结构化计算 |
| **[Spatial](https://github.com/YMC-GitHub/spatial)** | **2D 空间计算基础库** | 无 | 提供 **Point, Cell, Circle, Polygon, Transform** 等完整几何与空间分析能力 |

**简单来说：**
*   你需要**计算一个 CSS 表达式的值**？使用 **Capo**。
*   你需要在一个**视口或网格中计算元素的位置**？使用 **Pika**（它内部会调用 Capo）。
*   你需要进行**复杂的几何运算（碰撞、变换、多边形分析）**？使用 **Spatial**。

你完全可以根据项目需求，**组合使用**这三个库。

## 📦 安装

```bash
go get github.com/YMC-GitHub/pika
```

## 🚀 快速开始

### 基础使用

```go
import "github.com/YMC-GitHub/pika"

func main() {
    // 创建视口
    vp := pika.NewViewport(1200, 800)
    vp.SetFontSize(16)

    // 创建网格
    cellSize := pika.Size{Width: 100, Height: 80}
    gap := pika.Point{X: 10, Y: 15}
    grid := pika.NewGrid(4, 3, cellSize, gap, 20, 30)

    // 获取单元格
    cell := grid.GetCell(2, 1)
    fmt.Println(cell) // Cell(x=230.00, y=125.00, w=100.00, h=80.00)
}
```

### 计算表达式

```go
// 使用 Capo 计算 CSS 表达式
width := vp.EvalX("50%+10px")   // 610
height := vp.EvalY("50%-5px")   // 395
```

### 对齐内容

```go
// 在 Cell 中对齐内容
contentW, contentH := 60.0, 40.0
x, y := cell.AlignContent(contentW, contentH, pika.AlignCenter)
// 居中位置: (250, 145)
```

### 获取焦点

```go
// 获取 Cell 焦点
focus := cell.GetFocusWithOffset("center", "middle", 10, -5)
// 焦点位置: (290, 160)
```

## 📚 核心概念

### 1. Viewport（视口）

视口是布局的容器，管理宽度、高度、字体大小和缩放。

```go
vp := pika.NewViewport(1200, 800)
vp.SetFontSize(16)
vp.SetScale(0.8)

width := vp.GetWidth()   // 960 (1200 * 0.8)
height := vp.GetHeight() // 640 (800 * 0.8)
center := vp.Center()    // (480, 320)
```

**方法**：
- `NewViewport(width, height)` - 创建视口
- `SetFontSize(fontSize)` - 设置字体大小
- `SetScale(scale)` - 设置缩放
- `Resize(width, height)` - 调整大小
- `EvalX(expr)` - 计算 X 轴表达式
- `EvalY(expr)` - 计算 Y 轴表达式
- `ToPixels(value, unit)` - 单位转像素

### 2. Grid（网格）

网格是行列布局系统，管理单元格的位置和尺寸。

```go
cellSize := pika.Size{Width: 100, Height: 80}
gap := pika.Point{X: 10, Y: 15}
grid := pika.NewGrid(4, 3, cellSize, gap, 20, 30)

// 获取信息
totalWidth := grid.TotalWidth()   // 430
totalHeight := grid.TotalHeight() // 270
bounds := grid.GetBounds()        // (20, 30, 430, 270)

// 获取单元格
cell := grid.GetCell(2, 1)        // 第3列第2行
allCells := grid.GetAllCells()    // 所有单元格
```

**方法**：
- `NewGrid(cols, rows, cellSize, gap, x, y)` - 创建网格
- `GetCell(col, row)` - 获取单元格
- `GetAllCells()` - 获取所有单元格（二维）
- `GetAllCellsFlat()` - 获取所有单元格（一维）
- `TotalWidth()` / `TotalHeight()` - 网格总尺寸
- `GetBounds()` - 网格边界
- `FindCell(px, py)` - 查找包含点的单元格
- `Move(dx, dy)` - 移动网格

### 3. Cell（单元格）

单元格是网格中的基本单元，提供位置计算和判断方法。

```go
cell := pika.NewCell(10, 20, 100, 80)

// 位置
center := cell.Center()           // (60, 60)
left := cell.Left()               // 10
right := cell.Right()             // 110
top := cell.Top()                 // 20
bottom := cell.Bottom()           // 100

// 获取指定位置
pos := cell.GetPosition(pika.PosTopLeft)  // (10, 20)

// 判断
contains := cell.Contains(50, 50)         // true
intersects := cell.Intersects(otherCell)  // true/false

// 操作
cell.Move(10, 10)       // 移动
cell.Resize(20, 10)     // 调整大小
```

### 4. Alignment（对齐）

对齐功能用于在容器中定位内容。

```go
// 使用预定义对齐
align := pika.AlignCenter
x, y := align.Align(200, 100, 60, 40)  // (70, 30)

// 自定义对齐
align := pika.NewAlignmentWithOffset("left", "top", 10, 5)
x, y := align.Align(200, 100, 60, 40)  // (10, 5)

// 在 Cell 中对齐
x, y := cell.AlignContent(60, 40, pika.AlignCenter)
```

**预定义对齐**：
- `AlignCenter` - 居中
- `AlignTopLeft` / `AlignTopCenter` / `AlignTopRight` - 上对齐
- `AlignMiddleLeft` / `AlignMiddleRight` - 中对齐
- `AlignBottomLeft` / `AlignBottomCenter` / `AlignBottomRight` - 下对齐

### 5. Focus（焦点）

焦点功能用于获取 Cell 中的特定位置点。

```go
// 默认中心
focus := cell.GetFocus()  // (60, 60)

// 带偏移的焦点
focus := cell.GetFocusWithOffset("left", "top", 10, 5)  // (20, 25)

// 使用配置
config := pika.NewFocusConfigWithOffset("center", "middle", 10, -5)
focus := cell.GetFocusWithConfig(config)  // (70, 55)
```

## 📐 支持的单位

| 单位 | 说明 |
|------|------|
| `px` | 像素 |
| `%` | 百分比 |
| `rem` | 根字体大小 |
| `em` | 当前字体大小 |
| `vw` | 视口宽度百分比 |
| `vh` | 视口高度百分比 |

## 🔧 工具函数

```go
// 计算表达式
result := pika.EvalExpr("50%+10px", 1000, 16)  // 510

// 单位转换
px := pika.ToPixels(50, pika.UnitPct, 1000, 800, 16)  // 500
pxX := pika.ToPixelsX(50, pika.UnitPct, 1000, 16)     // 500
pxY := pika.ToPixelsY(50, pika.UnitPct, 800, 16)      // 400
```

## 📖 完整示例

```go
package main

import (
    "fmt"
    "github.com/YMC-GitHub/pika"
)

func main() {
    // 1. 创建视口
    vp := pika.NewViewport(1920, 1080)
    vp.SetFontSize(16)

    // 2. 创建网格（12列6行）
    cellW := (vp.GetWidth() - 11*20) / 12
    cellH := (vp.GetHeight() - 5*20) / 6
    grid := pika.NewGrid(12, 6, 
        pika.Size{Width: cellW, Height: cellH}, 
        pika.Point{X: 20, Y: 20}, 
        40, 40)

    // 3. 获取目标单元格（第6列第3行）
    cell := grid.GetCell(5, 2)

    // 4. 在单元格中居中对齐内容
    contentW, contentH := 80.0, 50.0
    x, y := cell.AlignContent(contentW, contentH, pika.AlignCenter)

    // 5. 获取焦点（中心偏上10px）
    focus := cell.GetFocusWithOffset("center", "middle", 0, -10)

    fmt.Printf("内容位置: (%.2f, %.2f)\n", x, y)
    fmt.Printf("焦点位置: (%.2f, %.2f)\n", focus.X, focus.Y)
}
```

## 📁 目录结构

```
ipkg/pika/
├── pika.go          # 主入口
├── types.go         # 类型定义
├── utils.go         # 工具函数
├── viewport.go      # 视口
├── grid.go          # 网格
├── cell.go          # 单元格
├── align.go         # 对齐功能
├── focus.go         # 焦点功能
└── examples/        # 示例代码
```

## 🤝 依赖

- [Capo](https://github.com/YMC-GitHub/capo) - 表达式解析引擎

## 📄 License

MIT License Or Apache License 2.0

## 🙏 贡献

欢迎提交 Issue 和 Pull Request！
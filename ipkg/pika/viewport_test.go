// ipkg/pika/viewport_test.go
package pika

import (
	"math"
	"testing"
)

func TestNewViewport(t *testing.T) {
	vp := NewViewport(1200, 800)
	if vp.Width != 1200 || vp.Height != 800 {
		t.Errorf("NewViewport(1200, 800) = (%v, %v), 期望 (1200, 800)", vp.Width, vp.Height)
	}
	if vp.FontSize != 16 {
		t.Errorf("默认字体大小 = %v, 期望 16", vp.FontSize)
	}
	if vp.Scale != 1.0 {
		t.Errorf("默认缩放 = %v, 期望 1.0", vp.Scale)
	}
}

func TestViewport_SetFontSize(t *testing.T) {
	vp := NewViewport(1200, 800)
	vp.SetFontSize(20)
	if vp.FontSize != 20 {
		t.Errorf("SetFontSize(20) 后 FontSize = %v, 期望 20", vp.FontSize)
	}
}

func TestViewport_SetScale(t *testing.T) {
	vp := NewViewport(1200, 800)
	vp.SetScale(0.8)
	if vp.Scale != 0.8 {
		t.Errorf("SetScale(0.8) 后 Scale = %v, 期望 0.8", vp.Scale)
	}
}

func TestViewport_GetWidth(t *testing.T) {
	vp := NewViewport(1200, 800)
	if vp.GetWidth() != 1200 {
		t.Errorf("GetWidth() = %v, 期望 1200", vp.GetWidth())
	}
	
	vp.SetScale(0.5)
	if vp.GetWidth() != 600 {
		t.Errorf("缩放后 GetWidth() = %v, 期望 600", vp.GetWidth())
	}
}

func TestViewport_GetHeight(t *testing.T) {
	vp := NewViewport(1200, 800)
	if vp.GetHeight() != 800 {
		t.Errorf("GetHeight() = %v, 期望 800", vp.GetHeight())
	}
	
	vp.SetScale(0.5)
	if vp.GetHeight() != 400 {
		t.Errorf("缩放后 GetHeight() = %v, 期望 400", vp.GetHeight())
	}
}

func TestViewport_Center(t *testing.T) {
	vp := NewViewport(1200, 800)
	center := vp.Center()
	if center.X != 600 || center.Y != 400 {
		t.Errorf("Center() = (%v, %v), 期望 (600, 400)", center.X, center.Y)
	}
}

func TestViewport_Resize(t *testing.T) {
	vp := NewViewport(1200, 800)
	vp.Resize(1024, 768)
	if vp.Width != 1024 || vp.Height != 768 {
		t.Errorf("Resize(1024, 768) 后 = (%v, %v), 期望 (1024, 768)", vp.Width, vp.Height)
	}
}

func TestViewport_EvalX(t *testing.T) {
	vp := NewViewport(1200, 800)
	vp.SetFontSize(16)
	
	result := vp.EvalX("50%+10px")
	if math.Abs(result-610) > 0.0001 {
		t.Errorf("EvalX(50%%+10px) = %v, 期望 610", result)
	}
}

func TestViewport_EvalY(t *testing.T) {
	vp := NewViewport(1200, 800)
	vp.SetFontSize(16)
	
	result := vp.EvalY("50%-10px")
	if math.Abs(result-390) > 0.0001 {
		t.Errorf("EvalY(50%%-10px) = %v, 期望 390", result)
	}
}

func TestViewport_ToPixels(t *testing.T) {
	vp := NewViewport(1200, 800)
	vp.SetFontSize(16)
	
	result := vp.ToPixels(50, UnitPct)
	if math.Abs(result-600) > 0.0001 {
		t.Errorf("ToPixels(50, %%) = %v, 期望 600", result)
	}
}

func TestViewport_Clone(t *testing.T) {
	vp := NewViewport(1200, 800)
	vp.SetFontSize(20)
	vp.SetScale(0.8)
	
	clone := vp.Clone()
	if clone.Width != vp.Width || clone.Height != vp.Height ||
		clone.FontSize != vp.FontSize || clone.Scale != vp.Scale {
		t.Errorf("Clone() 与原始不匹配")
	}
	
	// 修改克隆不影响原始
	clone.Resize(100, 100)
	if vp.Width == clone.Width {
		t.Errorf("修改克隆影响原始")
	}
}
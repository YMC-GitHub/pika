// ipkg/pika/types_test.go
package pika

import (
	"testing"
)

func TestNewPoint(t *testing.T) {
	p := NewPoint(10.5, 20.3)
	if p.X != 10.5 || p.Y != 20.3 {
		t.Errorf("NewPoint(10.5, 20.3) = (%v, %v), 期望 (10.5, 20.3)", p.X, p.Y)
	}
}

func TestNewSize(t *testing.T) {
	s := NewSize(100, 200)
	if s.Width != 100 || s.Height != 200 {
		t.Errorf("NewSize(100, 200) = (%v, %v), 期望 (100, 200)", s.Width, s.Height)
	}
}

func TestNewRect(t *testing.T) {
	r := NewRect(10, 20, 100, 200)
	if r.X != 10 || r.Y != 20 || r.Width != 100 || r.Height != 200 {
		t.Errorf("NewRect(10, 20, 100, 200) = (%v, %v, %v, %v), 期望 (10, 20, 100, 200)",
			r.X, r.Y, r.Width, r.Height)
	}
}

func TestNewPadding(t *testing.T) {
	p := NewPadding(10, 20, 30, 40)
	if p.Top != 10 || p.Right != 20 || p.Bottom != 30 || p.Left != 40 {
		t.Errorf("NewPadding(10, 20, 30, 40) = (%v, %v, %v, %v), 期望 (10, 20, 30, 40)",
			p.Top, p.Right, p.Bottom, p.Left)
	}
}

func TestNewPaddingSame(t *testing.T) {
	p := NewPaddingSame(15)
	if p.Top != 15 || p.Right != 15 || p.Bottom != 15 || p.Left != 15 {
		t.Errorf("NewPaddingSame(15) = (%v, %v, %v, %v), 期望 (15, 15, 15, 15)",
			p.Top, p.Right, p.Bottom, p.Left)
	}
}
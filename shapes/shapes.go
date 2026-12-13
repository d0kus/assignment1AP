package shapes

import (
	"fmt"
	"math"
)

type Shape interface {
	Area() float64
	Perimeter() float64
}

type Rectangle struct {
	Width, Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

type Square struct {
	Side float64
}

func (s Square) Area() float64 {
	return s.Side * s.Side
}

func (s Square) Perimeter() float64 {
	return 4 * s.Side
}

type Triangle struct {
	SideA, SideB, SideC float64
}

func (t Triangle) Area() float64 {
	s := t.Perimeter() / 2
	return math.Sqrt(s * (s - t.SideA) * (s - t.SideB) * (s - t.SideC))
}

func (t Triangle) Perimeter() float64 {
	return t.SideA + t.SideB + t.SideC
}

func shapeName(s Shape) string {
	switch s.(type) {
	case Square:
		return "Square"
	case Rectangle:
		return "Rectangle"
	case Circle:
		return "Circle"
	case Triangle:
		return "Triangle"
	default:
		return "Unknown"
	}
}

func Run() {
	rectangle := Rectangle{Width: 6, Height: 3}
	circle := Circle{Radius: 5}
	square := Square{Side: 4}
	triangle := Triangle{SideA: 3, SideB: 4, SideC: 5}

	list := []Shape{rectangle, circle, square, triangle}

	for _, s := range list {
		fmt.Printf("%-10s area: %.2f  perimeter: %.2f\n", shapeName(s), s.Area(), s.Perimeter())
	}
}

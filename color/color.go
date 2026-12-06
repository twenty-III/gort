package color

import (
	"errors"
	"math"
)

type Color struct {
	R, G, B float64
}

func RGB(r, g, b float64) Color {
	return Color{R: r, G: g, B: b}
}

func (c Color) Validate() error {
	if !validChannel(c.R) || !validChannel(c.G) || !validChannel(c.B) {
		return errors.New("color channels must be finite and >= 0")
	}
	return nil
}

func (c Color) Add(o Color) Color {
	return RGB(c.R+o.R, c.G+o.G, c.B+o.B)
}

func (c Color) Dot(o Color) Color {
	return RGB(c.R*o.R, c.G*o.G, c.B*o.B)
}

func (c Color) Scale(f float64) Color {
	return RGB(f*c.R, f*c.G, f*c.B)
}

func (c Color) Lerp(to Color, t float64) Color {
	return c.Scale(1 - t).Add(to.Scale(t))
}

func (c Color) ToneMap() Color {
	return RGB(reinhard(c.R), reinhard(c.G), reinhard(c.B))
}

func (c Color) Gamma() Color {
	return RGB(math.Sqrt(c.R), math.Sqrt(c.G), math.Sqrt(c.B))
}

func reinhard(v float64) float64 {
	return v / (1 + v)
}

func validChannel(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0) && v >= 0
}

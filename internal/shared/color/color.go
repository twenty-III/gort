package color

type Color struct {
	R, G, B float64
}

func New(r, g, b float64) Color {
	return Color{R: r, G: g, B: b}
}

func (c Color) Add(o Color) Color {
	return New(c.R+o.R, c.G+o.G, c.B+o.B)
}

func (c Color) Scale(f float64) Color {
	return New(f*c.R, f*c.G, f*c.B)
}

func (c Color) Lerp(to Color, t float64) Color {
	return c.Scale(1 - t).Add(to.Scale(t))
}

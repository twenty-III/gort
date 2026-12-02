package camera

import "github.com/twenty-III/gort/domain/geom"

type Option func(*Camera)

func WithFocus(f float64) Option {
	return func(c *Camera) {
		c.Focus = f
	}
}

func WithHeight(h float64) Option {
	return func(c *Camera) {
		c.Height = h
	}
}

func WithPosition(pos geom.Point3) Option {
	return func(c *Camera) {
		c.Position = pos
	}
}

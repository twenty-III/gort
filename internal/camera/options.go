package camera

import "github.com/twenty-III/gort/internal/geom"

type Option func(*Camera)

func WithPosition(pos geom.Point3) Option {
	return func(c *Camera) {
		c.position = pos
	}
}

func WithFocus(focus float64) Option {
	return func(c *Camera) {
		c.focus = focus
	}
}

func WithVFov(vfov float64) Option {
	return func(c *Camera) {
		c.vfov = vfov
	}
}

package camera

import "github.com/twenty-III/gort/internal/geom"

type Option func(*Camera)

func WithLookFrom(lf geom.Point3) Option {
	return func(c *Camera) {
		c.lookFrom = lf
	}
}

func WithLookAt(la geom.Point3) Option {
	return func(c *Camera) {
		c.lookAt = la
	}
}

func WithVFov(vfov float64) Option {
	return func(c *Camera) {
		c.vFov = vfov
	}
}

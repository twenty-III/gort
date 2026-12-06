package camera

import (
	"errors"
	"math"
)

func (c *Camera) Update(opts ...Option) error {
	next := *c

	for _, opt := range opts {
		opt(&next)
	}

	if err := next.validate(); err != nil {
		return err
	}

	*c = next

	return nil
}

func (c *Camera) validate() error {
	if err := c.position.Validate(); err != nil {
		return errors.New("camera " + err.Error())
	}

	if math.IsNaN(c.focus) || math.IsInf(c.focus, 0) || c.focus <= 0 {
		return errors.New("camera focus must be finite and > 0")
	}

	if math.IsNaN(c.vfov) || c.vfov <= 0 || c.vfov >= 180 {
		return errors.New("camera vfov must be in (0, 180)")
	}

	return nil
}

package render

import (
	"errors"
	"fmt"
	"math"
	"os"
	"strings"

	"github.com/twenty-III/gort/camera"
	"github.com/twenty-III/gort/color"
	"github.com/twenty-III/gort/geom"
	"github.com/twenty-III/gort/render/sampler"
	"github.com/twenty-III/gort/world"
)

type Render struct {
	width      int
	height     int
	sampler    sampler.Sampler
	onProgress func(done, total int)
}

func New(opts ...Option) (*Render, error) {
	r := &Render{
		width:      1920,
		height:     1080,
		sampler:    sampler.NewStratified(5),
		onProgress: defaultProgress,
	}

	if err := r.Apply(opts...); err != nil {
		return nil, err
	}

	return r, nil
}

func (r *Render) Apply(opts ...Option) error {
	if r == nil {
		return errors.New("render cannot be nil")
	}

	next := *r

	for _, opt := range opts {
		if opt != nil {
			opt(&next)
		}
	}

	if err := next.validate(); err != nil {
		return err
	}

	*r = next

	return nil
}

func (r *Render) Render(w *world.World, c *camera.Camera) *Image {
	if r == nil || c == nil || r.validate() != nil {
		return NewImage(0, 0)
	}

	img := NewImage(r.width, r.height)
	vp := c.View(r.width, r.height)

	eval := func(ox, oy float64) color.Color {
		return rayColor(vp.Ray(ox, oy), w)
	}

	for y := range r.height {
		for x := range r.width {
			img.Set(x, y, r.sampler.Sample(x, y, eval))
		}
		if r.onProgress != nil {
			r.onProgress(y+1, r.height)
		}
	}

	return img
}

func (r *Render) validate() error {
	if r == nil {
		return errors.New("render cannot be nil")
	}

	if r.width <= 0 || r.height <= 0 {
		return errors.New("render size must be > 0")
	}

	if r.sampler == nil {
		return errors.New("render sampler cannot be nil")
	}

	if err := r.sampler.Validate(); err != nil {
		return err
	}

	return nil
}

func rayColor(ray geom.Ray, w *world.World) color.Color {
	if hr, ok := w.Hit(ray, geom.NewInterval(0.001, math.Inf(1))); ok {
		return color.RGB(hr.Normal.X+1, hr.Normal.Y+1, hr.Normal.Z+1).Scale(0.5)
	}

	return w.Background(ray)
}

func defaultProgress(done, total int) {
	if total <= 0 {
		return
	}
	const barWidth = 30
	filled := done * barWidth / total
	pct := done * 100 / total
	bar := strings.Repeat("=", filled) + strings.Repeat(" ", barWidth-filled)
	fmt.Fprintf(os.Stderr, "\r[%s] %3d%% (%d/%d)", bar, pct, done, total)
	if done == total {
		fmt.Fprintln(os.Stderr)
	}
}

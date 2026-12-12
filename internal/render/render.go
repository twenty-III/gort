package render

import (
	"math"
	"math/rand/v2"
	"runtime"
	"sync"
	"sync/atomic"

	"github.com/twenty-III/gort/internal/camera"
	"github.com/twenty-III/gort/internal/color"
	"github.com/twenty-III/gort/internal/geom"
	"github.com/twenty-III/gort/internal/world"
)

type Render struct {
	width      int
	height     int
	sampleGrid int
	maxDepth   int
	workers    int
}

func New(opts ...Option) *Render {
	r := &Render{
		width:      1920,
		height:     1080,
		sampleGrid: 1,
		maxDepth:   4,
		workers:    runtime.GOMAXPROCS(0),
	}

	r.Update(opts...)

	return r
}

func (r *Render) Update(opts ...Option) {
	for _, opt := range opts {
		opt(r)
	}
}

func (r *Render) Render(w *world.World, c *camera.Camera) *Image {
	img := NewImage(r.width, r.height)
	vp := c.View(r.width, r.height)

	eval := func(ox, oy float64) color.Color {
		return rayColor(vp.Ray(ox, oy), w, r.maxDepth)
	}

	var nextRow atomic.Int64
	var wg sync.WaitGroup

	for range r.workers {
		wg.Go(func() {
			for {
				y := int(nextRow.Add(1) - 1)
				if y >= r.height {
					return
				}

				for x := range r.width {
					img.Set(x, y, samplePixel(x, y, r.sampleGrid, eval))
				}
			}
		})
	}
	wg.Wait()

	return img
}

func rayColor(r geom.Ray, w *world.World, mDepth int) color.Color {
	att := color.White
	hitRange := geom.NewInterval(0.000001, math.Inf(1))

	for range mDepth {
		sf, ok := w.Intersect(r, hitRange)
		if !ok {
			return w.Background(r).Dot(att)
		}

		sr, ok := sf.Scatter(r)
		if !ok {
			return color.Black
		}

		r = sr.ScatteredRay
		att = att.Dot(sr.Attenuation)
	}

	return color.Black
}

func samplePixel(x, y, grid int, eval func(ox, oy float64) color.Color) color.Color {
	inv := 1 / float64(grid)
	sum := color.Black

	for sy := range grid {
		for sx := range grid {
			ox := float64(x) - 0.5 + (float64(sx)+rand.Float64())*inv
			oy := float64(y) - 0.5 + (float64(sy)+rand.Float64())*inv
			sum = sum.Add(eval(ox, oy))
		}
	}

	return sum.Scale(inv * inv)
}

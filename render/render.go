package render

import (
	"math"
	"math/rand/v2"
	"runtime"
	"sync"
	"sync/atomic"

	"github.com/twenty-III/gort/camera"
	"github.com/twenty-III/gort/color"
	"github.com/twenty-III/gort/geom"
	"github.com/twenty-III/gort/world"
)

type Render struct {
	width      int
	height     int
	sampleGrid int
	maxDepth   int
	workers    int
}

func New(opts ...Option) (*Render, error) {
	r := &Render{
		width:      1920,
		height:     1080,
		sampleGrid: 1,
		maxDepth:   4,
		workers:    runtime.GOMAXPROCS(0),
	}

	if err := r.Update(opts...); err != nil {
		return nil, err
	}

	return r, nil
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

func rayColor(ray geom.Ray, w *world.World, mDepth int) color.Color {
	scale := 1.0
	const att = 0.25
	hitRange := geom.NewInterval(0.001, math.Inf(1))

	for range mDepth {
		hr, ok := w.Hit(ray, hitRange)
		if !ok {
			break
		}

		ray = geom.NewRay(ray.At(hr.T), geom.RandomHemiUnitVec3(hr.Normal))
		scale *= att
	}

	return w.Background(ray).Scale(scale)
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

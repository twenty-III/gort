package render

import (
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"runtime"
	"strings"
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
}

func New(opts ...Option) (*Render, error) {
	r := &Render{
		width:      1920,
		height:     1080,
		sampleGrid: 1,
		maxDepth:   4,
	}

	if err := r.Update(opts...); err != nil {
		return nil, err
	}

	return r, nil
}

func (r *Render) Update(opts ...Option) error {
	next := *r

	for _, opt := range opts {
		opt(&next)
	}

	if err := next.validate(); err != nil {
		return err
	}

	*r = next

	return nil
}

func (r *Render) Render(w *world.World, c *camera.Camera) *Image {
	img := NewImage(r.width, r.height)
	vp := c.View(r.width, r.height)

	eval := func(ox, oy float64) color.Color {
		return rayColor(vp.Ray(ox, oy), w, r.maxDepth)
	}

	workers := min(runtime.GOMAXPROCS(0), r.height)
	var nextRow atomic.Int64
	var doneRows int
	var progMu sync.Mutex
	var wg sync.WaitGroup

	for range workers {
		wg.Go(func() {
			for {
				y := int(nextRow.Add(1) - 1)
				if y >= r.height {
					return
				}

				for x := range r.width {
					img.Set(x, y, samplePixel(x, y, r.sampleGrid, eval))
				}

				progMu.Lock()
				doneRows++
				printProgress(doneRows, r.height)
				progMu.Unlock()
			}
		})
	}
	wg.Wait()

	return img
}

func (r *Render) validate() error {
	if r.width <= 0 || r.height <= 0 {
		return errors.New("render size must be > 0")
	}

	if r.sampleGrid < 1 {
		return errors.New("sample grid must be >= 1")
	}

	if r.maxDepth <= 0 {
		return errors.New("max depth must be > 0")
	}

	return nil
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

func printProgress(done, total int) {
	const barWidth = 50
	filled := done * barWidth / total
	pct := done * 100 / total
	bar := strings.Repeat("=", filled) + strings.Repeat(" ", barWidth-filled)
	fmt.Fprintf(os.Stderr, "\rRendering: [%s] %3d%%", bar, pct)
	if done == total {
		fmt.Fprintln(os.Stderr)
	}
}

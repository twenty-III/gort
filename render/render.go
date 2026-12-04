package render

import (
	"errors"
	"fmt"
	"math"
	"os"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"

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
	workers    int
	maxDepth   int
}

func New(opts ...Option) (*Render, error) {
	r := &Render{
		width:      1920,
		height:     1080,
		sampler:    sampler.NewNoAA(),
		onProgress: defaultProgress,
		workers:    runtime.GOMAXPROCS(0),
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
	img := NewImage(r.width, r.height)
	vp := c.View(r.width, r.height)

	eval := func(ox, oy float64) color.Color {
		return rayColor(vp.Ray(ox, oy), w, r.maxDepth)
	}

	workers := min(r.workers, r.height)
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
					img.Set(x, y, r.sampler.Sample(x, y, eval))
				}

				if r.onProgress != nil {
					progMu.Lock()
					doneRows++
					r.onProgress(doneRows, r.height)
					progMu.Unlock()
				}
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

	if r.sampler == nil {
		return errors.New("render sampler cannot be nil")
	}

	if err := r.sampler.Validate(); err != nil {
		return err
	}

	if r.workers <= 0 {
		return errors.New("workers size must be > 0")
	}

	if r.maxDepth < 0 {
		return errors.New("max depth must be >= 0")
	}

	return nil
}

func rayColor(ray geom.Ray, w *world.World, mDepth int) color.Color {
	if mDepth > 0 {
		if hr, ok := w.Hit(ray, geom.NewInterval(0, math.Inf(1))); ok {
			return rayColor(geom.NewRay(ray.At(hr.T), geom.RandomHemiUnitVec3(hr.Normal)), w, mDepth-1)
		}
	}

	return w.Background(ray)
}

func defaultProgress(done, total int) {
	const barWidth = 50
	filled := done * barWidth / total
	pct := done * 100 / total
	bar := strings.Repeat("=", filled) + strings.Repeat(" ", barWidth-filled)
	fmt.Fprintf(os.Stderr, "\rRendering: [%s] %3d%%", bar, pct)
	if done == total {
		fmt.Fprintln(os.Stderr)
	}
}

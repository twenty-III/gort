package background

import (
	"math"

	"github.com/twenty-III/gort/color"
	"github.com/twenty-III/gort/geom"
)

var (
	skySunDir     = geom.NewVec3(0.5, 0.45, -0.75).Norm()
	sunsetSunDir  = geom.NewVec3(0.35, 0.14, -0.93).Norm()
	synthSunDir   = geom.NewVec3(0, 0.22, -1).Norm()
	studioKeyDir  = geom.NewVec3(0.45, 0.78, -0.43).Norm()
	studioFillDir = geom.NewVec3(-0.75, 0.25, -0.61).Norm()
)

type BackgroundFunc func(ray geom.Ray) color.Color

func Solid(c color.Color) BackgroundFunc {
	return func(geom.Ray) color.Color {
		return c
	}
}

func Gradient(bottom, top color.Color) BackgroundFunc {
	return func(ray geom.Ray) color.Color {
		t := geom.Clamp01(0.5 * (ray.Direction.Norm().Y + 1))
		return bottom.Lerp(top, t)
	}
}

func Sky() BackgroundFunc {
	horizon := color.White.Scale(2.5)
	zenith := color.SkyBlue.Scale(2.8)
	haloClr := color.RGB(1.0, 0.90, 0.70)
	sunClr := color.RGB(1.0, 0.96, 0.85)

	return func(ray geom.Ray) color.Color {
		d := ray.Direction.Norm()
		base := horizon.Lerp(zenith, 0.5*(d.Y+1))

		halo, disc := sunGlow(d, skySunDir, 16, 0.996, 0.999)
		return base.Add(haloClr.Scale(1.8 * halo)).Add(sunClr.Scale(10.0 * disc))
	}
}

func Sunset() BackgroundFunc {
	zenith := color.RGB(0.10, 0.07, 0.28).Scale(1.4)
	mid := color.RGB(0.84, 0.28, 0.36).Scale(1.8)
	horizon := color.RGB(1.0, 0.58, 0.20).Scale(2.8)
	ground := color.RGB(0.06, 0.04, 0.10)
	haloClr := color.RGB(1.0, 0.50, 0.15)
	sunClr := color.RGB(1.0, 0.85, 0.55)

	return func(ray geom.Ray) color.Color {
		d := ray.Direction.Norm()

		var base color.Color
		if d.Y >= 0 {
			base = horizon.Lerp(mid, geom.SmoothStep(0, 0.35, d.Y)).
				Lerp(zenith, geom.SmoothStep(0.35, 1.0, d.Y))
		} else {
			base = horizon.Lerp(ground, geom.SmoothStep(0, 0.35, -d.Y))
		}

		halo, disc := sunGlow(d, sunsetSunDir, 10, 0.995, 0.999)
		if d.Y < 0 {
			disc = 0
		}

		return base.Add(haloClr.Scale(2.5 * halo)).Add(sunClr.Scale(10.0 * disc))
	}
}

func Twilight() BackgroundFunc {
	zenith := color.RGB(0.04, 0.06, 0.22)
	indigo := color.RGB(0.30, 0.14, 0.58)
	horizonGlow := color.RGB(1.0, 0.36, 0.52)
	nadir := color.RGB(0.04, 0.03, 0.09)

	return func(ray geom.Ray) color.Color {
		d := ray.Direction.Norm()
		t := 0.5 * (d.Y + 1)
		base := nadir.Lerp(indigo, geom.SmoothStep(0.0, 0.55, t)).
			Lerp(zenith, geom.SmoothStep(0.55, 1.0, t))

		band := math.Exp(-18 * d.Y * d.Y)
		return base.Add(horizonGlow.Scale(2.2 * band))
	}
}

func Aurora() BackgroundFunc {
	zenith := color.RGB(0.01, 0.025, 0.06)
	horizon := color.RGB(0.03, 0.08, 0.14)
	emerald := color.RGB(0.10, 0.95, 0.55)
	violet := color.RGB(0.45, 0.15, 0.85)

	return func(ray geom.Ray) color.Color {
		d := ray.Direction.Norm()
		base := horizon.Lerp(zenith, geom.SmoothStep(0, 0.7, max(0, d.Y)))

		if d.Y <= 0.01 {
			return base
		}

		az := math.Atan2(d.X, -d.Z)
		wave := 0.28 + 0.10*math.Sin(2.5*az+0.4) + 0.05*math.Sin(6.0*az-1.1)
		dy := d.Y - wave

		curtain := math.Exp(-140 * dy * dy)
		if dy > 0 {
			rays := 0.65 + 0.35*math.Sin(18*az+3*math.Sin(5*az))
			curtain = max(curtain, math.Exp(-14*dy)*rays)
		}

		horizonFade := geom.SmoothStep(0.01, 0.12, d.Y)
		ribbon := emerald.Lerp(violet, geom.SmoothStep(0.0, 0.30, max(0, dy)))

		return base.Add(ribbon.Scale(4.0 * curtain * horizonFade))
	}
}

func Synthwave() BackgroundFunc {
	horizonClr := color.RGB(0.85, 0.10, 0.62).Scale(1.8)
	zenith := color.RGB(0.04, 0.01, 0.16)
	glowClr := color.RGB(1.0, 0.20, 0.55)
	sunBottom := color.RGB(1.0, 0.15, 0.55).Scale(6.0)
	sunTop := color.RGB(1.0, 0.88, 0.20).Scale(6.0)
	floor := color.RGB(0.04, 0.01, 0.10)
	gridClr := color.RGB(0.0, 0.90, 1.0).Scale(5.0)

	return func(ray geom.Ray) color.Color {
		d := ray.Direction.Norm()

		if d.Y >= 0 {
			sky := horizonClr.Lerp(zenith, geom.SmoothStep(0, 0.65, d.Y))

			cos := max(0, d.Dot(synthSunDir))
			sky = sky.Add(glowClr.Scale(1.4 * math.Pow(cos, 10)))

			disc := geom.SmoothStep(0.985, 0.988, cos)
			if disc > 0 {
				sunT := geom.Clamp01((d.Y - 0.05) / 0.34)
				sunClr := sunBottom.Lerp(sunTop, sunT)
				if d.Y < 0.22 {
					disc *= geom.SmoothStep(-0.2, 0.2, math.Sin(d.Y*180))
				}
				sky = sky.Lerp(sunClr, disc)
			}

			return sky
		}

		u := d.X / -d.Y
		v := d.Z / -d.Y
		gx := math.Abs(u - math.Round(u))
		gz := math.Abs(v - math.Round(v))
		line := 1 - geom.SmoothStep(0.02, 0.06, min(gx, gz))

		ground := floor.Lerp(gridClr, line)
		return horizonClr.Lerp(ground, geom.SmoothStep(0.0, 0.14, -d.Y))
	}
}

func Studio() BackgroundFunc {
	nadir := color.RGB(0.18, 0.19, 0.23)
	zenith := color.RGB(0.45, 0.48, 0.54)
	keyClr := color.RGB(1.0, 0.96, 0.90)
	fillClr := color.RGB(0.70, 0.84, 1.0)

	return func(ray geom.Ray) color.Color {
		d := ray.Direction.Norm()
		base := nadir.Lerp(zenith, 0.5*(d.Y+1))

		key := math.Pow(max(0, d.Dot(studioKeyDir)), 12)
		fill := math.Pow(max(0, d.Dot(studioFillDir)), 8)

		return base.Add(keyClr.Scale(4.5 * key)).Add(fillClr.Scale(2.0 * fill))
	}
}

func sunGlow(d, sunDir geom.Vec3, haloPower, discEdge0, discEdge1 float64) (halo, disc float64) {
	cos := max(0, d.Dot(sunDir))
	return math.Pow(cos, haloPower), geom.SmoothStep(discEdge0, discEdge1, cos)
}

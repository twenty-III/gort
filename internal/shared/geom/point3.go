package geom

type Point3 struct {
	X, Y, Z float64
}

func Pt(x, y, z float64) Point3 {
	return Point3{X: x, Y: y, Z: z}
}

func (p Point3) Move(offset Vec3) Point3 {
	return Pt(p.X+offset.X, p.Y+offset.Y, p.Z+offset.Z)
}

func (p Point3) Sub(q Point3) Vec3 {
	return Vec(p.X-q.X, p.Y-q.Y, p.Z-q.Z)
}

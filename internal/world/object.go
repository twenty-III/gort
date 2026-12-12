package world

type Object struct {
	Shape    Shape
	Material Material
}

func NewObject(s Shape, m Material) Object {
	return Object{
		Shape:    s,
		Material: m,
	}
}

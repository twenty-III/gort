package world

import (
	"errors"
	"fmt"
)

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

func (o Object) Validate() error {
	if o.Shape == nil {
		return errors.New("object shape cannot be nil")
	}

	if err := o.Shape.Validate(); err != nil {
		return fmt.Errorf("object shape: %w", err)
	}

	if o.Material == nil {
		return errors.New("object material cannot be nil")
	}

	if err := o.Material.Validate(); err != nil {
		return fmt.Errorf("object material: %w", err)
	}

	return nil
}

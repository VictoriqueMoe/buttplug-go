package toy

import (
	"context"
	"fmt"

	"github.com/VictoriqueMoe/buttplug-go/internal/wire"
)

type (
	// Motion is something a motor can do.
	Motion string

	// Motor is one moving part of a toy.
	Motor struct {
		Motion Motion
		Label  string
		part
		span
	}
)

const (
	Vibration Motion = "Vibrate"
	Rotation  Motion = "Rotate"
	Thrusting Motion = "Oscillate"
	Squeezing Motion = "Constrict"
	Spraying  Motion = "Spray"
	Warming   Motion = "Temperature"
	Lighting  Motion = "Led"
	Position  Motion = "Position"
)

var motions = []Motion{Vibration, Rotation, Thrusting, Squeezing, Spraying, Warming, Lighting, Position}

// Drive runs the motor at a strength from 0 to 1. Below 0 runs it backwards, if it can.
func (m *Motor) Drive(ctx context.Context, strength float64) error {
	value, err := m.scale(strength)
	if err != nil {
		return err
	}

	return m.Step(ctx, value)
}

// Step runs the motor at one of its own steps, from Lowest to Highest.
func (m *Motor) Step(ctx context.Context, value int32) error {
	off := value == 0 && m.Motion != Position
	if !off && (value < m.Lowest || value > m.Highest) {
		return fmt.Errorf("step %d: %w", value, ErrStrength)
	}

	_, err := m.toy.ask(ctx, m.command(string(m.Motion), wire.Power{Value: value}))

	return err
}

func (m *Motor) scale(strength float64) (int32, error) {
	if m.Motion == Position {
		return m.place(strength)
	}

	return m.power(strength)
}

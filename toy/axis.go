package toy

import (
	"context"
	"fmt"
	"time"

	"github.com/VictoriqueMoe/buttplug-go/internal/wire"
)

type (
	// Axis is a part of a toy that can move to a position over a set time.
	Axis struct {
		Label   string
		Fastest time.Duration
		Slowest time.Duration
		part
		span
	}
)

const timedMove = "HwPositionWithDuration"

// Glide moves to a position from 0 to 1, taking the given time.
func (a *Axis) Glide(ctx context.Context, position float64, over time.Duration) error {
	value, err := a.place(position)
	if err != nil {
		return err
	}

	return a.Step(ctx, value, over)
}

// Step moves to one of the axis's own steps, taking the given time.
func (a *Axis) Step(ctx context.Context, value int32, over time.Duration) error {
	if value < a.Lowest || value > a.Highest {
		return fmt.Errorf("step %d: %w", value, ErrPosition)
	}
	if over < a.Fastest || over > a.Slowest {
		return fmt.Errorf("%v: %w", over, ErrDuration)
	}

	_, err := a.toy.ask(ctx, a.command(timedMove, wire.Power{Value: value, Duration: new(uint32(over.Milliseconds()))}))

	return err
}

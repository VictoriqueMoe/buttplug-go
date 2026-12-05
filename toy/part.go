package toy

import (
	"context"

	"github.com/VictoriqueMoe/buttplug-go/internal/wire"
)

type (
	part struct {
		Feature uint32
		toy     *Toy
		usual   Kind
	}
)

// Halt stops this part of the toy. Pass Movement or Sensing to choose what stops.
func (p part) Halt(ctx context.Context, kinds ...Kind) error {
	if len(kinds) == 0 {
		kinds = []Kind{p.usual}
	}
	inputs, outputs := wire.Scope(kinds)

	_, err := p.toy.ask(ctx, func(id uint32) wire.Request {
		return wire.Request{StopCmd: &wire.Halt{
			ID:           id,
			DeviceIndex:  new(p.toy.Slot),
			FeatureIndex: new(p.Feature),
			Inputs:       inputs,
			Outputs:      outputs,
		}}
	})

	if inputs {
		p.toy.silence(p.Feature)
	}

	return err
}

func (p part) command(output string, power wire.Power) func(id uint32) wire.Request {
	return func(id uint32) wire.Request {
		return wire.Request{OutputCmd: &wire.Drive{
			ID:           id,
			DeviceIndex:  p.toy.Slot,
			FeatureIndex: p.Feature,
			Command:      map[string]wire.Power{output: power},
		}}
	}
}

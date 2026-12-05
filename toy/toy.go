// Package toy controls a connected toy: its motors, axes and sensors.
package toy

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/VictoriqueMoe/buttplug-go/internal/wire"
)

type (
	// Kind is what Halt stops: Movement or Sensing.
	Kind = wire.Kind

	// Toy is a toy connected to Intiface.
	Toy struct {
		Slot        uint32
		Model       string
		Motors      []*Motor
		Axes        []*Axis
		Sensors     []*Sensor
		Unsupported []string
		Gone        <-chan struct{}
		presence    context.Context
		conn        *wire.Conn
		mu          sync.Mutex
		nickname    string
		pace        time.Duration
	}

	Keeper struct {
		Toy     *Toy
		Silence func(features ...uint32)
	}
)

const (
	Movement = wire.Movement
	Sensing  = wire.Sensing
)

func New(presence context.Context, conn *wire.Conn, info wire.Toy) Keeper {
	toy := &Toy{
		Slot:     info.DeviceIndex,
		Model:    info.DeviceName,
		Gone:     presence.Done(),
		presence: presence,
		conn:     conn,
	}

	for _, index := range slices.Sorted(maps.Keys(info.DeviceFeatures)) {
		toy.fit(index, info.DeviceFeatures[index])
	}
	slices.Sort(toy.Unsupported)
	toy.Unsupported = slices.Compact(toy.Unsupported)

	keeper := Keeper{Toy: toy, Silence: toy.silence}
	keeper.Refresh(info)

	return keeper
}

func (k Keeper) Refresh(info wire.Toy) {
	k.Toy.mu.Lock()
	defer k.Toy.mu.Unlock()

	k.Toy.nickname = info.DeviceDisplayName
	k.Toy.pace = time.Duration(info.DeviceMessageTimingGap) * time.Millisecond
}

func (k Keeper) Hear(reading wire.Reading) {
	for _, sensor := range k.Toy.Sensors {
		level := reading.Reading[string(sensor.Sense)]
		if level != nil && sensor.Feature == reading.FeatureIndex {
			sensor.hear(level.Value)
		}
	}
}

// Nickname returns the name you gave the toy in Intiface.
func (t *Toy) Nickname() string {
	t.mu.Lock()
	defer t.mu.Unlock()

	return t.nickname
}

// Pace returns the shortest gap Intiface leaves between commands to the toy.
func (t *Toy) Pace() time.Duration {
	t.mu.Lock()
	defer t.mu.Unlock()

	return t.pace
}

// Drive runs every motor that can make the motion, at a strength from 0 to 1.
func (t *Toy) Drive(ctx context.Context, motion Motion, strength float64) error {
	var commands []func(id uint32) wire.Request

	for _, motor := range t.Motors {
		if motor.Motion != motion {
			continue
		}

		value, err := motor.scale(strength)
		if err != nil {
			return fmt.Errorf("%s: %w", t.Model, err)
		}
		commands = append(commands, motor.command(string(motion), wire.Power{Value: value}))
	}

	if len(commands) == 0 {
		return fmt.Errorf("%s, %s: %w", t.Model, motion, ErrNoMotor)
	}

	_, err := t.ask(ctx, commands...)

	return err
}

// Halt stops the whole toy. Pass Movement or Sensing to stop only one of them.
func (t *Toy) Halt(ctx context.Context, kinds ...Kind) error {
	inputs, outputs := wire.Scope(kinds)

	_, err := t.ask(ctx, func(id uint32) wire.Request {
		return wire.Request{StopCmd: &wire.Halt{
			ID:          id,
			DeviceIndex: new(t.Slot),
			Inputs:      inputs,
			Outputs:     outputs,
		}}
	})

	if inputs {
		t.silence()
	}

	return err
}

// Charge returns the battery level, as a percentage.
func (t *Toy) Charge(ctx context.Context) (int64, error) {
	for _, sensor := range t.Sensors {
		if sensor.Sense == Battery {
			return sensor.Read(ctx)
		}
	}

	return 0, fmt.Errorf("%s: %w", t.Model, ErrNoBattery)
}

func (t *Toy) fit(index uint32, feature wire.Feature) {
	for _, motion := range motions {
		output := feature.Output[string(motion)]
		if output == nil {
			continue
		}

		t.Motors = append(t.Motors, &Motor{
			Motion:  motion,
			Label:   feature.FeatureDescription,
			Feature: index,
			toy:     t,
			Lowest:  output.Value[0],
			Highest: output.Value[1],
		})
	}

	if output := feature.Output[timedMove]; output != nil {
		t.Axes = append(t.Axes, &Axis{
			Label:   feature.FeatureDescription,
			Fastest: time.Duration(output.Duration[0]) * time.Millisecond,
			Slowest: time.Duration(output.Duration[1]) * time.Millisecond,
			Feature: index,
			toy:     t,
			Lowest:  max(output.Value[0], 0),
			Highest: output.Value[1],
		})
	}

	for _, sense := range senses {
		input := feature.Input[string(sense)]
		if input == nil {
			continue
		}

		sensor := &Sensor{
			Sense:       sense,
			Label:       feature.FeatureDescription,
			Readable:    slices.Contains(input.Command, read),
			Live:        slices.Contains(input.Command, subscribe),
			Feature:     index,
			toy:         t,
			usual:       Sensing,
			subscribing: make(wire.Gate, 1),
			watchers:    make(map[*watcher]struct{}),
		}
		if len(input.Value) > 0 {
			sensor.Lowest = input.Value[0][0]
			sensor.Highest = input.Value[0][1]
		}
		t.Sensors = append(t.Sensors, sensor)
	}

	for name, output := range feature.Output {
		if output == nil || name != timedMove && !slices.Contains(motions, Motion(name)) {
			t.Unsupported = append(t.Unsupported, name)
		}
	}
	for name, input := range feature.Input {
		if input == nil || !slices.Contains(senses, Sense(name)) {
			t.Unsupported = append(t.Unsupported, name)
		}
	}
}

func (t *Toy) silence(features ...uint32) {
	for _, sensor := range t.Sensors {
		if len(features) == 0 || slices.Contains(features, sensor.Feature) {
			sensor.silence()
		}
	}
}

func (t *Toy) ask(ctx context.Context, composes ...func(id uint32) wire.Request) ([]wire.Reply, error) {
	if t.presence.Err() != nil {
		return nil, fmt.Errorf("%s: %w", t.Model, context.Cause(t.presence))
	}

	answers, err := t.conn.Ask(ctx, composes...)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", t.Model, err)
	}

	return answers, nil
}

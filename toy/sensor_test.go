package toy

import (
	"context"
	"testing"

	"github.com/VictoriqueMoe/buttplug-go/internal/wire"

	"github.com/stretchr/testify/assert"
)

func live(senses ...string) wire.Feature {
	inputs := make(map[string]*wire.Input)
	for _, sense := range senses {
		inputs[sense] = &wire.Input{Command: []string{"Subscribe"}}
	}

	return wire.Feature{Input: inputs}
}

func pressureAt(feature uint32, value int64) wire.Reading {
	return wire.Reading{FeatureIndex: feature, Reading: map[string]*wire.Level{"Pressure": {Value: value}}}
}

func watching(sensor *Sensor) *watcher {
	joined := newWatcher()
	sensor.watchers[joined] = struct{}{}

	return joined
}

func TestKeeper_Hear_ReachesEveryWatcherOfTheSensor(t *testing.T) {
	// given
	keeper := New(t.Context(), nil, wire.Toy{DeviceFeatures: map[uint32]wire.Feature{0: live("Pressure"), 1: live("Pressure")}})
	first, second := watching(keeper.Toy.Sensors[0]), watching(keeper.Toy.Sensors[0])

	// when
	keeper.Hear(pressureAt(0, 200))
	keeper.Hear(pressureAt(1, 999))
	keeper.Hear(wire.Reading{Reading: map[string]*wire.Level{"Pressure": nil}})
	keeper.Hear(pressureAt(0, 210))

	// then
	assert.Equal(t, []int64{200, 210}, first.queue)
	assert.Equal(t, []int64{200, 210}, second.queue)
}

func TestToy_Silence_EndsTheWatchersOfTheFeature(t *testing.T) {
	// given
	toy := built(t, map[uint32]wire.Feature{0: live("Pressure", "Button"), 1: live("Pressure")})
	pressure, button := watching(toy.Sensors[0]), watching(toy.Sensors[1])
	elsewhere := watching(toy.Sensors[2])

	// when
	toy.silence(0)

	// then
	assert.True(t, pressure.ended())
	assert.True(t, button.ended())
	assert.False(t, elsewhere.ended(), "a watcher on another feature was ended")
}

func TestToy_Silence_EndsEveryWatcherByDefault(t *testing.T) {
	// given
	toy := built(t, map[uint32]wire.Feature{0: live("Pressure"), 1: live("Pressure")})
	first, second := watching(toy.Sensors[0]), watching(toy.Sensors[1])

	// when
	toy.silence()

	// then
	assert.True(t, first.ended())
	assert.True(t, second.ended())
}

func TestSensor_Relay_DropsWaitingReadingsOnceSilenced(t *testing.T) {
	// given
	toy := built(t, map[uint32]wire.Feature{0: live("Pressure")})
	sensor := toy.Sensors[0]
	joined := watching(sensor)
	sensor.hear(1)
	sensor.hear(2)

	// when
	var got []int64
	sensor.relay(t.Context(), joined, func(value int64, _ error) bool {
		got = append(got, value)
		toy.silence()

		return true
	})

	// then
	assert.Equal(t, []int64{1}, got)
}

func TestSensor_Relay_SaysWhenTheToyLeft(t *testing.T) {
	// given
	presence, leave := context.WithCancelCause(t.Context())
	keeper := New(presence, nil, wire.Toy{DeviceFeatures: map[uint32]wire.Feature{0: live("Pressure")}})
	sensor := keeper.Toy.Sensors[0]
	joined := watching(sensor)
	leave(ErrGone)
	keeper.Silence()

	// when
	var got error
	sensor.relay(t.Context(), joined, func(_ int64, err error) bool {
		got = err

		return true
	})

	// then
	assert.ErrorIs(t, got, ErrGone)
}

func TestSensor_Read_NeedsAReadableSensor(t *testing.T) {
	// given
	toy := built(t, map[uint32]wire.Feature{0: live("Pressure")})

	// when
	_, err := toy.Sensors[0].Read(t.Context())

	// then
	assert.ErrorIs(t, err, ErrNotReadable)
}

func TestSensor_Watch_NeedsALiveSensor(t *testing.T) {
	// given
	toy := built(t, map[uint32]wire.Feature{0: {Input: map[string]*wire.Input{"Battery": {Command: []string{"Read"}}}}})

	// when
	var got error
	for _, err := range toy.Sensors[0].Watch(t.Context()) {
		got = err
	}

	// then
	assert.ErrorIs(t, got, ErrNotLive)
}

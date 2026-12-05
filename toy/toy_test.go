package toy

import (
	"testing"
	"time"

	"github.com/VictoriqueMoe/buttplug-go/internal/wire"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func moves(name string, lowest, highest int32) map[string]*wire.Output {
	return map[string]*wire.Output{name: {Value: [2]int32{lowest, highest}}}
}

func built(t *testing.T, features map[uint32]wire.Feature) *Toy {
	t.Helper()

	return New(t.Context(), nil, wire.Toy{DeviceName: "Test Toy", DeviceFeatures: features}).Toy
}

func TestNew_CarriesTheToysDetails(t *testing.T) {
	// when
	toy := New(t.Context(), nil, wire.Toy{DeviceIndex: 3, DeviceName: "Test Toy", DeviceDisplayName: "Mine", DeviceMessageTimingGap: 100}).Toy

	// then
	assert.Equal(t, uint32(3), toy.Slot)
	assert.Equal(t, "Test Toy", toy.Model)
	assert.Equal(t, "Mine", toy.Nickname())
	assert.Equal(t, 100*time.Millisecond, toy.Pace())
}

func TestNew_MotorsFollowTheToysFeatures(t *testing.T) {
	// when
	flexer := built(t, map[uint32]wire.Feature{
		2: {FeatureDescription: "Finger motion", Output: moves("Rotate", 0, 20)},
		0: {FeatureDescription: "Internal Vibe", Output: moves("Vibrate", 0, 20)},
		1: {FeatureDescription: "External Vibe", Output: moves("Vibrate", 0, 20)},
	})

	// then
	require.Len(t, flexer.Motors, 3)
	for i, want := range []struct {
		motion Motion
		label  string
	}{
		{Vibration, "Internal Vibe"},
		{Vibration, "External Vibe"},
		{Rotation, "Finger motion"},
	} {
		assert.Equal(t, want.motion, flexer.Motors[i].Motion)
		assert.Equal(t, want.label, flexer.Motors[i].Label)
		assert.Equal(t, uint32(i), flexer.Motors[i].Feature)
	}
}

func TestNew_EveryV4OutputHasAMotor(t *testing.T) {
	// given
	outputs := make(map[string]*wire.Output)
	for _, name := range []string{"Vibrate", "Rotate", "Oscillate", "Constrict", "Spray", "Temperature", "Led", "Position"} {
		outputs[name] = &wire.Output{Value: [2]int32{0, 20}}
	}

	// when
	toy := built(t, map[uint32]wire.Feature{0: {Output: outputs}})

	// then
	assert.Len(t, toy.Motors, len(outputs))
}

func TestNew_TimedMovesGetAnAxisOnTheSameFeature(t *testing.T) {
	// when
	stroker := built(t, map[uint32]wire.Feature{
		4: {FeatureDescription: "Stroker", Output: map[string]*wire.Output{
			"HwPositionWithDuration": {Value: [2]int32{0, 100}, Duration: [2]uint32{10, 4294967295}},
			"Position":               {Value: [2]int32{0, 100}},
		}},
	})

	// then
	require.Len(t, stroker.Axes, 1)
	require.Len(t, stroker.Motors, 1)
	assert.Equal(t, "Stroker", stroker.Axes[0].Label)
	assert.Equal(t, int32(100), stroker.Axes[0].Highest)
	assert.Equal(t, 10*time.Millisecond, stroker.Axes[0].Fastest)
	assert.Equal(t, 4294967295*time.Millisecond, stroker.Axes[0].Slowest)
	assert.Equal(t, uint32(4), stroker.Axes[0].Feature)
	assert.Equal(t, uint32(4), stroker.Motors[0].Feature)
}

func TestNew_TimedMovesNeverGoBelowZero(t *testing.T) {
	// when
	twister := built(t, map[uint32]wire.Feature{0: {Output: moves("HwPositionWithDuration", -100, 100)}})

	// then
	assert.Zero(t, twister.Axes[0].Lowest)
}

func TestNew_EveryV4InputHasASensor(t *testing.T) {
	// when
	toy := built(t, map[uint32]wire.Feature{
		0: {FeatureDescription: "battery Level", Input: map[string]*wire.Input{"Battery": {Value: [][2]int32{{0, 100}}, Command: []string{"Read"}}}},
		1: {Input: map[string]*wire.Input{"Rssi": {Value: [][2]int32{{-100, -10}}, Command: []string{"Read"}}}},
		2: {Input: map[string]*wire.Input{"Pressure": {Command: []string{"Subscribe"}}}},
		3: {Input: map[string]*wire.Input{"Button": {Value: [][2]int32{{0, 1}}, Command: []string{"Read", "Subscribe"}}}},
	})

	// then
	require.Len(t, toy.Sensors, 4)
	for i, want := range []struct {
		sense    Sense
		label    string
		lowest   int32
		highest  int32
		readable bool
		live     bool
	}{
		{sense: Battery, label: "battery Level", highest: 100, readable: true},
		{sense: Signal, lowest: -100, highest: -10, readable: true},
		{sense: Pressure, live: true},
		{sense: Button, highest: 1, readable: true, live: true},
	} {
		got := toy.Sensors[i]
		assert.Equal(t, want.sense, got.Sense)
		assert.Equal(t, want.label, got.Label)
		assert.Equal(t, want.lowest, got.Lowest)
		assert.Equal(t, want.highest, got.Highest)
		assert.Equal(t, want.readable, got.Readable)
		assert.Equal(t, want.live, got.Live)
		assert.Equal(t, uint32(i), got.Feature)
	}
}

func TestNew_ReportsTypesItDoesNotKnow(t *testing.T) {
	// when
	toy := built(t, map[uint32]wire.Feature{
		0: {
			Output: map[string]*wire.Output{"Levitate": nil, "Vibrate": {Value: [2]int32{0, 20}}},
			Input:  map[string]*wire.Input{"Mood": {Command: []string{"Read"}}},
		},
	})

	// then
	assert.Len(t, toy.Motors, 1)
	assert.Empty(t, toy.Sensors)
	assert.Equal(t, []string{"Levitate", "Mood"}, toy.Unsupported)
}

func TestKeeper_Refresh_UpdatesTheNicknameAndPace(t *testing.T) {
	// given
	keeper := New(t.Context(), nil, wire.Toy{DeviceDisplayName: "Mine", DeviceMessageTimingGap: 100})

	// when
	keeper.Refresh(wire.Toy{DeviceDisplayName: "Yours", DeviceMessageTimingGap: 50})

	// then
	assert.Equal(t, "Yours", keeper.Toy.Nickname())
	assert.Equal(t, 50*time.Millisecond, keeper.Toy.Pace())
}

func TestToy_Drive_FailsWithoutAMotorForTheMotion(t *testing.T) {
	// given
	lush := built(t, map[uint32]wire.Feature{0: {Output: moves("Vibrate", 0, 20)}})

	// when
	err := lush.Drive(t.Context(), Thrusting, 0.5)

	// then
	assert.ErrorIs(t, err, ErrNoMotor)
}

func TestToy_Charge_NeedsABattery(t *testing.T) {
	// given
	flexer := built(t, map[uint32]wire.Feature{0: {Output: moves("Vibrate", 0, 20)}})

	// when
	_, err := flexer.Charge(t.Context())

	// then
	assert.ErrorIs(t, err, ErrNoBattery)
}

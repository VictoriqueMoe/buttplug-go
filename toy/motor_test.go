package toy

import (
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSpan_Power(t *testing.T) {
	oneWay := span{Lowest: 0, Highest: 20}
	bothWays := span{Lowest: -20, Highest: 20}
	fine := span{Lowest: 0, Highest: 100}
	raised := span{Lowest: 5, Highest: 15}

	tests := []struct {
		name     string
		span     span
		strength float64
		want     int32
	}{
		{name: "off", span: oneWay, strength: 0, want: 0},
		{name: "half", span: oneWay, strength: 0.5, want: 10},
		{name: "full", span: oneWay, strength: 1, want: 20},
		{name: "a touch still moves", span: oneWay, strength: 0.001, want: 1},
		{name: "backwards", span: bothWays, strength: -0.5, want: -10},
		{name: "fully backwards", span: bothWays, strength: -1, want: -20},
		{name: "a touch backwards", span: bothWays, strength: -0.001, want: -1},
		{name: "rounding does not add a step", span: fine, strength: 0.07, want: 7},
		{name: "a raised range starts at its lowest", span: raised, strength: 0.001, want: 5},
		{name: "a raised range still turns off", span: raised, strength: 0, want: 0},
		{name: "a motor limited to nothing stays off", span: span{}, strength: 0.5, want: 0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// when
			got, err := tc.span.power(tc.strength)

			// then
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestSpan_Power_RefusesStrengthsOutsideTheRange(t *testing.T) {
	// given
	oneWay := span{Lowest: 0, Highest: 20}

	for _, strength := range []float64{1.01, -0.5, math.NaN(), math.Inf(1)} {
		// when
		_, err := oneWay.power(strength)

		// then
		assert.ErrorIs(t, err, ErrStrength, "strength %v", strength)
	}
}

func TestSpan_Place(t *testing.T) {
	travel := span{Lowest: 20, Highest: 80}

	tests := []struct {
		name     string
		span     span
		position float64
		want     int32
	}{
		{name: "the bottom", span: travel, position: 0, want: 20},
		{name: "the middle", span: travel, position: 0.5, want: 50},
		{name: "the top", span: travel, position: 1, want: 80},
		{name: "the middle of the widest range", span: span{Lowest: math.MinInt32, Highest: math.MaxInt32}, position: 0.5, want: 0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// when
			got, err := tc.span.place(tc.position)

			// then
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestSpan_Place_RefusesPositionsOutsideTheRange(t *testing.T) {
	// given
	travel := span{Lowest: 20, Highest: 80}

	for _, position := range []float64{-0.1, 1.1, math.NaN()} {
		// when
		_, err := travel.place(position)

		// then
		assert.ErrorIs(t, err, ErrPosition, "position %v", position)
	}
}

func TestMotor_Step_RefusesStepsOutsideTheRange(t *testing.T) {
	// given
	motor := &Motor{Motion: Vibration, Lowest: 0, Highest: 20}

	for _, value := range []int32{-1, 21} {
		// when
		err := motor.Step(t.Context(), value)

		// then
		assert.ErrorIs(t, err, ErrStrength, "step %d", value)
	}
}

func TestAxis_Glide_RefusesTimesOutsideTheLimits(t *testing.T) {
	// given
	axis := &Axis{Lowest: 0, Highest: 100, Fastest: 100 * time.Millisecond, Slowest: time.Second}

	for _, over := range []time.Duration{99 * time.Millisecond, 1001 * time.Millisecond} {
		// when
		err := axis.Glide(t.Context(), 0.5, over)

		// then
		assert.ErrorIs(t, err, ErrDuration, "gliding over %v", over)
	}
}

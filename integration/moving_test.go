package integration

import (
	"testing"
	"time"

	"github.com/VictoriqueMoe/buttplug-go/internal/mock"
	"github.com/VictoriqueMoe/buttplug-go/intiface"
	"github.com/VictoriqueMoe/buttplug-go/toy"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestToy_Drive_MovesEveryMotorTogether(t *testing.T) {
	// given
	session, server := connect(t, mock.Standard{Toys: []string{mock.Dolce}})

	// when
	err := session.Toys()[0].Drive(t.Context(), toy.Vibration, 0.5)

	// then
	require.NoError(t, err)
	first, second := server.Wants(t, "OutputCmd"), server.Wants(t, "OutputCmd")
	assert.Equal(t, `{"Command":{"Vibrate":{"Value":10}},"DeviceIndex":0,"FeatureIndex":0}`, first.Body)
	assert.Equal(t, `{"Command":{"Vibrate":{"Value":10}},"DeviceIndex":0,"FeatureIndex":1}`, second.Body)
	assert.Equal(t, first.Frame, second.Frame, "the motors were sent separately")
}

func TestToy_Drive_ReportsARefusal(t *testing.T) {
	// given
	session, _ := connect(t, mock.Refusing{Message: "OutputCmd", Toys: []string{mock.Dolce}})

	// when
	err := session.Toys()[0].Drive(t.Context(), toy.Vibration, 0.5)

	// then
	var refusal intiface.Refusal
	require.ErrorAs(t, err, &refusal)
	assert.Equal(t, intiface.Refusal{Fault: intiface.DeviceFault, Reason: "not today"}, refusal)
}

func TestMoves_ReachIntiface(t *testing.T) {
	tests := []struct {
		name string
		move func(dolce, stroker *toy.Toy) error
		want string
	}{
		{
			name: "drive one motor",
			move: func(dolce, _ *toy.Toy) error {
				return dolce.Motors[1].Drive(t.Context(), 1)
			},
			want: `{"Command":{"Vibrate":{"Value":20}},"DeviceIndex":0,"FeatureIndex":1}`,
		},
		{
			name: "step one motor",
			move: func(dolce, _ *toy.Toy) error {
				return dolce.Motors[0].Step(t.Context(), 7)
			},
			want: `{"Command":{"Vibrate":{"Value":7}},"DeviceIndex":0,"FeatureIndex":0}`,
		},
		{
			name: "go to a position",
			move: func(_, stroker *toy.Toy) error {
				return stroker.Drive(t.Context(), toy.Position, 0.25)
			},
			want: `{"Command":{"Position":{"Value":25}},"DeviceIndex":1,"FeatureIndex":0}`,
		},
		{
			name: "glide to a position",
			move: func(_, stroker *toy.Toy) error {
				return stroker.Axes[0].Glide(t.Context(), 0.8, 500*time.Millisecond)
			},
			want: `{"Command":{"HwPositionWithDuration":{"Duration":500,"Value":80}},"DeviceIndex":1,"FeatureIndex":0}`,
		},
		{
			name: "step an axis",
			move: func(_, stroker *toy.Toy) error {
				return stroker.Axes[0].Step(t.Context(), 20, time.Second)
			},
			want: `{"Command":{"HwPositionWithDuration":{"Duration":1000,"Value":20}},"DeviceIndex":1,"FeatureIndex":0}`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			session, server := connect(t, mock.Standard{Toys: []string{mock.Dolce, mock.Stroker}})
			toys := session.Toys()

			// when
			err := tc.move(toys[0], toys[1])

			// then
			require.NoError(t, err)
			assert.Equal(t, tc.want, server.Wants(t, "OutputCmd").Body)
		})
	}
}

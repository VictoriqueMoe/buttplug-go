package integration

import (
	"testing"

	"github.com/VictoriqueMoe/buttplug-go/internal/mock"
	"github.com/VictoriqueMoe/buttplug-go/intiface"
	"github.com/VictoriqueMoe/buttplug-go/toy"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHalt_StopsWhatItShould(t *testing.T) {
	tests := []struct {
		name string
		halt func(session *intiface.Session, stroker *toy.Toy) error
		want string
	}{
		{
			name: "every toy",
			halt: func(session *intiface.Session, _ *toy.Toy) error {
				return session.Halt(t.Context())
			},
			want: `{"Inputs":true,"Outputs":true}`,
		},
		{
			name: "movement on every toy",
			halt: func(session *intiface.Session, _ *toy.Toy) error {
				return session.Halt(t.Context(), toy.Movement)
			},
			want: `{"Inputs":false,"Outputs":true}`,
		},
		{
			name: "one toy",
			halt: func(_ *intiface.Session, stroker *toy.Toy) error {
				return stroker.Halt(t.Context())
			},
			want: `{"DeviceIndex":1,"Inputs":true,"Outputs":true}`,
		},
		{
			name: "the sensors on one toy",
			halt: func(_ *intiface.Session, stroker *toy.Toy) error {
				return stroker.Halt(t.Context(), toy.Sensing)
			},
			want: `{"DeviceIndex":1,"Inputs":true,"Outputs":false}`,
		},
		{
			name: "one motor",
			halt: func(_ *intiface.Session, stroker *toy.Toy) error {
				return stroker.Motors[0].Halt(t.Context())
			},
			want: `{"DeviceIndex":1,"FeatureIndex":0,"Inputs":false,"Outputs":true}`,
		},
		{
			name: "one axis",
			halt: func(_ *intiface.Session, stroker *toy.Toy) error {
				return stroker.Axes[0].Halt(t.Context())
			},
			want: `{"DeviceIndex":1,"FeatureIndex":0,"Inputs":false,"Outputs":true}`,
		},
		{
			name: "one sensor",
			halt: func(_ *intiface.Session, stroker *toy.Toy) error {
				return stroker.Sensors[0].Halt(t.Context())
			},
			want: `{"DeviceIndex":1,"FeatureIndex":1,"Inputs":true,"Outputs":false}`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			session, server := connect(t, mock.Standard{Toys: []string{mock.Stroker}})

			// when
			err := tc.halt(session, session.Toys()[0])

			// then
			require.NoError(t, err)
			assert.Equal(t, tc.want, server.Wants(t, "StopCmd").Body)
		})
	}
}

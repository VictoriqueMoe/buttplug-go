package integration

import (
	"testing"

	"github.com/VictoriqueMoe/buttplug-go/internal/mock"
	"github.com/VictoriqueMoe/buttplug-go/toy"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestToy_Charge_ReadsTheBattery(t *testing.T) {
	// given
	session, server := connect(t, mock.Standard{Toys: []string{mock.Dolce}})

	// when
	charge, err := session.Toys()[0].Charge(t.Context())

	// then
	require.NoError(t, err)
	assert.Equal(t, int64(42), charge)
	assert.Equal(t, `{"Command":"Read","DeviceIndex":0,"FeatureIndex":2,"Type":"Battery"}`, server.Wants(t, "InputCmd").Body)
}

func TestSensor_Watch_FollowsTheSensorUntilYouLeave(t *testing.T) {
	// given
	session, server := connect(t, mock.Streaming{Readings: []int{100, 250, 90}, Toys: []string{mock.Stroker}})

	// when
	var got []int64
	for value, err := range session.Toys()[0].Sensors[0].Watch(t.Context()) {
		require.NoError(t, err)

		got = append(got, value)
		if len(got) == 3 {
			break
		}
	}

	// then
	assert.Equal(t, []int64{100, 250, 90}, got)
	assert.Equal(t, `{"Command":"Subscribe","DeviceIndex":1,"FeatureIndex":1,"Type":"Pressure"}`, server.Wants(t, "InputCmd").Body)
	assert.Equal(t, `{"Command":"Unsubscribe","DeviceIndex":1,"FeatureIndex":1,"Type":"Pressure"}`, server.Wants(t, "InputCmd").Body)
}

func TestSensor_Watch_EndsWhenTheSensorsAreHalted(t *testing.T) {
	// given
	session, _ := connect(t, mock.Streaming{Readings: []int{100, 250, 90}, Toys: []string{mock.Stroker}})
	found := session.Toys()[0]

	// when
	var got []int64
	for value, err := range found.Sensors[0].Watch(t.Context()) {
		require.NoError(t, err)
		got = append(got, value)

		require.NoError(t, found.Halt(t.Context(), toy.Sensing))
	}

	// then
	assert.Equal(t, []int64{100}, got)
}

func TestSensor_Watch_SaysWhenTheToyLeaves(t *testing.T) {
	// given
	session, server := connect(t, mock.Streaming{Readings: []int{100}, Toys: []string{mock.Stroker}})

	// when
	var last error
	for _, err := range session.Toys()[0].Sensors[0].Watch(t.Context()) {
		last = err
		if err == nil {
			server.Push(mock.Devices())
		}
	}

	// then
	assert.ErrorIs(t, last, toy.ErrGone)
}

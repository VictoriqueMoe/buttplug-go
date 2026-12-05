package integration

import (
	"testing"

	"github.com/VictoriqueMoe/buttplug-go/internal/mock"
	"github.com/VictoriqueMoe/buttplug-go/intiface"
	"github.com/VictoriqueMoe/buttplug-go/toy"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSession_Await_ScansUntilTheToyConnects(t *testing.T) {
	// given
	session, server := connect(t, mock.Finding{Found: []string{mock.Dolce}})

	// when
	found, err := session.Await(t.Context(), "Lovense Dolce")

	// then
	require.NoError(t, err)
	assert.Equal(t, "Lovense Dolce", found.Model)
	server.Wants(t, "StartScanning")
	server.Wants(t, "StopScanning")
}

func TestSession_Await_DoesNotScanForAConnectedToy(t *testing.T) {
	// given
	session, server := connect(t, mock.Standard{Toys: []string{mock.Dolce}})

	// when
	_, err := session.Await(t.Context(), "Lovense Dolce")

	// then
	require.NoError(t, err)
	assert.Zero(t, server.Count("StartScanning"))
}

func TestSession_Await_ReportsARefusedScan(t *testing.T) {
	// given
	session, _ := connect(t, mock.Refusing{Message: "StartScanning"})

	// when
	_, err := session.Await(t.Context(), "Lovense Dolce")

	// then
	var refusal intiface.Refusal
	assert.ErrorAs(t, err, &refusal)
}

func TestSession_Discover_EndsWhenTheScanFinishes(t *testing.T) {
	// given
	session, _ := connect(t, mock.Finishing{Found: []string{mock.Dolce, mock.Stroker}})

	// when
	var models []string
	for found, err := range session.Discover(t.Context()) {
		require.NoError(t, err)
		models = append(models, found.Model)
	}

	// then
	assert.Equal(t, []string{"Lovense Dolce", "Test Stroker"}, models)
}

func TestSession_Arrivals_FollowsToysWithoutScanning(t *testing.T) {
	// given
	session, server := connect(t, mock.Standard{Toys: []string{mock.Dolce}})

	// when
	var models []string
	for found, err := range session.Arrivals(t.Context()) {
		require.NoError(t, err)

		models = append(models, found.Model)
		if len(models) == 2 {
			break
		}
		server.Push(mock.Devices(mock.Dolce, mock.Stroker))
	}

	// then
	assert.Equal(t, []string{"Lovense Dolce", "Test Stroker"}, models)
	assert.Zero(t, server.Count("StartScanning"))
}

func TestToy_Gone_ClosesWhenTheToyLeaves(t *testing.T) {
	// given
	session, server := connect(t, mock.Standard{Toys: []string{mock.Dolce}})
	found := session.Toys()[0]

	// when
	server.Push(mock.Devices())

	// then
	mock.Wait(t, found.Gone, "the toy leaving")
	assert.ErrorIs(t, found.Drive(t.Context(), toy.Vibration, 0.5), toy.ErrGone)
}

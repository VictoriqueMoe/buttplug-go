package integration

import (
	"testing"

	"github.com/VictoriqueMoe/buttplug-go/internal/mock"
	"github.com/VictoriqueMoe/buttplug-go/intiface"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func connect(t *testing.T, with mock.Intiface) (*intiface.Session, *mock.Server) {
	t.Helper()

	server := mock.Start(t, with)
	session, err := intiface.Dial(t.Context(), server.URL, "test app")
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = session.Close()
	})

	return session, server
}

func TestDial_IntroducesTheApp(t *testing.T) {
	// when
	session, server := connect(t, mock.Standard{})

	// then
	assert.Equal(t, "Mock Intiface", session.Server)
	assert.Equal(t, `{"ClientName":"test app","ProtocolVersionMajor":4,"ProtocolVersionMinor":0}`, server.Wants(t, "RequestServerInfo").Body)
}

func TestDial_NeedsVersionFour(t *testing.T) {
	// given
	server := mock.Start(t, mock.Outdated{})

	// when
	_, err := intiface.Dial(t.Context(), server.URL, "test app")

	// then
	assert.ErrorIs(t, err, intiface.ErrVersion)
}

func TestDial_ReportsARefusal(t *testing.T) {
	// given
	server := mock.Start(t, mock.Refusing{Message: "RequestServerInfo"})

	// when
	_, err := intiface.Dial(t.Context(), server.URL, "test app")

	// then
	var refusal intiface.Refusal
	require.ErrorAs(t, err, &refusal)
	assert.Equal(t, "not today", refusal.Reason)
}

func TestSession_SendsPings(t *testing.T) {
	// when
	_, server := connect(t, mock.Impatient{})

	// then
	for range 3 {
		server.Wants(t, "Ping")
	}
}

func TestSession_Close_Disconnects(t *testing.T) {
	// given
	session, server := connect(t, mock.Standard{})

	// when
	err := session.Close()

	// then
	require.NoError(t, err)
	server.Wants(t, "Disconnect")
	mock.Wait(t, server.Gone, "the disconnect")
	mock.Wait(t, session.Ended, "the end of the session")
	assert.ErrorIs(t, session.Halt(t.Context()), intiface.ErrClosed)
	assert.NoError(t, session.Close(), "closing twice")
}

func TestSession_EndsWhenTheConnectionIsLost(t *testing.T) {
	// given
	session, server := connect(t, mock.Standard{Toys: []string{mock.Dolce}})

	// when
	server.Drop()

	// then
	mock.Wait(t, session.Ended, "the end of the session")
	assert.Empty(t, session.Toys())

	err := session.Close()
	require.Error(t, err)
	assert.NotErrorIs(t, err, intiface.ErrClosed)
}

func TestSession_DisconnectsOnABrokenMessageSoToysStop(t *testing.T) {
	// given
	session, server := connect(t, mock.Standard{})

	// when
	server.Push(`[{"DeviceList":"nonsense"}]`)

	// then
	mock.Wait(t, server.Gone, "the disconnect")
	mock.Wait(t, session.Ended, "the end of the session")
}

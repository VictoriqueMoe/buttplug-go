package intiface

import (
	"errors"
	"testing"

	"github.com/VictoriqueMoe/buttplug-go/internal/wire"
	"github.com/VictoriqueMoe/buttplug-go/toy"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func vibrator(index uint32, name string) wire.Toy {
	return wire.Toy{
		DeviceIndex: index,
		DeviceName:  name,
		DeviceFeatures: map[uint32]wire.Feature{
			0: {Output: map[string]*wire.Output{"Vibrate": {Value: [2]int32{0, 20}}}},
			1: {Input: map[string]*wire.Input{"Button": {Command: []string{"Read", "Subscribe"}}}},
		},
	}
}

func connected(toys ...wire.Toy) wire.Reply {
	devices := make(map[uint32]wire.Toy)
	for _, info := range toys {
		devices[info.DeviceIndex] = info
	}

	return wire.Reply{DeviceList: &wire.Roster{Devices: devices}}
}

func TestSession_Toys_AreListedInOrder(t *testing.T) {
	// given
	session := newSession(wire.New(nil))
	session.hear(connected(vibrator(1, "Lovense Ferri"), vibrator(0, "Lovense Lush")))

	// when
	toys := session.Toys()

	// then
	require.Len(t, toys, 2)
	assert.Equal(t, "Lovense Lush", toys[0].Model)
	assert.Equal(t, "Lovense Ferri", toys[1].Model)
}

func TestSession_Toys_AreEmptyOnceTheSessionEnds(t *testing.T) {
	// given
	session := newSession(wire.New(nil))
	session.hear(connected(vibrator(0, "Lovense Lush")))

	// when
	session.conn.End(errors.New("the connection dropped"))

	// then
	assert.Empty(t, session.Toys())
}

func TestSession_Hear_KeepsARenamedToy(t *testing.T) {
	// given
	session := newSession(wire.New(nil))
	session.hear(connected(vibrator(0, "Lovense Lush")))
	lush := session.Toys()[0]

	renamed := vibrator(0, "Lovense Lush")
	renamed.DeviceDisplayName = "Pink"
	renamed.DeviceFeatures[1].Input["Button"].Command = []string{"Subscribe", "Read"}

	// when
	session.hear(connected(renamed, vibrator(1, "Lovense Ferri")))

	// then
	assert.Same(t, lush, session.Toys()[0])
	assert.Equal(t, "Pink", lush.Nickname())
}

func TestSession_Hear_ADroppedToyNeverDrivesItsReplacement(t *testing.T) {
	// given
	session := newSession(wire.New(nil))
	session.hear(connected(vibrator(0, "Lovense Lush")))
	lush := session.Toys()[0]

	// when
	session.hear(connected(vibrator(0, "Lovense Dolce")))

	// then
	require.ErrorIs(t, lush.Drive(t.Context(), toy.Vibration, 1), toy.ErrGone)
	select {
	case <-lush.Gone:
	default:
		assert.Fail(t, "the toy does not say it is gone")
	}
}

func TestSession_Hear_AFinishedScanEndsTheSearch(t *testing.T) {
	// given
	session := newSession(wire.New(nil))
	current := &search{started: true, over: make(chan struct{})}
	session.search = current

	// when
	session.hear(wire.Reply{ScanningFinished: &wire.Header{}})

	// then
	assert.Nil(t, session.search)
	select {
	case <-current.over:
	default:
		assert.Fail(t, "the search is still going")
	}
}

func TestSession_Hear_ALateFinishFromThePreviousScanIsIgnored(t *testing.T) {
	// given
	session := newSession(wire.New(nil))
	current := &search{started: true, over: make(chan struct{})}
	session.search = current
	session.owed = true

	// when
	session.hear(wire.Reply{ScanningFinished: &wire.Header{}})

	// then
	assert.Same(t, current, session.search)
	assert.False(t, session.owed)
}

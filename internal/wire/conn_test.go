package wire

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func heard(t *testing.T, message string) (*Conn, []Reply) {
	t.Helper()

	var replies []Reply
	conn := New(nil)
	conn.hear = func(got Reply) {
		replies = append(replies, got)
	}

	require.NoError(t, conn.handle([]byte(message)))

	return conn, replies
}

func TestConn_Handle_DeliversAReplyToItsRequest(t *testing.T) {
	// given
	conn, _ := heard(t, `[]`)
	answer := make(chan Reply, 1)
	conn.waiting[7] = answer

	// when
	err := conn.handle([]byte(`[{"Ok":{"Id":7}}]`))

	// then
	require.NoError(t, err)
	require.Len(t, answer, 1)
	assert.NotNil(t, (<-answer).Ok)
}

func TestConn_Handle_ReadsTheDeviceList(t *testing.T) {
	// when
	_, replies := heard(t, `[{"DeviceList":{"Id":3,"Devices":{"1":{"DeviceName":"Test Stroker","DeviceIndex":1,"DeviceMessageTimingGap":100,"DeviceDisplayName":"User set name","DeviceFeatures":{
		"0":{"FeatureIndex":0,"FeatureDescription":"Stroker","Output":{"HwPositionWithDuration":{"Value":[0,100],"Duration":[0,4294967295]},"Position":{"Value":[0,100]}}},
		"2":{"FeatureIndex":2,"FeatureDescription":"Bluetooth Radio RSSI","Input":{"Rssi":{"Value":[[-100,-10]],"Command":["Read"]}}}}}}}}]`)

	// then
	require.Len(t, replies, 1)
	require.NotNil(t, replies[0].DeviceList)
	assert.Equal(t, map[uint32]Toy{1: {
		DeviceIndex:            1,
		DeviceName:             "Test Stroker",
		DeviceDisplayName:      "User set name",
		DeviceMessageTimingGap: 100,
		DeviceFeatures: map[uint32]Feature{
			0: {FeatureDescription: "Stroker", Output: map[string]*Output{
				"HwPositionWithDuration": {Value: [2]int32{0, 100}, Duration: [2]uint32{0, 4294967295}},
				"Position":               {Value: [2]int32{0, 100}},
			}},
			2: {FeatureDescription: "Bluetooth Radio RSSI", Input: map[string]*Input{
				"Rssi": {Value: [][2]int32{{-100, -10}}, Command: []string{"Read"}},
			}},
		},
	}}, replies[0].DeviceList.Devices)
}

func TestConn_Handle_SkipsTypesItCannotRead(t *testing.T) {
	// when
	_, replies := heard(t, `[{"DeviceList":{"Id":0,"Devices":{"0":{"DeviceName":"New Toy","DeviceIndex":0,"DeviceMessageTimingGap":0,"DeviceFeatures":{
		"0":{"FeatureIndex":0,"FeatureDescription":"","Output":{"Levitate":{"Value":"high"},"Vibrate":{"Value":[0,20]}},"Input":{"Accelerometer":{"Value":7,"Command":"Read"}}}}}}}}]`)

	// then
	feature := replies[0].DeviceList.Devices[0].DeviceFeatures[0]
	assert.Equal(t, &Output{Value: [2]int32{0, 20}}, feature.Output["Vibrate"])
	assert.Contains(t, feature.Output, "Levitate")
	assert.Nil(t, feature.Output["Levitate"])
}

func TestConn_Handle_PassesOnEvents(t *testing.T) {
	// when
	_, replies := heard(t, `[{"ScanningFinished":{"Id":0}},{"InputReading":{"Id":0,"DeviceIndex":1,"FeatureIndex":4,"Reading":{"Pressure":{"Value":4294967295}}}},{"InputReading":{"Id":0,"DeviceIndex":1,"FeatureIndex":5,"Reading":{"Accelerometer":{"Value":[1,2,3]}}}}]`)

	// then
	require.Len(t, replies, 3)
	assert.NotNil(t, replies[0].ScanningFinished)
	require.NotNil(t, replies[1].InputReading)
	assert.Equal(t, uint32(1), replies[1].InputReading.DeviceIndex)
	assert.Equal(t, uint32(4), replies[1].InputReading.FeatureIndex)
	assert.Equal(t, int64(4294967295), replies[1].InputReading.Reading["Pressure"].Value)
}

func TestConn_Handle_FailsOnAnErrorForNoRequest(t *testing.T) {
	// given
	conn, _ := heard(t, `[]`)

	// when
	err := conn.handle([]byte(`[{"Error":{"Id":0,"ErrorMessage":"Ping timed out.","ErrorCode":2}}]`))

	// then
	var refusal Refusal
	require.ErrorAs(t, err, &refusal)
	assert.Equal(t, Refusal{Fault: PingFault, Reason: "Ping timed out."}, refusal)
}

func TestConn_Handle_IgnoresUnknownMessages(t *testing.T) {
	// when
	conn, _ := heard(t, `[{"SomethingNewer":{"Id":0,"Shape":"round"}}]`)

	// then
	assert.NoError(t, context.Cause(conn.Life))
}

func TestConn_Receive_KeepsAReplyWhenTheConnectionEndsRightAfterIt(t *testing.T) {
	// given
	conn := New(nil)
	conn.End(errors.New("the connection dropped"))

	for range 100 {
		answer := make(chan Reply, 1)
		answer <- Reply{Ok: &Header{ID: 1}}

		// when
		got, err := conn.receive(t.Context(), answer)

		// then
		require.NoError(t, err)
		require.NotNil(t, got.Ok)
	}
}

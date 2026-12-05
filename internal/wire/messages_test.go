package wire

import (
	"encoding/json/v2"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRequest_MatchesTheProtocol(t *testing.T) {
	tests := []struct {
		name    string
		request Request
		want    string
	}{
		{
			name:    "introduce the app",
			request: Request{RequestServerInfo: &Introduction{ID: 1, ClientName: "Test Client", ProtocolVersionMajor: 4}},
			want:    `[{"RequestServerInfo":{"Id":1,"ClientName":"Test Client","ProtocolVersionMajor":4,"ProtocolVersionMinor":0}}]`,
		},
		{
			name:    "disconnect",
			request: Request{Disconnect: &Header{ID: 1}},
			want:    `[{"Disconnect":{"Id":1}}]`,
		},
		{
			name:    "ping",
			request: Request{Ping: &Header{ID: 5}},
			want:    `[{"Ping":{"Id":5}}]`,
		},
		{
			name:    "start scanning",
			request: Request{StartScanning: &Header{ID: 1}},
			want:    `[{"StartScanning":{"Id":1}}]`,
		},
		{
			name:    "stop scanning",
			request: Request{StopScanning: &Header{ID: 1}},
			want:    `[{"StopScanning":{"Id":1}}]`,
		},
		{
			name:    "ask for the toys",
			request: Request{RequestDeviceList: &Header{ID: 1}},
			want:    `[{"RequestDeviceList":{"Id":1}}]`,
		},
		{
			name:    "drive a motor",
			request: Request{OutputCmd: &Drive{ID: 1, Command: map[string]Power{"Vibrate": {Value: 10}}}},
			want:    `[{"OutputCmd":{"Id":1,"DeviceIndex":0,"FeatureIndex":0,"Command":{"Vibrate":{"Value":10}}}}]`,
		},
		{
			name:    "move over time",
			request: Request{OutputCmd: &Drive{ID: 2, DeviceIndex: 1, Command: map[string]Power{"HwPositionWithDuration": {Value: 91, Duration: new(uint32(150))}}}},
			want:    `[{"OutputCmd":{"Id":2,"DeviceIndex":1,"FeatureIndex":0,"Command":{"HwPositionWithDuration":{"Value":91,"Duration":150}}}}]`,
		},
		{
			name:    "read a sensor",
			request: Request{InputCmd: &Query{ID: 1, FeatureIndex: 1, Type: "Battery", Command: "Read"}},
			want:    `[{"InputCmd":{"Id":1,"DeviceIndex":0,"FeatureIndex":1,"Type":"Battery","Command":"Read"}}]`,
		},
		{
			name:    "stop a feature",
			request: Request{StopCmd: &Halt{ID: 1, DeviceIndex: new(uint32(0)), FeatureIndex: new(uint32(3)), Inputs: true, Outputs: true}},
			want:    `[{"StopCmd":{"Id":1,"DeviceIndex":0,"FeatureIndex":3,"Inputs":true,"Outputs":true}}]`,
		},
		{
			name:    "stop everything",
			request: Request{StopCmd: &Halt{ID: 1, Inputs: true, Outputs: true}},
			want:    `[{"StopCmd":{"Id":1,"Inputs":true,"Outputs":true}}]`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// when
			got, err := json.Marshal([]Request{tc.request})

			// then
			require.NoError(t, err)
			assert.Equal(t, tc.want, string(got))
		})
	}
}

func TestScope(t *testing.T) {
	tests := []struct {
		name        string
		kinds       []Kind
		wantInputs  bool
		wantOutputs bool
	}{
		{name: "everything by default", wantInputs: true, wantOutputs: true},
		{name: "only movement", kinds: []Kind{Movement}, wantOutputs: true},
		{name: "only sensing", kinds: []Kind{Sensing}, wantInputs: true},
		{name: "both", kinds: []Kind{Sensing, Movement}, wantInputs: true, wantOutputs: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// when
			inputs, outputs := Scope(tc.kinds)

			// then
			assert.Equal(t, tc.wantInputs, inputs)
			assert.Equal(t, tc.wantOutputs, outputs)
		})
	}
}

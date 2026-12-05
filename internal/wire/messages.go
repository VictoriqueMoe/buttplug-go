package wire

import "slices"

type (
	Kind int

	Header struct {
		ID uint32 `json:"Id"`
	}

	Request struct {
		RequestServerInfo *Introduction `json:",omitzero"`
		Disconnect        *Header       `json:",omitzero"`
		RequestDeviceList *Header       `json:",omitzero"`
		StartScanning     *Header       `json:",omitzero"`
		StopScanning      *Header       `json:",omitzero"`
		Ping              *Header       `json:",omitzero"`
		OutputCmd         *Drive        `json:",omitzero"`
		InputCmd          *Query        `json:",omitzero"`
		StopCmd           *Halt         `json:",omitzero"`
	}

	Introduction struct {
		Header
		ClientName           string
		ProtocolVersionMajor uint32
		ProtocolVersionMinor uint32
	}

	Drive struct {
		Header
		DeviceIndex  uint32
		FeatureIndex uint32
		Command      map[string]Power
	}

	Power struct {
		Value    int32
		Duration *uint32 `json:",omitzero"`
	}

	Query struct {
		Header
		DeviceIndex  uint32
		FeatureIndex uint32
		Type         string
		Command      string
	}

	Halt struct {
		Header
		DeviceIndex  *uint32 `json:",omitzero"`
		FeatureIndex *uint32 `json:",omitzero"`
		Inputs       bool
		Outputs      bool
	}

	Reply struct {
		Ok               *Header
		Error            *Refused
		ServerInfo       *Greeting
		DeviceList       *Roster
		InputReading     *Reading
		ScanningFinished *Header
	}

	Refused struct {
		Header
		Refusal
	}

	Greeting struct {
		Header
		ServerName           string
		MaxPingTime          uint32
		ProtocolVersionMajor uint32
		ProtocolVersionMinor uint32
	}

	Roster struct {
		Header
		Devices map[uint32]Toy
	}

	Reading struct {
		Header
		DeviceIndex  uint32
		FeatureIndex uint32
		Reading      Entries[Level]
	}

	Level struct {
		Value int64
	}

	Toy struct {
		DeviceIndex            uint32
		DeviceName             string
		DeviceDisplayName      string
		DeviceMessageTimingGap uint32
		DeviceFeatures         map[uint32]Feature
	}

	Feature struct {
		FeatureDescription string
		Output             Entries[Output]
		Input              Entries[Input]
	}

	Output struct {
		Value    [2]int32
		Duration [2]uint32
	}

	Input struct {
		Value   [][2]int32
		Command []string
	}
)

const (
	Movement Kind = iota
	Sensing
)

func Scope(kinds []Kind) (inputs, outputs bool) {
	if len(kinds) == 0 {
		return true, true
	}

	return slices.Contains(kinds, Sensing), slices.Contains(kinds, Movement)
}

func (r Reply) id() uint32 {
	switch {
	case r.Ok != nil:
		return r.Ok.ID
	case r.Error != nil:
		return r.Error.ID
	case r.ServerInfo != nil:
		return r.ServerInfo.ID
	case r.DeviceList != nil:
		return r.DeviceList.ID
	case r.InputReading != nil:
		return r.InputReading.ID
	}

	return 0
}

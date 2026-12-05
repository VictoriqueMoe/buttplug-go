package intiface

import (
	"errors"

	"github.com/VictoriqueMoe/buttplug-go/internal/wire"
)

type (
	// Fault is the kind of error Intiface reported.
	Fault = wire.Fault

	// Refusal is an error sent by Intiface.
	Refusal = wire.Refusal
)

const (
	UnknownFault   = wire.UnknownFault
	HandshakeFault = wire.HandshakeFault
	PingFault      = wire.PingFault
	MessageFault   = wire.MessageFault
	DeviceFault    = wire.DeviceFault
)

var (
	ErrClosed  = errors.New("the session is closed")
	ErrVersion = errors.New("this Intiface does not speak version 4 of the protocol")
)

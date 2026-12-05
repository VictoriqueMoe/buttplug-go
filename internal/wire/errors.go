package wire

import (
	"errors"
	"fmt"
)

type (
	Fault int

	Refusal struct {
		Fault  Fault  `json:"ErrorCode"`
		Reason string `json:"ErrorMessage"`
	}
)

const (
	UnknownFault Fault = iota
	HandshakeFault
	PingFault
	MessageFault
	DeviceFault
)

var ErrWrongReply = errors.New("the reply from Intiface was the wrong kind of message")

func (r Refusal) Error() string {
	return fmt.Sprintf("Intiface refused (code %d): %s", r.Fault, r.Reason)
}

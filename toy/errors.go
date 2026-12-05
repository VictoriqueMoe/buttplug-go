package toy

import "errors"

var (
	ErrGone        = errors.New("the toy is no longer connected")
	ErrNoMotor     = errors.New("the toy has no motor for that motion")
	ErrStrength    = errors.New("the strength is outside the motor's range")
	ErrPosition    = errors.New("the position is outside the range")
	ErrDuration    = errors.New("the axis cannot move that quickly or slowly")
	ErrNoBattery   = errors.New("the toy does not report its battery")
	ErrNotReadable = errors.New("the sensor cannot be read on request")
	ErrNotLive     = errors.New("the sensor has no live readings")
)

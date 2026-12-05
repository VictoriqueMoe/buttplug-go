package toy

import (
	"fmt"
	"math"
)

type (
	span struct {
		Lowest  int32
		Highest int32
	}
)

func (s span) power(strength float64) (int32, error) {
	backwards := strength < 0
	if math.IsNaN(strength) || math.Abs(strength) > 1 || backwards && s.Lowest >= 0 {
		return 0, fmt.Errorf("%v: %w", strength, ErrStrength)
	}

	if strength == 0 {
		return 0, nil
	}

	if backwards {
		return int32(min(math.Round(-strength*float64(s.Lowest)), -1)), nil
	}

	start := float64(max(s.Lowest, 0))
	highest := float64(s.Highest)

	return int32(min(max(start+math.Round(strength*(highest-start)), 1), highest)), nil
}

func (s span) place(position float64) (int32, error) {
	if math.IsNaN(position) || position < 0 || position > 1 {
		return 0, fmt.Errorf("%v: %w", position, ErrPosition)
	}

	width := float64(s.Highest) - float64(s.Lowest)

	return int32(float64(s.Lowest) + math.Round(position*width)), nil
}

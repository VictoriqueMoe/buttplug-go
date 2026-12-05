package wire

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
)

type (
	Entries[T any] map[string]*T
)

func (e *Entries[T]) UnmarshalJSONFrom(decoder *jsontext.Decoder) error {
	var raw map[string]jsontext.Value
	if err := json.UnmarshalDecode(decoder, &raw); err != nil {
		return err
	}

	*e = make(Entries[T], len(raw))
	for name, value := range raw {
		entry := new(T)
		if json.Unmarshal(value, entry) != nil {
			entry = nil
		}
		(*e)[name] = entry
	}

	return nil
}

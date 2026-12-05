package mock

type (
	Standard struct {
		Toys []string
	}
)

func (s Standard) Answer(request Request) []string {
	switch {
	case request.Name == "RequestServerInfo":
		return []string{greeting(request, 4, 0)}
	case request.Name == "RequestDeviceList":
		return []string{deviceList(request.ID, s.Toys)}
	case request.Fields["Command"] == "Read":
		return []string{reading(request.ID, request, 42)}
	}

	return []string{accepted(request)}
}

package mock

type (
	Outdated struct {
		Standard
	}
)

func (o Outdated) Answer(request Request) []string {
	if request.Name == "RequestServerInfo" {
		return []string{greeting(request, 3, 0)}
	}

	return o.Standard.Answer(request)
}

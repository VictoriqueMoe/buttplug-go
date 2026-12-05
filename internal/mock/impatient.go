package mock

type (
	Impatient struct {
		Standard
	}
)

func (i Impatient) Answer(request Request) []string {
	if request.Name == "RequestServerInfo" {
		return []string{greeting(request, 4, 100)}
	}

	return i.Standard.Answer(request)
}

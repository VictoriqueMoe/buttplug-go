package mock

type (
	Refusing struct {
		Standard
		Message string
	}
)

func (r Refusing) Answer(request Request) []string {
	if request.Name == r.Message {
		return []string{refused(request)}
	}

	return r.Standard.Answer(request)
}

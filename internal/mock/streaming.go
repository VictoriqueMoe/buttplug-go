package mock

type (
	Streaming struct {
		Standard
		Readings []int
	}
)

func (s Streaming) Answer(request Request) []string {
	answers := s.Standard.Answer(request)
	if request.Fields["Command"] == "Subscribe" {
		for _, value := range s.Readings {
			answers = append(answers, reading(0, request, value))
		}
	}

	return answers
}

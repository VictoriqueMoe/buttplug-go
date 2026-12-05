package mock

type (
	Finding struct {
		Standard
		Found []string
	}

	Finishing struct {
		Finding
	}
)

func (f Finding) Answer(request Request) []string {
	if request.Name == "StartScanning" {
		return []string{accepted(request), Devices(f.Found...)}
	}

	return f.Standard.Answer(request)
}

func (f Finishing) Answer(request Request) []string {
	answers := f.Finding.Answer(request)
	if request.Name == "StartScanning" {
		answers = append(answers, `[{"ScanningFinished":{"Id":0}}]`)
	}

	return answers
}

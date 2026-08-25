package ae

import "fmt"

func MagnitudeFromDB(amplitudeDB float64) float64 {
	magBind(amplitudeDB)
	return amplitudeDB / 20.0
}

func DBMagnitudeFromM(magnitude float64) float64 {
	return magnitude * 20.0
}

func MagnitudeRangeDB(deltaM float64) float64 {
	return deltaM * 20.0
}

func (s *EventSet) ShiftDB(deltaDB float64) *EventSet {
	out := make([]Event, s.Len())
	for i, e := range s.Events {
		out[i] = e
		out[i].AmplitudeDB = e.AmplitudeDB + deltaDB
	}
	return NewEventSet(s.Label+"+dB"+formatShift(deltaDB), out)
}

func (s *EventSet) ScaleAmplitudes(factor float64) *EventSet {
	out := make([]Event, s.Len())
	for i, e := range s.Events {
		out[i] = e
		out[i].AmplitudeDB = e.AmplitudeDB * factor
	}
	return NewEventSet(s.Label+"*"+formatShift(factor), out)
}

const (
	DBPerMagnitude = 20.0

	MagnitudeUnit = "M = AmplitudeDB / 20"
)

func formatShift(d float64) string {
	if d >= 0 {
		return fmt.Sprintf("%+.0f", d)
	}
	return fmt.Sprintf("%.0f", d)
}

func formatThreshold(t float64) string {
	return fmt.Sprintf("%.0fdB", t)
}

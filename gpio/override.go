package gpio

type Override uint

const (
	OverrideNone Override = iota
	OverrideInvert
	OverrideAlways0
	OverrideAlways1
)

func (o Override) ApplyTo(v bool) bool {
	switch o {
	case OverrideNone:
		return v
	case OverrideInvert:
		return !v
	case OverrideAlways0:
		return false
	case OverrideAlways1:
		return true
	default:
		return v
	}
}

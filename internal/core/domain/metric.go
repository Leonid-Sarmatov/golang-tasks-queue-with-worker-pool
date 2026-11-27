package domain

type Metric struct {
	Name     string
	Help     string
	KindType KindType
	ReadFunc func() float64
}

func NewMetric(
	name string,
	help string,
	kind KindType,
	readFunc func() float64,
) (Metric, error) {
	switch {
	case readFunc == nil:
		return Metric{}, ErrInvalidMetricReadFunc
	case !IsKindTypeValid(kind):
		return Metric{}, ErrUnKnownKindType
	}
	return Metric{
		Name:     name,
		Help:     help,
		KindType: kind,
		ReadFunc: readFunc,
	}, nil
}

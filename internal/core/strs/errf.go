package strs

import "fmt"

func Errf(inner error, outers ...error) error {
	for _, e := range outers {
		inner = fmt.Errorf("%w: [%w]", e, inner)
	}
	return inner
}

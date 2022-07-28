package coordinate

import "sync"

type Converter interface {
	Convert(cord Coordinate, from, to Standard) (Coordinate, error)
	BatchConvert(cords []Coordinate, from, to Standard) ([]Coordinate, error)
}

var (
	instanceOnc = sync.Once{}
	instance    = &LocalConverter{}
)

func init() {
	instanceOnc.Do(func() {
		instance = &LocalConverter{}
	})
}

func Convert(c Coordinate, from, to Standard) (Coordinate, error) {
	return instance.Convert(c, from, to)
}

// MustConvert same as Convert(), but panics on error
func MustConvert(c Coordinate, from, to Standard) Coordinate {
	result, err := instance.Convert(c, from, to)
	if err != nil {
		panic(err)
	}
	return result
}

func BatchConvert(cs []Coordinate, from, to Standard) ([]Coordinate, error) {
	return instance.BatchConvert(cs, from, to)
}

// MustBatchConvert same as MustBatchConvert(), but panics on error
func MustBatchConvert(cs []Coordinate, from, to Standard) []Coordinate {
	results, err := BatchConvert(cs, from, to)
	if err != nil {
		panic(err)
	}
	return results
}

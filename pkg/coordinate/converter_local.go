package coordinate

import (
	"errors"

	"github.com/suifengtec/gocoord"
)

var (
	// ErrNotImplemented is returned when standard is not added, or conversion is not implemented.
	ErrNotImplemented = errors.New("not implemented")
)

// assert implementation
var _ Converter = &LocalConverter{}

type LocalConverter struct {
}

func (c *LocalConverter) Convert(cord Coordinate, from, to Standard) (Coordinate, error) {
	// FIXME: not sure if every coordinate system use (0, 0)
	if cord.IsZero() {
		return Coordinate{}, nil
	}
	if from == to {
		return cord, nil
	}
	switch {
	case from == StandardGPS && to == StandardAmap:
		pos := gocoord.WGS84ToGCJ02(gocoord.Position{Lon: cord[0], Lat: cord[1]})
		return Coordinate{pos.Lon, pos.Lat}, nil
	case from == StandardAmap && to == StandardGPS:
		pos := gocoord.GCJ02ToWGS84(gocoord.Position{Lon: cord[0], Lat: cord[1]})
		return Coordinate{pos.Lon, pos.Lat}, nil
	}
	return [2]float64{}, ErrNotImplemented
}

func (c *LocalConverter) BatchConvert(cords []Coordinate, from, to Standard) ([]Coordinate, error) {
	var (
		results = make([]Coordinate, 0, len(cords))
		lastErr error
	)
	for _, v := range cords {
		converted, err := c.Convert(v, from, to)
		if err != nil {
			lastErr = err
		}
		results = append(results, converted)
	}
	return results, lastErr
}

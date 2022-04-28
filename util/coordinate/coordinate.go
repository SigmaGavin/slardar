package coordinate

import (
	"fmt"
	"strconv"
)

type Coordinate [2]float64

func (s Coordinate) String() string {
	return fmt.Sprintf("%f,%f", s[0], s[1])
}

func (s Coordinate) IsZero() bool {
	return s[0] == 0 && s[1] == 0
}

func New(lng, lat float64) Coordinate {
	return Coordinate{lng, lat}
}

func NewFromFloat32(lng, lat float32) Coordinate {
	return Coordinate{float64(lng), float64(lat)}
}

func NewFromString(lngstr, latstr string) (Coordinate, error) {
	lng, err := strconv.ParseFloat(lngstr, 64)
	if err != nil {
		return Coordinate{}, err
	}
	lat, err := strconv.ParseFloat(latstr, 64)
	if err != nil {
		return Coordinate{}, err
	}
	return Coordinate{lng, lat}, nil
}

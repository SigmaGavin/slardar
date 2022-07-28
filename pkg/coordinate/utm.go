package coordinate

import (
	"github.com/im7mortal/UTM"
)

// CoordinateUTM utm coordinate(Universal Transverse Mercator)
// https://en.wikipedia.org/wiki/Universal_Transverse_Mercator_coordinate_system
type CoordinateUTM struct {
	Easting    float64
	Northing   float64
	ZoneNumber int
	ZoneLetter string
}

// UTM2GPS convert Universal Transverse Mercator coordinates to a latitude and longitude
func UTM2GPS(in CoordinateUTM) (gps Coordinate, err error) {
	latitude, longitude, err := UTM.ToLatLon(in.Easting, in.Northing, in.ZoneNumber, in.ZoneLetter)
	if err != nil {
		return [2]float64{}, err
	}
	return Coordinate{longitude, latitude}, nil
}

// GPS2UTM convert latitude and longitude to Universal Transverse Mercator coordinates
func GPS2UTM(gps [2]float64, northern bool) (out CoordinateUTM, err error) {
	easting, northing, zoneNumber, zoneLetter, err := UTM.FromLatLon(gps[1], gps[0], northern)
	if err != nil {
		return CoordinateUTM{}, err
	}
	return CoordinateUTM{
		Easting:    easting,
		Northing:   northing,
		ZoneNumber: zoneNumber,
		ZoneLetter: zoneLetter,
	}, nil
}

package coordinate

import (
	"math"
	"testing"

	"github.com/im7mortal/UTM"
)

func round(f float64) float64 { return math.Floor(f + .5) }

type testData struct {
	LonLat Coordinate
	UTM    CoordinateUTM
}

var knownValues = []testData{
	// Aachen, Germany
	{
		Coordinate{6.08389, 50.77535},
		CoordinateUTM{294409, 5628898, 32, "U"},
	},
	// New York, USA
	{
		Coordinate{-74.00597, 40.71435},
		CoordinateUTM{583960, 4507523, 18, "T"},
	},
	// Wellington, New Zealand
	{
		Coordinate{174.77624, -41.28646},
		CoordinateUTM{313784, 5427057, 60, "G"},
	},
	// Capetown, South Africa
	{
		Coordinate{18.42406, -33.92487},
		CoordinateUTM{261878, 6243186, 34, "H"},
	},
	// Mendoza, Argentina
	{
		Coordinate{-68.84405, -32.89018},
		CoordinateUTM{514586, 6360877, 19, "H"},
	},
	// Fairbanks, Alaska, USA
	{
		Coordinate{-147.71639, 64.83778},
		CoordinateUTM{466013, 7190568, 6, "W"},
	},
	// Ben Nevis, Scotland, UK
	{
		Coordinate{-5.00601, 56.79680},
		CoordinateUTM{377486, 6296562, 30, "V"},
	},
}

func TestUTM2GPS(t *testing.T) {
	for i, data := range knownValues {
		res, err := UTM2GPS(data.UTM)
		if err != nil {
			t.Fatal(err.Error())
		}
		if round(data.LonLat[0]) != round(res[0]) {
			t.Errorf("Latitude UTM2GPS case %d", i)
		}
		if round(data.LonLat[1]) != round(res[1]) {
			t.Errorf("Longitude UTM2GPS case %d", i)
		}
	}
}

func TestGPS2UTM(t *testing.T) {
	for i, data := range knownValues {
		res, err := GPS2UTM(data.LonLat, false)
		if err != nil {
			t.Fatal(err.Error())
		}
		if round(data.UTM.Easting) != round(res.Easting) {
			t.Errorf("Easting GPS2UTM case %d", i)
		}
		if round(data.UTM.Northing) != round(res.Northing) {
			t.Errorf("Northing GPS2UTM case %d", i)
		}
		if data.UTM.ZoneLetter != res.ZoneLetter {
			t.Errorf("ZoneLetter GPS2UTM case %d", i)
		}
		if data.UTM.ZoneNumber != res.ZoneNumber {
			t.Errorf("ZoneNumber GPS2UTM case %d", i)
		}
	}
}

var badInputLonLat = []Coordinate{
	{0, -81},
	{0, 85},
	{-185, 0},
	{185, 0},
}

func TestGPS2UTMBadInput(t *testing.T) {
	for i, data := range badInputLonLat {
		_, err := GPS2UTM(data, false)
		if err == nil {
			t.Errorf("Expected error. badInputLonLat TestGPS2UTMBadInput case %d", i)
		}
		if _, ok := err.(UTM.InputError); !ok {
			t.Error("Type of error must be InputError.")
		}
	}
	LonLat := Coordinate{}
	LonLat[0] = 0
	for i := -8000.0; i < 8401.0; i++ {
		LonLat[1] = i / 100
		_, err := GPS2UTM(LonLat, false)
		if err != nil {
			t.Errorf("not cover Latitude %f", i/100)
		}
	}
	LonLat[1] = 0
	for i := -18000.0; i < 18001.0; i++ {
		LonLat[0] = i / 100
		_, err := GPS2UTM(LonLat, false)
		if err != nil {
			t.Errorf("not cover Longitude %f", i/100)
		}
	}
}

var badInputUTM2GPS = []CoordinateUTM{
	// out of range ZoneLetter
	{377486, 6296562, 30, "Y"},
	{377486, 6296562, 30, "B"},
	{377486, 6296562, 30, "I"},
	{377486, 6296562, 30, "i"},
	{377486, 6296562, 30, "O"},
	{377486, 6296562, 30, "o"},
	// out of range ZoneNumber
	{377486, 6296562, 0, "V"},
	{377486, 6296562, 61, "V"},
	// out of range Easting
	{1000000, 6296562, 30, "V"},
	{99999, 6296562, 30, "V"},
	// out of range Northing
	{377486, 10000001, 30, "V"},
	{377486, -1, 30, "V"},
}

func TestUTM2GPSBadInput(t *testing.T) {
	var err error
	for i, data := range badInputUTM2GPS {
		_, err = UTM2GPS(data)
		if err == nil {
			t.Errorf("Expected error. badInputUTM2GPS TestUTM2GPSBadInput case %d", i)
		}
		if _, ok := err.(UTM.InputError); !ok {
			t.Error("Type of error must be InputError.")
		}
	}
	coordinate := CoordinateUTM{
		Easting:    377486,
		Northing:   6296562,
		ZoneNumber: 30,
	}
	_, err = UTM2GPS(coordinate)
	if err == nil {
		t.Error("Expected error. too few arguments")
	}
	if _, ok := err.(UTM.InputError); !ok {
		t.Error("Type of error must be InputError.")
	}
	letters := []string{
		"X", "W", "V", "U", "T", "S", "R", "Q", "P", "N", "M", "L", "K", "J", "H", "G", "F", "E", "D", "C",
		"x", "w", "v", "u", "t", "s", "r", "q", "p", "n", "m", "l", "k", "j", "h", "g", "f", "e", "d", "c",
	}

	for _, letter := range letters {
		coordinate.ZoneLetter = letter
		_, err = UTM2GPS(coordinate)
		if err != nil {
			t.Errorf("letter isn't covered. %s", letter)
		}
	}
}

var coordinate = CoordinateUTM{466013, 7190568, 6, "W"}

func BenchmarkUTM2GPS(b *testing.B) {
	var err error
	for i := 0; i < b.N; i++ {
		if _, err = UTM2GPS(coordinate); err != nil {
			b.Fatal("benchmark fatal BenchmarkUTM2GPS")
		}
	}
}

var LonLat = Coordinate{-147.71639, 64.83778}

func BenchmarkGPS2UTM(b *testing.B) {
	var err error
	for i := 0; i < b.N; i++ {
		if _, err = GPS2UTM(LonLat, false); err != nil {
			b.Fatal("benchmark fatal BenchmarkGPS2UTM")
		}
	}
}

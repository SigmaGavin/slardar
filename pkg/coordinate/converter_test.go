package coordinate

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestConvert(t *testing.T) {
	var cases = []struct {
		input    Coordinate
		from, to Standard
		expect   Coordinate
	}{
		{
			Coordinate{116.269936, 40.087017},
			StandardGPS, StandardAmap,
			Coordinate{116.275992, 40.088249},
		},
	}
	for i, v := range cases {
		got, err := Convert(v.input, v.from, v.to)
		assert.Nil(t, err)
		// FIXME find a method to calculate exactly as amap api returns
		// Coordinate{116.275992838542, 40.088249511719},
		assert.Equalf(t, fmt.Sprintf("%0.6f", v.expect), fmt.Sprintf("%0.6f", got), "failed on case %d", i)
	}
}

func TestConvert_wrappers(t *testing.T) {
	var (
		cs = []Coordinate{
			Coordinate{116.269936, 40.087017},
			Coordinate{116.275992, 40.088249},
		}
		from, to = StandardGPS, StandardAmap
	)
	c := MustConvert(cs[0], from, to)
	assert.False(t, c.IsZero())

	_, err := BatchConvert(cs, from, to)
	assert.Nil(t, err)

	converted := MustBatchConvert(cs, from, to)
	assert.NotEmpty(t, converted)
}

func pseudoCoordinate(i int) Coordinate {
	// [-180, +180]
	// [-90, +90]
	if i%2 == 0 {
		lng := float64(i%180) + 0.123456789
		lat := float64(i%90) + 0.987654321
		return Coordinate{lng, lat}
	}
	lng := -1*float64(i%180) + 0.123456789
	lat := -1*float64(i%90) + 0.987654321
	return Coordinate{lng, lat}
}

// cpu: Intel(R) Core(TM) i7-10510U CPU @ 1.80GHz
// 22923891	        50.15 ns/op	       2 B/op	       0 allocs/op
//
// Apple M1
// 52726105	        22.40 ns/op	       2 B/op	       0 allocs/op
func BenchmarkConvert_GPS2Amap(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Convert(pseudoCoordinate(i), StandardGPS, StandardAmap)
	}
}

// cpu: Intel(R) Core(TM) i7-10510U CPU @ 1.80GHz
// 12688838	        95.81 ns/op	       6 B/op	       0 allocs/op
//
// Apple M1
// 20453688	        56.93 ns/op	       6 B/op	       0 allocs/op
func BenchmarkConvert_Amap2GPS(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Convert(pseudoCoordinate(i), StandardAmap, StandardGPS)
	}
}

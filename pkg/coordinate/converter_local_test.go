package coordinate

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

var (
	testConverter Converter = &LocalConverter{}
)

func TestLocalConverter_Convert(t *testing.T) {
	// Test cases are found with amap api
	// https://restapi.amap.com/v3/assistant/coordinate/convert
	// Doc: https://lbs.amap.com/api/webservice/guide/api/convert

	var cases = []struct {
		input     Coordinate
		from, to  Standard
		expect    Coordinate
		expectErr error
	}{
		{
			Coordinate{}, "", "", Coordinate{}, nil,
		},
		{
			// same from to
			Coordinate{1.23, 4.56}, StandardGPS, StandardGPS,
			Coordinate{1.23, 4.56}, nil,
		},
		{
			Coordinate{116.269936, 40.087017},
			StandardGPS, StandardAmap,
			Coordinate{116.275992, 40.088249}, nil,
		},
		{
			Coordinate{116.275992, 40.088249},
			StandardAmap, StandardGPS,
			Coordinate{116.269936, 40.087017}, nil,
		},
		{
			Coordinate{116.275992, 40.088249},
			StandardGPS, Standard("unknown"),
			Coordinate{0, 0}, ErrNotImplemented,
		},
	}
	for i, v := range cases {
		got, err := testConverter.Convert(v.input, v.from, v.to)
		assert.Equalf(t, v.expectErr, err, "failed on case %d", i)
		// FIXME find a method to calculate exactly as amap api returns
		// Coordinate{116.275992838542, 40.088249511719},
		assert.Equalf(t, fmt.Sprintf("%0.6f", v.expect), fmt.Sprintf("%0.6f", got), "failed on case %d", i)
	}
}

func TestLocalConverter_BatchConvert(t *testing.T) {
	var cases = []struct {
		input     []Coordinate
		from, to  Standard
		expect    []Coordinate
		expectErr error
	}{
		{
			[]Coordinate{{0, 0}, {113.746018880209, 34.355385199653}},
			StandardAmap, Standard("unknown"),
			[]Coordinate{{0, 0}, {0, 0}}, ErrNotImplemented,
		},
		{
			[]Coordinate{{116.269936, 40.087017}, {113.739873, 34.356696}},
			StandardGPS, StandardAmap,
			[]Coordinate{{116.275992, 40.088249}, {113.746018880209, 34.355385199653}}, nil,
		},
		{
			[]Coordinate{{116.275992, 40.088249}, {113.746018880209, 34.355385199653}},
			StandardAmap, StandardGPS,
			[]Coordinate{{116.269936, 40.087017}, {113.739873, 34.356696}}, nil,
		},
	}
	for i, v := range cases {
		got, err := testConverter.BatchConvert(v.input, v.from, v.to)
		assert.Equal(t, v.expectErr, err)
		// FIXME find a method to calculate exactly as amap api returns
		// Coordinate{116.275992838542, 40.088249511719},
		assert.Equalf(t, fmt.Sprintf("%0.6f", v.expect), fmt.Sprintf("%0.6f", got), "failed on case %d", i)
	}
}

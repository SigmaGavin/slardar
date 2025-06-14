package main

import (
	"fmt"

	"gitlab.carizon.work/software/see/infra/hermes/slardar/pkg/coordinate"
)

func main() {
	var (
		c0    = coordinate.Coordinate{118.123456, 34.123456}
		c1    = coordinate.New(118.1, 34.1)
		c2, _ = coordinate.NewFromString("118.2", "34.2")
	)

	result, _ := coordinate.Convert(c0, coordinate.StandardGPS, coordinate.StandardAmap)
	fmt.Println(result)
	// Output: 118.129240,34.122305

	cs := []coordinate.Coordinate{c1, c2}
	results, _ := coordinate.BatchConvert(cs, coordinate.StandardAmap, coordinate.StandardGPS)
	fmt.Println(results)
	// Output: [118.094188,34.101144 118.194385,34.201244]
}

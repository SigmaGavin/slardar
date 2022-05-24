package gmetrics

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewBloomFilter(t *testing.T) {
	bf := NewBloomFilter()
	for i := 0; i < 100; i++ {
		bf.Add(strconv.Itoa(i))
	}
	ex := bf.Contains("1")
	assert.True(t, ex)
}

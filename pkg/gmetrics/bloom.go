package gmetrics

import (
	"github.com/bits-and-blooms/bitset"
)

var _ BloomFilter = (*bloomFilter)(nil)

// BloomFilter is interface for bloom filter
type BloomFilter interface {
	Add(value string)
	Contains(value string) bool
}

var (
	defaultBloomSize uint = 2 << 24
	seeds                 = []uint{7, 11, 13, 31, 37, 61}
)

// bloomFilter is a struct of bloomFilter.
type bloomFilter struct {
	Set   *bitset.BitSet
	Funcs [6]simpleHash
}

// NewBloomFilter creates a single bloomFilter.
func NewBloomFilter() BloomFilter {
	bf := new(bloomFilter)
	for i := 0; i < len(bf.Funcs); i++ {
		bf.Funcs[i] = simpleHash{defaultBloomSize, seeds[i]}
	}
	bf.Set = bitset.New(defaultBloomSize)
	return bf
}

// Add adds a string to the bloomFilter.
func (bf *bloomFilter) Add(value string) {
	for _, f := range bf.Funcs {
		bf.Set.Set(f.hash(value))
	}
}

// Contains checks if the string is in the bloomFilter.
func (bf *bloomFilter) Contains(value string) bool {
	if value == "" {
		return false
	}
	ret := true
	for _, f := range bf.Funcs {
		ret = ret && bf.Set.Test(f.hash(value))
	}
	return ret
}

type simpleHash struct {
	Cap  uint
	Seed uint
}

func (s *simpleHash) hash(value string) uint {
	var result uint = 0
	for i := 0; i < len(value); i++ {
		result = result*s.Seed + uint(value[i])
	}
	return (s.Cap - 1) & result
}

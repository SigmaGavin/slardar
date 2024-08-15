package gmetrics

import (
	"github.com/bits-and-blooms/bitset"
)

var _ BloomFilter = (*blf)(nil)

// BloomFilter is interface for bloom filter
type BloomFilter interface {
	Add(value string)
	Contains(value string) bool
}

var (
	defaultBloomSize uint = 2 << 24
	seeds                 = []uint{7, 11, 13, 31, 37, 61}
)

// blf bloom filter.
type blf struct {
	S  *bitset.BitSet
	Fs [6]sh
}

// NewBloomFilter creates a single bloomFilter.
func NewBloomFilter() BloomFilter {
	bf := new(blf)
	for i := 0; i < len(bf.Fs); i++ {
		bf.Fs[i] = sh{defaultBloomSize, seeds[i]}
	}
	bf.S = bitset.New(defaultBloomSize)
	return bf
}

// Contains 检查是否包含指定字符串.
func (bf *blf) Contains(value string) bool {
	if value == "" {
		return false
	}
	result := true
	for _, f := range bf.Fs {
		result = result && bf.S.Test(f.hash(value))
	}
	return result
}

// Add 添加字符串值.
func (bf *blf) Add(value string) {
	for _, f := range bf.Fs {
		bf.S.Set(f.hash(value))
	}
}

// sh simpleHash
type sh struct {
	C uint // Cap
	S uint // Seed
}

func (s *sh) hash(value string) uint {
	var result uint = 0
	for i := 0; i < len(value); i++ {
		result = result*s.S + uint(value[i])
	}
	return (s.C - 1) & result
}

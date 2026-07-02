package main

import (
	"fmt"
	"hash"
	"math/rand"
	"github.com/spaolacci/murmur3"
	"github.com/google/uuid"
)

const DefaultHashFunctions int = 3

type BloomFilter struct {
	HashFns []hash.Hash32
	Filter []byte
}

func NewBloom (size int) *BloomFilter {
	hashFns := make([]hash.Hash32 , DefaultHashFunctions)
	filter := make([]byte , size)

	for i:= range(DefaultHashFunctions) {
		hashFns[i] = murmur3.New32WithSeed((rand.Uint32()))
	}

	var bf BloomFilter;
	bf.HashFns = hashFns
	bf.Filter = filter

	return &bf
}

func (bf *BloomFilter) GetIndices (key []byte) []uint32 {
	idxs := make([]uint32 , DefaultHashFunctions)
	for i:= range(DefaultHashFunctions) {
		bf.HashFns[i].Write((key))
		val := bf.HashFns[i].Sum32() % uint32(len(bf.Filter) * 8)
		bf.HashFns[i].Reset()
		idxs[i] = val
	}
	return idxs
}

func (bf *BloomFilter) Add(key []byte) { 
	idxs := bf.GetIndices(key)
	for i:= range(idxs) {
		aIdx := idxs[i]/8
		bitIdx := idxs[i]%8
		bf.Filter[aIdx] |= (1 << bitIdx)
	}
}

func (bf *BloomFilter) Check(key []byte) bool {
	var exists bool = true
	idxs := bf.GetIndices(key)
	for i:= range(idxs) {
		aIdx := idxs[i]/8
		bitIdx := idxs[i]%8
		exists = bf.Filter[aIdx] & (1<<bitIdx) > 0
		if !exists {
			return false
		}
	}
	return true
}

func main(){
	bf := NewBloom(16)
	for range(60) {
		id := uuid.New() 
		uuidStr := id.String() 
		bf.Add([]byte (uuidStr))
	}
	fmt.Printf("%v" , bf.Check([]byte(uuid.New().String())))
}

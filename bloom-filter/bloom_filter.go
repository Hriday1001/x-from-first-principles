package main

import (
	"fmt"
	"hash"
	"math/rand"
	"github.com/spaolacci/murmur3"
)

const DefaultHashFunctions int = 3

type BloomFilter struct {
	HashFns []hash.Hash32
	Filter []bool
}

func NewBloom (size int) *BloomFilter {
	hashFns := make([]hash.Hash32 , DefaultHashFunctions)
	filter := make([]bool , size)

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
		val := bf.HashFns[i].Sum32() % uint32(len(bf.Filter))
		bf.HashFns[i].Reset()
		idxs[i] = val
	}
	return idxs
}

func (bf *BloomFilter) Add(key []byte) { 
	idxs := bf.GetIndices(key)
	for i:= range(idxs) {
		bf.Filter[idxs[i]] = true
	}
}

func (bf *BloomFilter) Check(key []byte) bool {
	var exists bool = true
	idxs := bf.GetIndices(key)
	for i:= range(idxs) {
		exists = exists && bf.Filter[idxs[i]]
	}
	return exists
}

func main(){
	bf := NewBloom(16)
	bf.Add([]byte("Hello"))
	bf.Add([]byte("Hi"))
	bf.Add([]byte("Hey"))
	fmt.Printf("%v" , bf.Check([]byte("Heya")))
}

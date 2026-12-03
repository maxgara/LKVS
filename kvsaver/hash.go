package kvsaver

import (
	"hash/fnv"
)

func Hash(s string) uint64 {
	h := fnv.New64a()
	h.Write([]byte(s))
	return h.Sum64()
}

func init() {
	//seed = maphash.MakeSeed()
}

package kvsaver

import (
	"encoding/binary"
	"fmt"
	"os"
	"slices"
	"strings"
)

const HASHBUCKET_COUNT = 10
const UINT64MAX = 18446744073709551615

const FLAG_USE_L2_INDEX = true

// add a metaindex mapping hash buckets to starting search positions in [name]_index
func indexL2(n int64, h uint64, nextBucket *uint64, f *os.File) {
	for h >= *nextBucket {
		fmt.Printf("IndexL2 bucket transition at h=%x byte=%d\n", h, n)
		*nextBucket += UINT64MAX / HASHBUCKET_COUNT
		f.Write(bytes(uint64(n)))
	}
}

func saveKVSlice(slc [][2]string, name string) error {

	kf, err := os.Create(name + "_keys")
	if err != nil {
		return err
	}
	defer kf.Close()
	vf, err := os.Create(name + "_values")
	if err != nil {
		return err
	}
	defer vf.Close()
	hf, err := os.Create(name + "_index")
	if err != nil {
		return err
	}
	var l2f *os.File
	if FLAG_USE_L2_INDEX {
		l2f, err = os.Create(name + "indexL2")
		if err != nil {
			return err
		}
	}
	var nextBucket uint64

	defer hf.Close()

	//add hashes to slice
	hkvs := make([]struct {
		h uint64
		k string
		v string
	}, len(slc))
	for i, t := range slc {
		hkvs[i].k = t[0]
		hkvs[i].v = t[1]
		hkvs[i].h = Hash(t[0]) //use pre-space-escaped keys to compute hashes
	}
	//sort
	cmp := func(a, b struct {
		h uint64
		k string
		v string
	}) int {
		if a.h > b.h {
			return 1
		}
		if a.h < b.h {
			return -1
		}
		return 0
	}
	slices.SortFunc(hkvs, cmp)
	//write to files
	var kfl, vfl uint64
	for _, t := range hkvs {
		k := strings.ReplaceAll(t.k, " ", "\\_")
		v := strings.ReplaceAll(t.v, " ", "\\_")
		h := t.h
		_, err = hf.Write(slices.Concat(bytes(h), bytes(kfl), bytes(vfl)))
		if err != nil {
			return err
		}
		if FLAG_USE_L2_INDEX {
			indexL2(int64(kfl), h, &nextBucket, l2f)
		}

		n, err := kf.Write([]byte(k + " "))
		if err != nil {
			return err
		}
		kfl += uint64(n)

		n, err = vf.Write([]byte(v + " "))
		if err != nil {
			return err
		}
		vfl += uint64(n)

	}
	return nil
	//TODO: l2f.Write()
}

// hiding standard package by accident, but don't think we need it
func bytes(h uint64) []byte {
	b := make([]byte, 8)
	binary.NativeEndian.PutUint64(b, h)
	return b
}

// SaveKVSlice writes slc to name_keys, name_values and name_index.
func SaveKVSlice(slc [][2]string, name string) error {
	return saveKVSlice(slc, name)
}

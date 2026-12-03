package kvsaver

import (
	"encoding/binary"
	"fmt"
	"os"
	"testing"
)

func TestSaveKVSlice(t *testing.T) {
	slc := [][2]string{{"bob", "three"},
		{"jackson", "seven"},
		{"carl", "four"}}
	saveKVSlice(slc, "test0")
	bs, err := os.ReadFile("test0_index")
	if err != nil {
		t.Log("bad read of hashfile")
		t.Fail()
	}
	hs := make([][3]uint64, 3)
	n, err := binary.Decode(bs, binary.NativeEndian, hs)
	if err != nil {
		t.Log("bad decode", err)
		t.Log("buffer size = ", len(bs))
		t.FailNow()
	}
	if n != 8*3*len(slc) {
		t.Log("wrong hash file read size", n)
		t.Fail()
	}
	if hs[0][0] >= hs[1][0] || hs[1][0] >= hs[2][0] {
		t.Log("wrong order")
		t.Fail()
	}
	fmt.Println(hs)
}

func TestSaveKVSliceL2(t *testing.T) {
	if !FLAG_USE_L2_INDEX {
		return
	}
	kvs := GenKVSlice(100)
	err := saveKVSlice(kvs, "test1")
	if err != nil {
		t.Fail()
	}
	bts, err := os.ReadFile("test1indexL2")
	if err != nil {
		t.Fail()
	}
	stat, err := os.Stat("test1indexL2")
	l2c := stat.Size() / 8
	jsize := UINT64MAX / uint64(l2c)
	var jumps []int64
	for i := 0; i < len(bts); i += 8 {
		jmp := int64(binary.NativeEndian.Uint64(bts[i:]))
		jumps = append(jumps, jmp)
	}

	testkeys := []string{"aaa", "bbb", "ccc", "ddd", "eee", "fff", "ggg", "hhh", "iii", "kkk", "lll", "mmm"}
	tests := []struct {
		k      string
		h      uint64
		bucket uint64
		loc    int64
	}{}
	for _, k := range testkeys {
		h := Hash(k)
		bucket := h / jsize
		loc := jumps[bucket]
		fmt.Printf("key=%s -> hash=%x -> bucket=%d -> loc=%x\n", k, h, bucket, loc)
		tests = append(tests, struct {
			k      string
			h      uint64
			bucket uint64
			loc    int64
		}{k: k, h: h, bucket: bucket, loc: loc})
	}
	for i := range tests {
		for j := range tests {
			a, b := tests[i], tests[j]
			if a.h < b.h && a.loc > b.loc {
				t.Fail()
			}
		}
	}
}

func GenKVSlice(n int) [][2]string {
	kvs := [][2]string{}
	keyparts := []string{"ALPHA", "BRAVO", "CHARLIE", "DRAKE", "ELEPHANT", "FRANT", "GARAGE", "HALO", "ICEE", "JOSEPH", "KRAB", "LIMA", "MOSES"}
	valparts := []string{"red", "green", "yellow", "blue", "orange", "white"}
	for i := range n {
		ki := i
		vi := i
		var k, v string
		k = keyparts[ki%len(keyparts)]
		v = valparts[vi%len(valparts)]
		ki /= len(keyparts)
		ki--
		vi /= len(valparts)
		vi--
		for ki >= 0 {
			k = keyparts[ki%len(keyparts)] + "-" + k
			ki /= len(keyparts)
			ki--
		}
		for vi >= 0 {
			v = valparts[vi%len(valparts)] + "-" + v
			vi /= len(valparts)
			vi--
		}
		kvs = append(kvs, [2]string{k, v})
	}
	return kvs
}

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

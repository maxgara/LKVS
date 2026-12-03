package kvreader

import (
	"fmt"
	"os"
	"testing"
)

func TestReadFromFile(t *testing.T) {
	hf, err := os.Open("test0_index")
	if err != nil {
		t.FailNow()
	}
	kf, err := os.Open("test0_keys")
	if err != nil {
		t.FailNow()
	}
	vf, err := os.Open("test0_values")
	if err != nil {
		t.FailNow()
	}
	k, v, err := readFromFile("jackson", hf, kf, vf, "test0indexL2") // l2 index ignored if flag set false
	if err == ERRMATCHFAIL {
		fmt.Println(err)
		t.FailNow()
	}
	if err != nil {
		fmt.Println(err)
		t.FailNow()
	}
	fmt.Println("kvpair:")
	fmt.Println(k, v)
}

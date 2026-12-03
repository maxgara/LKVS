package kvsaver

import (
	"fmt"
	"testing"
)

func TestHash(t *testing.T) {
	h := Hash("testing")
	fmt.Println(h)
}

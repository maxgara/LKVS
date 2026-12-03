package inputparser

import (
	"fmt"
	"io"
	"os"
	"testing"
)

func TestParse(t *testing.T) {
	f, err := os.Open("/Users/maxgara/Desktop/go-code/lkvs/testdata/kv_10gb.csv")
	if err != nil {
		panic(err)
	}
	p := Parser{f: f}
	//kvs := make([][2]string, 10)
	kvs, err := p.Parse(10)
	if err != nil && err != io.EOF {
		t.Fail()
	}
	fmt.Println(kvs)
}

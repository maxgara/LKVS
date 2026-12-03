package kvreader

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"

	"lkvs/kvsaver"
)

// ~10GB dataset across the index, keys and values files.
// Each entry is ~24B index + ~14B key + ~1001B value ≈ 1040B, so 10M entries ≈ 10.4GB.
const (
	name10GB    = "data10gb"
	entries10GB = 10_000_000
	valLen10GB  = 1000
)

func key10GB(i int) string { return fmt.Sprintf("key%010d", i) }

func val10GB(i int) string {
	p := fmt.Sprintf("val%010d-", i)
	return p + strings.Repeat("x", valLen10GB-len(p))
}

// write10GBData streams entries to disk in the same format as kvsaver.SaveKVSlice,
// without holding the dataset in memory.
func write10GBData(t *testing.T) {
	t.Helper()
	create := func(suffix string) (*os.File, *bufio.Writer) {
		f, err := os.Create(name10GB + suffix)
		if err != nil {
			t.Fatal(err)
		}
		return f, bufio.NewWriterSize(f, 1<<20)
	}
	hf, hw := create("_index")
	kf, kw := create("_keys")
	vf, vw := create("_values")

	var kfl, vfl uint64
	ix := make([]byte, 24)
	for i := 0; i < entries10GB; i++ {
		k, v := key10GB(i), val10GB(i)
		binary.NativeEndian.PutUint64(ix[0:8], kvsaver.Hash(k))
		binary.NativeEndian.PutUint64(ix[8:16], kfl)
		binary.NativeEndian.PutUint64(ix[16:24], vfl)
		if _, err := hw.Write(ix); err != nil {
			t.Fatal(err)
		}
		n, err := kw.WriteString(k + " ")
		if err != nil {
			t.Fatal(err)
		}
		kfl += uint64(n)
		n, err = vw.WriteString(v + " ")
		if err != nil {
			t.Fatal(err)
		}
		vfl += uint64(n)
	}
	for _, p := range []struct {
		f *os.File
		w *bufio.Writer
	}{{hf, hw}, {kf, kw}, {vf, vw}} {
		if err := p.w.Flush(); err != nil {
			t.Fatal(err)
		}
		if err := p.f.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

// TestReadFromFile10GB generates ~10GB of data in this directory (once; it is
// reused on later runs and ignored by git) and looks up keys across it.
// Skipped with -short. Delete data10gb_* to regenerate.
func TestReadFromFile10GB(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping 10GB test in -short mode")
	}
	if _, err := os.Stat(name10GB + "_index"); err != nil {
		t.Logf("generating %d entries (~10GB)...", entries10GB)
		write10GBData(t)
	}

	open := func(suffix string) *os.File {
		f, err := os.Open(name10GB + suffix)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { f.Close() })
		return f
	}
	hf, kf, vf := open("_index"), open("_keys"), open("_values")

	for _, i := range []int{0, 1, entries10GB / 2, entries10GB - 1} {
		want := key10GB(i)
		k, v, err := readFromFile(want, hf, kf, vf)
		if err != nil {
			t.Fatalf("entry %d: %v", i, err)
		}
		if k != want || v != val10GB(i) {
			t.Errorf("entry %d: got key %q, value prefix %q", i, k, v[:min(len(v), 20)])
		}
	}

	if _, _, err := readFromFile("missing-key", hf, kf, vf); !errors.Is(err, ERRMATCHFAIL) {
		t.Errorf("missing key: err = %v, want ERRMATCHFAIL", err)
	}
}

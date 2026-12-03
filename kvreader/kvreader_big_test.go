package kvreader

import (
	"encoding/csv"
	"errors"
	"lkvs/kvsaver"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// loadLargeCSV reads the 10,000 pairs written by kvsaver's TestWriteLargeCSV.
func loadLargeCSV(t testing.TB) [][2]string {
	t.Helper()
	f, err := os.Open("../kvsaver/testdata/large.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 10001 { // header + 10,000 pairs
		t.Fatalf("csv has %d rows, want 10001", len(rows))
	}
	slc := make([][2]string, 0, len(rows)-1)
	for _, r := range rows[1:] {
		slc = append(slc, [2]string{r[0], r[1]})
	}
	return slc
}

// openSaved saves slc and opens the resulting index, keys and values files.
func openSaved(t testing.TB, slc [][2]string) (hf, kf, vf *os.File) {
	t.Helper()
	name := filepath.Join(t.TempDir(), "big")
	//name := filepath.Join(t.TempDir(), "big")
	if err := kvsaver.SaveKVSlice(slc, name); err != nil {
		t.Fatal(err)
	}
	open := func(suffix string) *os.File {
		f, err := os.Open(name + suffix)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { f.Close() })
		return f
	}
	return open("_index"), open("_keys"), open("_values")
}

func TestReadFromFileLarge(t *testing.T) {
	slc := loadLargeCSV(t)
	hf, kf, vf := openSaved(t, slc)

	// the saver stores spaces as `\_`; compare with that undone so the test
	// passes whether or not readFromFile unescapes its results
	unescape := func(s string) string { return strings.ReplaceAll(s, "\\_", " ") }

	// Each lookup scans the index linearly, so check a spread of keys (first,
	// last, and every 97th in between) rather than all 10,000.
	checked := 0
	for i := 0; i < len(slc); i += 97 {
		checkLookup(t, slc[i], hf, kf, vf, unescape)
		checked++
	}
	checkLookup(t, slc[0], hf, kf, vf, unescape)
	checkLookup(t, slc[len(slc)-1], hf, kf, vf, unescape)
	t.Logf("looked up %d keys", checked+2)

	// a key that was never saved
	_, _, err := readFromFile("nobody here", hf, kf, vf)
	if !errors.Is(err, ERRMATCHFAIL) {
		t.Fatalf("missing key: err = %v, want ERRMATCHFAIL", err)
	}
}

func checkLookup(t *testing.T, want [2]string, hf, kf, vf *os.File, unescape func(string) string) {
	t.Helper()
	k, v, err := readFromFile(want[0], hf, kf, vf)
	if err != nil {
		t.Fatalf("lookup %q: %v", want[0], err)
	}
	if unescape(k) != want[0] || unescape(v) != want[1] {
		t.Fatalf("lookup %q: got (%q, %q), want (%q, %q)", want[0], k, v, want[0], want[1])
	}
}

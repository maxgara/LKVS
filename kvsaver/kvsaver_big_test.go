package kvsaver

import (
	"encoding/binary"
	"encoding/csv"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var firstNames = strings.Fields(`james mary john patricia robert jennifer michael linda william elizabeth
david barbara richard susan joseph jessica thomas sarah charles karen
christopher lisa daniel nancy matthew betty anthony margaret mark sandra
donald ashley steven kimberly paul emily andrew donna joshua michelle
kenneth carol kevin amanda brian dorothy george melissa timothy deborah
ronald stephanie edward rebecca jason sharon jeffrey laura ryan cynthia
jacob kathleen gary amy nicholas angela eric shirley jonathan anna
stephen brenda larry pamela justin emma scott nicole brandon helen
benjamin samantha samuel katherine gregory christine alexander debra frank rachel
patrick carolyn raymond janet jack maria dennis olivia jerry heather`)

var lastNames = strings.Fields(`smith johnson williams brown jones garcia miller davis rodriguez martinez
hernandez lopez gonzalez wilson anderson thomas taylor moore jackson martin
lee perez thompson white harris sanchez clark ramirez lewis robinson
walker young allen king wright scott torres nguyen hill flores
green adams nelson baker hall rivera campbell mitchell carter roberts
gomez phillips evans turner diaz parker cruz edwards collins reyes
stewart morris morales murphy cook rogers gutierrez ortiz morgan cooper
peterson bailey reed kelly howard ramos kim cox ward richardson
watson brooks chavez wood james bennett gray mendoza ruiz hughes
price alvarez castillo sanders patel myers long ross foster jimenez`)

var smallNumbers = []string{"zero", "one", "two", "three", "four", "five", "six", "seven",
	"eight", "nine", "ten", "eleven", "twelve", "thirteen", "fourteen", "fifteen",
	"sixteen", "seventeen", "eighteen", "nineteen"}

var tensNames = []string{"", "", "twenty", "thirty", "forty", "fifty", "sixty", "seventy", "eighty", "ninety"}

// numberWords spells out 0..9999, e.g. 1234 -> "one thousand two hundred thirty four"
func numberWords(n int) string {
	if n == 0 {
		return "zero"
	}
	var parts []string
	if n >= 1000 {
		parts = append(parts, smallNumbers[n/1000], "thousand")
		n %= 1000
	}
	if n >= 100 {
		parts = append(parts, smallNumbers[n/100], "hundred")
		n %= 100
	}
	if n >= 20 {
		parts = append(parts, tensNames[n/10])
		n %= 10
	}
	if n > 0 {
		parts = append(parts, smallNumbers[n])
	}
	return strings.Join(parts, " ")
}

// largeTestData returns 10,000 unique pairs like {"john smith", "four thousand two hundred fifty six"}
func largeTestData(t testing.TB) [][2]string {
	t.Helper()
	if len(firstNames) != 100 || len(lastNames) != 100 {
		t.Fatalf("want 100 first and 100 last names, got %d and %d", len(firstNames), len(lastNames))
	}
	const total = 10000
	slc := make([][2]string, 0, total)
	seen := make(map[string]bool, total)
	for i := range total {
		key := firstNames[i/100] + " " + lastNames[i%100]
		if seen[key] {
			t.Fatalf("duplicate generated key %q", key)
		}
		seen[key] = true
		slc = append(slc, [2]string{key, numberWords(i)})
	}
	return slc
}

// TestWriteLargeCSV writes the large test data to a CSV file. It only runs when
// KV_WRITE_CSV is set to an output path, e.g. KV_WRITE_CSV=testdata/large.csv go test -run TestWriteLargeCSV
func TestWriteLargeCSV(t *testing.T) {
	path := os.Getenv("KV_WRITE_CSV")
	if path == "" {
		t.Skip("KV_WRITE_CSV not set")
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	w := csv.NewWriter(f)
	w.Write([]string{"key", "value"})
	for _, kv := range largeTestData(t) {
		w.Write(kv[:])
	}
	w.Flush()
	if err := w.Error(); err != nil {
		t.Fatal(err)
	}
}

func TestSaveKVSliceLarge(t *testing.T) {
	slc := largeTestData(t)
	total := len(slc)

	name := filepath.Join(t.TempDir(), "big")
	if err := saveKVSlice(slc, name); err != nil {
		t.Fatal(err)
	}

	keys, err := os.ReadFile(name + "_keys")
	if err != nil {
		t.Fatal(err)
	}
	vals, err := os.ReadFile(name + "_values")
	if err != nil {
		t.Fatal(err)
	}
	idx, err := os.ReadFile(name + "_index")
	if err != nil {
		t.Fatal(err)
	}

	// each index record is 3 x uint64 = 24 bytes
	if len(idx) != total*24 {
		t.Fatalf("index size = %d, want %d", len(idx), total*24)
	}

	// every entry is stored as "<escaped> ", so splitting on ' ' gives total entries + a trailing ""
	gotKeys := strings.Split(string(keys), " ")
	gotVals := strings.Split(string(vals), " ")
	if len(gotKeys) != total+1 || len(gotVals) != total+1 {
		t.Fatalf("got %d keys and %d values, want %d of each", len(gotKeys)-1, len(gotVals)-1, total)
	}

	// check every index record against the data files
	for i, kv := range slc {
		rec := idx[i*24 : (i+1)*24]
		h := binary.NativeEndian.Uint64(rec[0:8])
		kix := binary.NativeEndian.Uint64(rec[8:16])
		vix := binary.NativeEndian.Uint64(rec[16:24])

		if want := Hash(kv[0]); h != want {
			t.Fatalf("record %d: hash = %d, want %d", i, h, want)
		}
		wantKey := strings.ReplaceAll(kv[0], " ", "\\_")
		wantVal := strings.ReplaceAll(kv[1], " ", "\\_")
		if !strings.HasPrefix(string(keys[kix:]), wantKey+" ") {
			t.Fatalf("record %d: key offset %d does not point at %q", i, kix, wantKey)
		}
		if !strings.HasPrefix(string(vals[vix:]), wantVal+" ") {
			t.Fatalf("record %d: value offset %d does not point at %q", i, vix, wantVal)
		}
	}
}

// BenchmarkSaveKVSliceLarge measures saving the 10,000-pair data set to disk.
// Data generation is excluded from the timing.
func BenchmarkSaveKVSliceLarge(b *testing.B) {
	slc := largeTestData(b)
	dir := b.TempDir()
	name := filepath.Join(dir, "bench")

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if err := saveKVSlice(slc, name); err != nil {
			b.Fatal(err)
		}
	}
}

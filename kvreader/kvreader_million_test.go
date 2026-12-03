package kvreader

import (
	"os"
	"strings"
	"testing"
	"time"
)

const millionPairs = 1_000_000

var (
	onesWords = []string{"zero", "one", "two", "three", "four", "five", "six", "seven",
		"eight", "nine", "ten", "eleven", "twelve", "thirteen", "fourteen", "fifteen",
		"sixteen", "seventeen", "eighteen", "nineteen"}
	tensWords = []string{"", "", "twenty", "thirty", "forty", "fifty", "sixty", "seventy", "eighty", "ninety"}
)

// belowThousand spells out 1..999, e.g. 342 -> "three hundred forty two"
func belowThousand(n int) string {
	var parts []string
	if n >= 100 {
		parts = append(parts, onesWords[n/100], "hundred")
		n %= 100
	}
	if n >= 20 {
		parts = append(parts, tensWords[n/10])
		n %= 10
	}
	if n > 0 {
		parts = append(parts, onesWords[n])
	}
	return strings.Join(parts, " ")
}

// numberWords spells out 0..999,999, e.g. 123456 -> "one hundred twenty three thousand four hundred fifty six"
func numberWords(n int) string {
	if n == 0 {
		return "zero"
	}
	var parts []string
	if n >= 1000 {
		parts = append(parts, belowThousand(n/1000), "thousand")
		n %= 1000
	}
	if n > 0 {
		parts = append(parts, belowThousand(n))
	}
	return strings.Join(parts, " ")
}

func TestNumberWords(t *testing.T) {
	for n, want := range map[int]string{
		0: "zero", 5: "five", 20: "twenty", 342: "three hundred forty two",
		1000: "one thousand", 10000: "ten thousand",
		123456: "one hundred twenty three thousand four hundred fifty six",
		999999: "nine hundred ninety nine thousand nine hundred ninety nine",
	} {
		if got := numberWords(n); got != want {
			t.Errorf("numberWords(%d) = %q, want %q", n, got, want)
		}
	}
}

// millionTestData expands the 10,000 pairs in the CSV to 1,000,000 by adding a
// middle name taken from the 100 first names: "john smith" -> "john mary smith".
// Pair i has value numberWords(i).
func millionTestData(t testing.TB) [][2]string {
	t.Helper()
	base := loadLargeCSV(t)

	var firsts []string
	seen := map[string]bool{}
	for _, kv := range base {
		f, _, _ := strings.Cut(kv[0], " ")
		if !seen[f] {
			seen[f] = true
			firsts = append(firsts, f)
		}
	}
	if len(firsts)*len(base) != millionPairs {
		t.Fatalf("%d middle names x %d base pairs != %d", len(firsts), len(base), millionPairs)
	}

	slc := make([][2]string, 0, millionPairs)
	for _, middle := range firsts {
		for _, kv := range base {
			first, last, _ := strings.Cut(kv[0], " ")
			slc = append(slc, [2]string{first + " " + middle + " " + last, numberWords(len(slc))})
		}
	}
	return slc
}

// BenchmarkMillion compares the three lookup strategies on 1,000,000 pairs.
func BenchmarkMillion(b *testing.B) {
	if testing.Short() {
		b.Skip("skipping 1M-pair benchmark in short mode")
	}
	slc := millionTestData(b)

	start := time.Now()
	hf, kf, vf := openSaved(b, slc)
	b.Logf("saved %d pairs in %v", len(slc), time.Since(start).Round(time.Millisecond))
	for _, f := range []*os.File{hf, kf, vf} {
		if info, err := f.Stat(); err == nil {
			b.Logf("%s: %d bytes", info.Name(), info.Size())
		}
	}

	cases := []struct {
		name string
		idx  int // index into slc, or -1 for a key that isn't saved
	}{
		{"first", 0},
		{"middle", len(slc) / 2},
		{"last", len(slc) - 1},
		{"missing", -1},
	}
	keyOf := func(idx int) string {
		if idx < 0 {
			return "nobody here"
		}
		return slc[idx][0]
	}
	// both strategies return the stored (space-escaped) value
	check := func(b *testing.B, idx int, val string, ok bool) {
		if idx < 0 {
			if ok {
				b.Fatal("found a key that was never saved")
			}
			return
		}
		if want := strings.ReplaceAll(slc[idx][1], " ", "\\_"); !ok || val != want {
			b.Fatalf("got (%q, %v), want %q", val, ok, want)
		}
	}

	// index lookup (readFromFile)
	b.Run("index", func(b *testing.B) {
		for _, c := range cases {
			b.Run(c.name, func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					_, val, err := readFromFile(keyOf(c.idx), hf, kf, vf)
					if c.idx < 0 {
						if err != ERRMATCHFAIL {
							b.Fatalf("err = %v, want ERRMATCHFAIL", err)
						}
						continue
					}
					check(b, c.idx, val, err == nil)
				}
			})
		}
	})

	// read both files completely for every lookup, then search the strings
	b.Run("readall+search", func(b *testing.B) {
		for _, c := range cases {
			b.Run(c.name, func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					keys, err := os.ReadFile(kf.Name())
					if err != nil {
						b.Fatal(err)
					}
					vals, err := os.ReadFile(vf.Name())
					if err != nil {
						b.Fatal(err)
					}
					val, ok := scanLookup(string(keys), string(vals), keyOf(c.idx))
					check(b, c.idx, val, ok)
				}
			})
		}
	})

	// files already in memory: only the string search is timed
	b.Run("search-only", func(b *testing.B) {
		keysB, err := os.ReadFile(kf.Name())
		if err != nil {
			b.Fatal(err)
		}
		valsB, err := os.ReadFile(vf.Name())
		if err != nil {
			b.Fatal(err)
		}
		keys, vals := string(keysB), string(valsB)
		for _, c := range cases {
			b.Run(c.name, func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					val, ok := scanLookup(keys, vals, keyOf(c.idx))
					check(b, c.idx, val, ok)
				}
			})
		}
	})
}

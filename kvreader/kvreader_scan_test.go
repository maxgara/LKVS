package kvreader

import (
	"os"
	"strings"
	"testing"
)

// scanLookup finds key in the keys file contents, then returns the value stored
// at the same entry position in the values file contents. Both files are
// sequences of space-terminated, space-escaped entries ("john\_smith ").
func scanLookup(keys, vals, key string) (val string, ok bool) {
	needle := strings.ReplaceAll(key, " ", "\\_") + " "
	pos := 0
	for {
		i := strings.Index(keys[pos:], needle)
		if i < 0 {
			return "", false
		}
		pos += i
		// must be a whole entry, not the tail of a longer key
		if pos == 0 || keys[pos-1] == ' ' {
			break
		}
		pos++
	}
	n := strings.Count(keys[:pos], " ") // entry number of the key

	v := vals
	for range n {
		v = v[strings.IndexByte(v, ' ')+1:]
	}
	return v[:strings.IndexByte(v, ' ')], true
}

func TestScanLookup(t *testing.T) {
	keys := "bob jackson carl ann\\_lee "
	vals := "three seven four twenty\\_one "
	for key, want := range map[string]string{
		"bob": "three", "jackson": "seven", "carl": "four", "ann lee": "twenty\\_one",
	} {
		if got, ok := scanLookup(keys, vals, key); !ok || got != want {
			t.Errorf("scanLookup(%q) = %q, %v; want %q", key, got, ok, want)
		}
	}
	// "lee" only appears inside "ann\_lee", "ob" only inside "bob"
	for _, key := range []string{"lee", "ob", "nobody"} {
		if got, ok := scanLookup(keys, vals, key); ok {
			t.Errorf("scanLookup(%q) = %q, want not found", key, got)
		}
	}
}

// BenchmarkScanLarge is the "read everything and search the strings" alternative
// to the index lookup in BenchmarkReadFromFileLarge, on the same 10,000 pairs.
func BenchmarkScanLarge(b *testing.B) {
	slc := loadLargeCSV(b)
	_, kf, vf := openSaved(b, slc)

	cases := []struct {
		name string
		idx  int // index into slc, or -1 for a key that isn't saved
	}{
		{"first", 0},
		{"middle", len(slc) / 2},
		{"last", len(slc) - 1},
		{"missing", -1},
	}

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
	keyOf := func(idx int) string {
		if idx < 0 {
			return "nobody here"
		}
		return slc[idx][0]
	}

	// every lookup reads both files completely from disk, then searches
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

package kvreader

import "testing"

// BenchmarkReadFromFileLarge measures a single readFromFile lookup against the
// 10,000-pair data set. The index is scanned linearly, so cost should grow with
// the key's position; "missing" scans the whole index.
func BenchmarkReadFromFileLarge(b *testing.B) {
	slc := loadLargeCSV(b)
	hf, kf, vf := openSaved(b, slc)

	cases := []struct {
		name string
		key  string
		ok   bool
	}{
		{"first", slc[0][0], true},
		{"middle", slc[len(slc)/2][0], true},
		{"last", slc[len(slc)-1][0], true},
		{"missing", "nobody here", false},
	}
	for _, c := range cases {
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				_, _, err := readFromFile(c.key, hf, kf, vf)
				if c.ok && err != nil {
					b.Fatal(err)
				}
				if !c.ok && err != ERRMATCHFAIL {
					b.Fatalf("err = %v, want ERRMATCHFAIL", err)
				}
			}
		})
	}
}

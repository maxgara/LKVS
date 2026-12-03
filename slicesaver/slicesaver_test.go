package slicesaver

import "testing"

func TestSaveStringSlice(t *testing.T) {
	s := []string{"acb", "123", "x y z"}
	SaveStringSlice(s, "test0")
}

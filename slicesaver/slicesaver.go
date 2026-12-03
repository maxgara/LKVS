package slicesaver

import (
	"os"
	"strings"
)

func SaveStringSlice(slc []string, name string) error {
	f, err := os.Create(name)
	if err != nil {
		return err
	}
	defer f.Close()
	for _, s := range slc {
		s = strings.ReplaceAll(s, " ", "\\_")
		f.Write([]byte(s + " "))
		if err != nil {
			return err
		}
	}
	return nil
}

package kvreader

//read value using an index file consisting of 24 byte entries listing keyhash(uint64),keypos(int64),valuepos(int64)
// keypos and valuepos refer to start locations in files [name]_keys and [name]_values

import (
	"encoding/binary"
	"errors"
	"io"
	"lkvs/kvsaver"
	"os"
	"strings"
)

const STRBUFFERSIZE = 2048
const KEYBUFFERSIZE = 128000 - (128000 % 24) //os page cache, sized down so an array of hash+keyidx+validx is aligned

var ERRMATCHFAIL error

func init() {
	ERRMATCHFAIL = errors.New("MATCHFAIL")
}

func readFromFile(k string, hf *os.File, kf *os.File, vf *os.File) (key, val string, err error) {
	target := kvsaver.Hash(k)
	buf := make([]byte, KEYBUFFERSIZE)
	var fp int64
	info, err := hf.Stat()
	if err != nil {
		return
	}
	hfl := info.Size()
	for fp < hfl {
		var n int
		n, err = hf.ReadAt(buf, fp)
		fp += int64(n)
		if err != nil && err != io.EOF {
			return
		}
		if n%24 != 0 {
			err = errors.New("unexpected read size in hashfile")
			return
		}
		buf = buf[:n]
		var i int
		for i < len(buf) {
			chunk := buf[i : i+24]
			i += 24
			h := binary.NativeEndian.Uint64(chunk[:8])
			if h != target {
				continue
			}

			kix := int64(binary.NativeEndian.Uint64(chunk[8:16]))
			vix := int64(binary.NativeEndian.Uint64(chunk[16:24]))
			//retrieve identified key and value
			sbuf := make([]byte, STRBUFFERSIZE)
			n, err = kf.ReadAt(sbuf, kix)
			if err != nil && err != io.EOF {
				return
			}
			str := string(sbuf[:n])
			end := strings.IndexByte(str, ' ')
			if end == -1 {
				err = errors.New("key did not fit in buffer")
				return
			}
			key = str[:end]

			n, err = vf.ReadAt(sbuf, vix)
			if err != nil && err != io.EOF {
				return
			}
			str = string(sbuf[:n])
			end = strings.IndexByte(str, ' ')
			if end == -1 {
				err = errors.New("value did not fit in buffer")
				return
			}
			val = str[:end]
			err = nil
			return
		}
	}
	err = ERRMATCHFAIL
	return
}

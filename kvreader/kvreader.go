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
const FLAG_USE_L2_INDEX = true

var ERRMATCHFAIL = errors.New("MATCHFAIL")

// retreive kv pair from indexed data on disk
func readFromFile(k string, hf *os.File, kf *os.File, vf *os.File, l2fname ...string) (key, val string, err error) {
	target := kvsaver.Hash(k)
	buf := make([]byte, KEYBUFFERSIZE)
	var fp int64
	info, err := hf.Stat()
	if err != nil {
		return
	}
	hfl := info.Size()
	if FLAG_USE_L2_INDEX {
		if len(l2fname) != 1 {
			panic("l2fname len != 1")
		}
		fp = l2Lookup(l2fname[0], target)
	}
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

func l2Lookup(f string, h uint64) int64 {
	bts, err := os.ReadFile(f)
	if err != nil {
		panic(err)
	}
	stat, err := os.Stat(f)
	if err != nil {
		panic(err)
	}
	l2c := stat.Size() / 8
	stride := kvsaver.UINT64MAX / uint64(l2c)
	bucket := h / stride
	jmp := int64(binary.NativeEndian.Uint64(bts[bucket*8:]))
	return jmp
}

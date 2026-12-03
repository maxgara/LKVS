package inputparser

import (
	"errors"
	"io"
	"os"
)

const READBUFSIZE = 16384 * 32   //macos page size times desired multiplyer
const REMAINDERLENGTHMAX = 16384 //largest allowed section with no complete kv pair
var ERR_NOVALUE = errors.New("PARSER_ERROR_NOVALUE")
var ERR_MULTIPLEVALUES = errors.New("PARSER_ERROR_MULTIPLE_VALUES")
var ERR_REMAINDERLENGTH = errors.New("PARSER_ERROR_REMAINDER_LENGTH")
var ERR_KVSFULL = errors.New("PARSER_ERROR_KVS_FULL")

type Parser struct {
	f *os.File
	i int64 //index in f
}

// parse f into a slice of pairs kvs. Stops when lim pairs have been parsed or f ends. Returns EOF at end of f.
// I think I made this needlessly complicated
func (p *Parser) Parse(lim int) ([][2]string, error) {
	var err error
	kvs := [][2]string{}
	p.f.Seek(p.i, 0)
	buff := make([]byte, READBUFSIZE)
	var re []byte
	var m int
	for err == nil {
		//extract complete pairs from current each buffer, reprocess remainder
		free := buff[len(re):]
		m, err = p.f.Read(free)
		if err != nil && err != io.EOF {
			panic(err)
		}
		bfill := len(re) + m
		var ee error
		re, ee = extract(buff[:bfill], &kvs, lim)
		if ee != nil && ee != ERR_KVSFULL {
			panic(ee)
		}
		//move remainder to start of buffer, set file index so if function returns then buffer section is re-read next call.
		p.i += int64(m - len(re))
		if ee == ERR_KVSFULL {
			break
		}
		copy(buff, re)
	}
	return kvs, err
}

func extract(chars []byte, kvs *[][2]string, lim int) (re []byte, err error) {
	var start int
	comma := -1
	//extract keys in buffer
	for i, c := range chars {
		if len(*kvs) >= lim {
			err = ERR_KVSFULL
			return
		}
		if c == ',' {
			if comma != -1 {
				err = ERR_MULTIPLEVALUES
				return
			}
			comma = i
			continue
		}
		if c == '\n' {
			if comma == -1 {
				err = ERR_NOVALUE
				return
			}
			k := string(chars[start:comma])
			v := string(chars[comma:i])
			comma = -1
			start = i + 1
			*kvs = append(*kvs, [2]string{k, v})
		}
	}
	//set remainder and return
	if start >= len(chars) {
		return
	}
	re = chars[start:]
	if len(re) > REMAINDERLENGTHMAX {
		err = ERR_REMAINDERLENGTH
	}
	return
}

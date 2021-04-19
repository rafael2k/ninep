package ninep

import "encoding/binary"

//PutStr encodes the string with the
//length prefix and then returns the
//number of bytes written.
func PutStr(b []byte, s string) int {
	l := len(s)
	binary.LittleEndian.PutUint16(b, uint16(l))
	copy(b[2:], s)
	return l + 2
}

//GetStr decodes the string using
//the length prefix and returns the
//number of bytes read and the string.
func GetStr(b []byte) (int, string) {
	size := binary.LittleEndian.Uint16(b)
	return int(size) + 2, string(b[2 : 2+size])
}

type Rerror struct {
	tag uint16
	Err string
}

func (r *Rerror) Type() byte            { return rerror }
func (r *Rerror) Tag() uint16           { return r.tag }
func (r *Rerror) Size() int             { return 2 + len(r.Err) }
func (r *Rerror) Encode(b []byte) error { PutStr(b, r.Err); return nil }
func (r *Rerror) Decode(b []byte) error { _, r.Err = GetStr(b); return nil }

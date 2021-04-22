package ninep

import "encoding/binary"

func putStr(b []byte, s string) int {
	l := len(s)
	binary.LittleEndian.PutUint16(b, uint16(l))
	copy(b[2:], s)
	return l + 2
}

func getStr(b []byte) (int, string) {
	size := binary.LittleEndian.Uint16(b)
	return int(size) + 2, string(b[2 : 2+size])
}

func Readbuf(t *Tread, b []byte) {
	count := int(t.Count)
	off := int(t.Off)
	if off >= len(b) {
		t.Respond(&Rread{Data: []byte{}}, "")
		return
	}
	if off+count > len(b) {
		count = len(b) - off
	}
	t.Respond(&Rread{Data: b[off : off+count]}, "")
}

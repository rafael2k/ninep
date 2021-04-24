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

//ReadBuf is a halper function that
//takes the offset and count specified
//within the Tread requests and uses
//them to slice b and respond.
func ReadBuf(t *Tread, b []byte) {
	count := int(t.Count)
	off := int(t.Offset)
	if off >= len(b) {
		t.Respond(&Rread{Data: []byte{}}, nil)
		return
	}
	if off+count > len(b) {
		count = len(b) - off
	}
	t.Respond(&Rread{Data: b[off : off+count]}, nil)
}

//ReadDir is a helper function that
//is used to respond to Tread messages
//on directories. The dirs slice should
//contain all of the files within the
//directory.
func ReadDir(t *Tread, dirs []Dir) {
	//This sucks
	size := 0
	for _, d := range dirs {
		size += d.size()
	}
	b := make([]byte, size)
	n := 0
	for _, d := range dirs {
		d.encode(b[n:])
		n += d.size()
	}
	ReadBuf(t, b)
}

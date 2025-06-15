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

// ReadBuf is a helper function that
// takes the offset and count specified
// within the Tread requests and uses
// them to slice b and respond.
func ReadBuf(t *Tread, b []byte) {
	count := int(t.Count)
	off := int(t.Offset)
	if off >= len(b) {
		t.Respond([]byte{})
		return
	}
	if off+count > len(b) {
		count = len(b) - off
	}
	t.Respond(b[off : off+count])
}

// ReadDir is a helper function that
// is used to respond to Tread messages
// on directories. The dirs slice should
// contain all of the files within the
// directory.
func ReadDir(t *Tread, dirs []Dir) {
	// This still sucks.
	bufSize := 0
	start := 0
	for n := 0; n < int(t.Offset) && start < len(dirs); {
		n += dirs[start].size()
		start++
	}
	end := start
	for end < len(dirs) {
		n := dirs[end].size()
		if bufSize+n > int(t.Count) {
			break
		}
		bufSize += n
		end++
	}
	b := make([]byte, bufSize)
	n := 0
	for i := start; i < end; i++ {
		dirs[i].encode(b[n:])
		n += dirs[i].size()
	}
	t.Respond(b)
}

package ninep

import (
	"bytes"
	"testing"
)

func TestVersion(t *testing.T) {
	v := &Tversion{nil, Version{tag: 0, IOUnit: 8192, Version: Ninep2000}}
	b := make([]byte, v.Size())
	v.Encode(b)

	samVers1 := []byte{0x00, 0x20, 0x00, 0x00, 0x06, 0x00, 0x39, 0x50, 0x32, 0x30, 0x32, 0x30}
	if bytes.Compare(samVers1, b) != 0 {
		t.Log(samVers1)
		t.Log(b)
		t.Fatal("mismatch from plan9 generated")
	}

	v2 := &Rversion{}
	v2.Decode(b)

	if v.Version != v2.Version {
		t.Log(v)
		t.Log(v2)
		t.Fatal("Version mismatch")
	}
}

package ninep

import (
	"bytes"
	"testing"
)

func TestVersion(t *testing.T) {
	b := &bytes.Buffer{}
	h := Header{0, &Conn{b}}
	v := &Tversion{h, Version{IOUnit: 8192, Version: Ninep2020}}
	h.respond(v)

	samVers1 := []byte{0x13, 0x00, 0x00, 0x00, 0x64, 0x00, 0x00, 0x00, 0x20, 0x00, 0x00, 0x06, 0x00, 0x39, 0x50, 0x32, 0x30, 0x32, 0x30}
	bb := b.Bytes()
	if bytes.Compare(samVers1, bb) != 0 {
		t.Log(samVers1)
		t.Log(bb)
		t.Fatal("mismatch from plan9 generated")
	}
	m, err := ReadMsg(b)
	if err != nil {
		t.Fatal(err)
	}
	//stomp the conn address to make comparison easier
	v.Header.c = nil
	v2 := m.(*Tversion)
	if *v != *v2 {
		t.Log(v)
		t.Log(v2)
		t.Fatal("Version mismatch")
	}
}

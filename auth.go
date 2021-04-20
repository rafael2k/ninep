package ninep

import "encoding/binary"

type Tauth struct {
	rf    respFunc
	tag   uint16
	Afid  uint32
	Uname string
	Aname string
}

func (t *Tauth) Type() byte  { return tauth }
func (t *Tauth) Tag() uint16 { return t.tag }

func (t *Tauth) Respond(r *Rauth, err string) {
	if r != nil {
		r.tag = t.tag
	}
	t.rf(t, r, err)
}

func (t *Tauth) Size() int {
	return 4 + 2 + len(t.Uname) + 2 + len(t.Aname)
}

func (t *Tauth) Encode(b []byte) error {
	binary.LittleEndian.PutUint32(b, t.Afid)
	n := PutStr(b[4:], t.Uname)
	PutStr(b[4+n:], t.Aname)
	return nil
}

func (t *Tauth) Decode(data []byte) error {
	t.Afid = binary.LittleEndian.Uint32(data)
	var n int
	n, t.Uname = GetStr(data[4:])
	_, t.Aname = GetStr(data[4+n:])
	return nil
}

type Rauth struct {
	tag uint16
	Qid
}

func (r *Rauth) Type() byte  { return rauth }
func (r *Rauth) Tag() uint16 { return r.tag }

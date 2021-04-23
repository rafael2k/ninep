package ninep

import "encoding/binary"

type Tauth struct {
	rf    respFunc
	t     uint16
	Afid  uint32
	Uname string
	Aname string
}

func (t *Tauth) typ() byte  { return tauth }
func (t *Tauth) tag() uint16 { return t.t }

func (t *Tauth) Respond(r *Rauth, err string) {
	if r != nil {
		r.t = t.t
	}
	t.rf(t, r, err)
}

func (t *Tauth) size() int {
	return 4 + 2 + len(t.Uname) + 2 + len(t.Aname)
}

func (t *Tauth) encode(b []byte) error {
	binary.LittleEndian.PutUint32(b, t.Afid)
	n := putStr(b[4:], t.Uname)
	putStr(b[4+n:], t.Aname)
	return nil
}

func (t *Tauth) decode(data []byte) error {
	t.Afid = binary.LittleEndian.Uint32(data)
	var n int
	n, t.Uname = getStr(data[4:])
	_, t.Aname = getStr(data[4+n:])
	return nil
}

type Rauth struct {
	t uint16
	Qid
}

func (r *Rauth) typ() byte  { return rauth }
func (r *Rauth) tag() uint16 { return r.t }

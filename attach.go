package ninep

import "encoding/binary"

type Tattach struct {
	rf    respFunc
	t     uint16
	Fid   uint32
	Afid  uint32
	Uname string
	Aname string
}

func (t *Tattach) typ() byte  { return tattach }
func (t *Tattach) tag() uint16 { return t.t }

func (t *Tattach) Respond(r *Rattach, err string) {
	if r != nil {
		r.t = t.t
	}
	t.rf(t, r, err)
}

func (t *Tattach) size() int {
	return 4 + 4 + 2 + len(t.Uname) + 2 + len(t.Aname)
}

func (t *Tattach) encode(b []byte) error {
	binary.LittleEndian.PutUint32(b, t.Fid)
	binary.LittleEndian.PutUint32(b[4:], t.Afid)
	n := putStr(b[8:], t.Uname)
	putStr(b[8+n:], t.Aname)
	return nil
}

func (t *Tattach) decode(b []byte) error {
	t.Fid = binary.LittleEndian.Uint32(b)
	t.Afid = binary.LittleEndian.Uint32(b[4:])
	var n int
	n, t.Uname = getStr(b[8:])
	_, t.Aname = getStr(b[8+n:])
	return nil
}

type Rattach struct {
	t uint16
	Qid
}

func (r *Rattach) tag() uint16 { return r.t }
func (r *Rattach) typ() byte  { return rattach }

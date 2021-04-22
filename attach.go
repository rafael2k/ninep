package ninep

import "encoding/binary"

type Tattach struct {
	rf    respFunc
	tag   uint16
	Fid   uint32
	Afid  uint32
	Uname string
	Aname string
}

func (t *Tattach) Type() byte  { return tattach }
func (t *Tattach) Tag() uint16 { return t.tag }

func (t *Tattach) Respond(r *Rattach, err string) {
	if r != nil {
		r.tag = t.tag
	}
	t.rf(t, r, err)
}

func (t *Tattach) Size() int {
	return 4 + 4 + 2 + len(t.Uname) + 2 + len(t.Aname)
}

func (t *Tattach) Encode(b []byte) error {
	binary.LittleEndian.PutUint32(b, t.Fid)
	binary.LittleEndian.PutUint32(b[4:], t.Afid)
	n := putStr(b[8:], t.Uname)
	putStr(b[8+n:], t.Aname)
	return nil
}

func (t *Tattach) Decode(b []byte) error {
	t.Fid = binary.LittleEndian.Uint32(b)
	t.Afid = binary.LittleEndian.Uint32(b[4:])
	var n int
	n, t.Uname = getStr(b[8:])
	_, t.Aname = getStr(b[8+n:])
	return nil
}

type Rattach struct {
	tag uint16
	Qid
}

func (r *Rattach) Tag() uint16 { return r.tag }
func (r *Rattach) Type() byte  { return rattach }

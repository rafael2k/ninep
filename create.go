package ninep

import "encoding/binary"

type Tcreate struct {
	rf   respFunc
	t    uint16
	Fid  uint32
	Name string
	Perm uint32
	Mode byte
}

func (t *Tcreate) typ() byte  { return tcreate }
func (t *Tcreate) tag() uint16 { return t.t }
func (t *Tcreate) size() int   { return 4 + 2 + len(t.Name) + 4 + 1 }

func (t *Tcreate) Respond(r *Rcreate, err string) {
	if r != nil {
		r.t = t.t
	}
	t.rf(t, r, err)
}

func (t *Tcreate) encode(b []byte) error {
	binary.LittleEndian.PutUint32(b, t.Fid)
	n := putStr(b[4:], t.Name)
	binary.LittleEndian.PutUint32(b[4+n:], t.Perm)
	b[4+4+n] = t.Mode
	return nil
}

func (t *Tcreate) decode(b []byte) error {
	t.Fid = binary.LittleEndian.Uint32(b)
	var n int
	n, t.Name = getStr(b[4:])
	t.Perm = binary.LittleEndian.Uint32(b[4+n:])
	t.Mode = b[4+4+n]
	return nil
}

type Rcreate struct {
	t uint16
	Qid
	IOUnit uint32
}

func (r *Rcreate) size() int   { return r.Qid.size() + 4 }
func (r *Rcreate) tag() uint16 { return r.t }
func (r *Rcreate) typ() byte  { return rcreate }

func (r *Rcreate) encode(b []byte) error {
	r.Qid.encode(b)
	binary.LittleEndian.PutUint32(b[13:], r.IOUnit)
	return nil
}

func (r *Rcreate) decode(b []byte) error {
	r.Qid.decode(b)
	r.IOUnit = binary.LittleEndian.Uint32(b[13:])
	return nil
}

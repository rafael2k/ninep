package ninep

import "encoding/binary"

type Tcreate struct {
	rf   respFunc
	tag  uint16
	Fid  uint32
	Name string
	Perm uint32
	Mode byte
}

func (t *Tcreate) Type() byte  { return tcreate }
func (t *Tcreate) Tag() uint16 { return t.tag }
func (t *Tcreate) Size() int   { return 4 + 2 + len(t.Name) + 4 + 1 }

func (t *Tcreate) Respond(r *Rcreate, err string) {
	if r != nil {
		r.tag = t.tag
	}
	t.rf(t, r, err)
}

func (t *Tcreate) Encode(b []byte) error {
	binary.LittleEndian.PutUint32(b, t.Fid)
	n := PutStr(b[4:], t.Name)
	binary.LittleEndian.PutUint32(b[4+n:], t.Perm)
	b[4+4+n] = t.Mode
	return nil
}

func (t *Tcreate) Decode(b []byte) error {
	t.Fid = binary.LittleEndian.Uint32(b)
	var n int
	n, t.Name = GetStr(b[4:])
	t.Perm = binary.LittleEndian.Uint32(b[4+n:])
	t.Mode = b[4+4+n]
	return nil
}

type Rcreate struct {
	tag uint16
	Qid
	IOUnit uint32
}

func (r *Rcreate) Size() int   { return r.Qid.Size() + 4 }
func (r *Rcreate) Tag() uint16 { return r.tag }
func (r *Rcreate) Type() byte  { return rcreate }

func (r *Rcreate) Encode(b []byte) error {
	r.Qid.Encode(b)
	binary.LittleEndian.PutUint32(b[13:], r.IOUnit)
	return nil
}

func (r *Rcreate) Decode(b []byte) error {
	r.Qid.Decode(b)
	r.IOUnit = binary.LittleEndian.Uint32(b[13:])
	return nil
}

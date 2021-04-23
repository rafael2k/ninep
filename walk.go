package ninep

import "encoding/binary"

type Twalk struct {
	rf     respFunc
	t      uint16
	Fid    uint32
	NewFid uint32
	Names  []string
}

func (t *Twalk) typ() byte  { return twalk }
func (t *Twalk) tag() uint16 { return t.t }

func (t *Twalk) Respond(r *Rwalk, err string) {
	if r != nil {
		r.t = t.t
	}
	t.rf(t, r, err)
}

func (t *Twalk) size() int {
	s := 4 + 4 + 2
	for i := range t.Names {
		s += 2 + len(t.Names[i])
	}
	return s
}

func (t *Twalk) encode(dst []byte) error {
	binary.LittleEndian.PutUint32(dst, t.Fid)
	binary.LittleEndian.PutUint32(dst[4:], t.NewFid)
	binary.LittleEndian.PutUint16(dst[8:], uint16(len(t.Names)))
	off := 10
	for i := range t.Names {
		off += putStr(dst[off:], t.Names[i])
	}
	return nil
}

func (t *Twalk) decode(src []byte) error {
	t.Fid = binary.LittleEndian.Uint32(src)
	t.NewFid = binary.LittleEndian.Uint32(src[4:])
	s := binary.LittleEndian.Uint16(src[8:])
	t.Names = make([]string, s)
	off := 10
	n := 0
	for i := range t.Names {
		n, t.Names[i] = getStr(src[off:])
		off += n
	}
	return nil
}

type Rwalk struct {
	t    uint16
	Qids []Qid
}

func (r *Rwalk) size() int   { return 2 + 13*len(r.Qids) }
func (r *Rwalk) typ() byte  { return rwalk }
func (r *Rwalk) tag() uint16 { return r.t }

func (r *Rwalk) encode(dst []byte) error {
	binary.LittleEndian.PutUint16(dst, uint16(len(r.Qids)))
	off := 2
	for i := range r.Qids {
		r.Qids[i].encode(dst[off:])
		off += 13
	}
	return nil
}

func (r *Rwalk) decode(src []byte) error {
	s := binary.LittleEndian.Uint16(src)
	r.Qids = make([]Qid, s)
	off := 2
	for i := range r.Qids {
		r.Qids[i].decode(src[off:])
		off += 13
	}
	return nil
}

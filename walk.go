package ninep

import "encoding/binary"

type Twalk struct {
	rf     respFunc
	tag    uint16
	Fid    uint32
	NewFid uint32
	Names  []string
}

func (t *Twalk) Type() byte  { return twalk }
func (t *Twalk) Tag() uint16 { return t.tag }

func (t *Twalk) Respond(r *Rwalk, err string) {
	if r != nil {
		r.tag = t.tag
	}
	t.rf(t, r, err)
}

func (t *Twalk) Size() int {
	s := 4 + 4 + 2
	for i := range t.Names {
		s += 2 + len(t.Names[i])
	}
	return s
}

func (t *Twalk) Encode(dst []byte) error {
	binary.LittleEndian.PutUint32(dst, t.Fid)
	binary.LittleEndian.PutUint32(dst[4:], t.NewFid)
	binary.LittleEndian.PutUint16(dst[8:], uint16(len(t.Names)))
	off := 10
	for i := range t.Names {
		off += putStr(dst[off:], t.Names[i])
	}
	return nil
}

func (t *Twalk) Decode(src []byte) error {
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
	tag  uint16
	Qids []Qid
}

func (r *Rwalk) Size() int   { return 2 + 13*len(r.Qids) }
func (r *Rwalk) Type() byte  { return rwalk }
func (r *Rwalk) Tag() uint16 { return r.tag }

func (r *Rwalk) Encode(dst []byte) error {
	binary.LittleEndian.PutUint16(dst, uint16(len(r.Qids)))
	off := 2
	for i := range r.Qids {
		r.Qids[i].Encode(dst[off:])
		off += 13
	}
	return nil
}

func (r *Rwalk) Decode(src []byte) error {
	s := binary.LittleEndian.Uint16(src)
	r.Qids = make([]Qid, s)
	off := 2
	for i := range r.Qids {
		r.Qids[i].Decode(src[off:])
		off += 13
	}
	return nil
}

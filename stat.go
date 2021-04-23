package ninep

import "encoding/binary"

type Tstat struct {
	rf  respFunc
	t   uint16
	Fid uint32
}

func (t *Tstat) size() int   { return 4 }
func (t *Tstat) typ() byte  { return tstat }
func (t *Tstat) tag() uint16 { return t.t }

func (t *Tstat) encode(dst []byte) error { binary.LittleEndian.PutUint32(dst, t.Fid); return nil }
func (t *Tstat) decode(src []byte) error { t.Fid = binary.LittleEndian.Uint32(src); return nil }

func (t *Tstat) Respond(r *Rstat, err string) {
	if r != nil {
		r.t = t.t
	}
	t.rf(t, r, err)
}

type Rstat struct {
	t uint16
	Dir
}

func (r *Rstat) encode(b []byte) error {
	binary.LittleEndian.PutUint16(b, uint16(r.Dir.size()))
	r.Dir.encode(b[2:])
	return nil
}

func (r *Rstat) decode(b []byte) error {
	r.Dir.decode(b[2:])
	return nil
}

func (r *Rstat) size() int   { return 2 + r.Dir.size() }
func (r *Rstat) typ() byte  { return rstat }
func (r *Rstat) tag() uint16 { return r.t }

type Twstat struct {
	rf  respFunc
	t   uint16
	Fid uint32
	Dir
}

func (t *Twstat) size() int   { return 4 + t.Dir.size() }
func (t *Twstat) typ() byte  { return twstat }
func (t *Twstat) tag() uint16 { return t.t }

func (t *Twstat) Respond(r *Rwstat, err string) {
	if r != nil {
		r.t = t.t
	}
	t.rf(t, r, err)
}

func (t *Twstat) encode(dst []byte) error {
	binary.LittleEndian.PutUint32(dst, t.Fid)
	binary.LittleEndian.PutUint16(dst[4:], uint16(t.Dir.size()))
	t.Dir.encode(dst[6:])
	return nil
}

func (t *Twstat) decode(src []byte) error {
	t.Fid = binary.LittleEndian.Uint32(src)
	t.Dir.decode(src[6:])
	return nil
}

type Rwstat struct {
	t uint16
}

func (r *Rwstat) size() int               { return 0 }
func (r *Rwstat) typ() byte              { return rwstat }
func (r *Rwstat) tag() uint16             { return r.t }
func (r *Rwstat) encode(dst []byte) error { return nil }
func (r *Rwstat) decode(src []byte) error { return nil }

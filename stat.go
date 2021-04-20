package ninep

import "encoding/binary"

type Tstat struct {
	rf  respFunc
	tag uint16
	Fid uint32
}

func (t *Tstat) Size() int   { return 4 }
func (t *Tstat) Type() byte  { return tstat }
func (t *Tstat) Tag() uint16 { return t.tag }

func (t *Tstat) Encode(dst []byte) error { binary.LittleEndian.PutUint32(dst, t.Fid); return nil }
func (t *Tstat) Decode(src []byte) error { t.Fid = binary.LittleEndian.Uint32(src); return nil }

func (t *Tstat) Respond(r *Rstat, err string) {
	if r != nil {
		r.tag = t.tag
	}
	t.rf(t, r, err)
}

type Rstat struct {
	tag uint16
	Fid uint32
	Dir
}

func (r *Rstat) Size() int   { return 4 + r.Dir.Size() }
func (r *Rstat) Type() byte  { return rstat }
func (r *Rstat) Tag() uint16 { return r.tag }

func (r *Rstat) Encode(dst []byte) error {
	binary.LittleEndian.PutUint32(dst, r.Fid)
	r.Dir.Encode(dst[4:])
	return nil
}

func (r *Rstat) Decode(src []byte) error {
	r.Fid = binary.LittleEndian.Uint32(src)
	r.Dir.Decode(src[4:])
	return nil
}

type Twstat struct {
	rf  respFunc
	tag uint16
	Fid uint32
	Dir
}

func (t *Twstat) Size() int   { return 4 + t.Dir.Size() }
func (t *Twstat) Type() byte  { return twstat }
func (t *Twstat) Tag() uint16 { return t.tag }

func (t *Twstat) Respond(r *Rwstat, err string) {
	if r != nil {
		r.tag = t.tag
	}
	t.rf(t, r, err)
}

func (t *Twstat) Encode(dst []byte) error {
	binary.LittleEndian.PutUint32(dst, t.Fid)
	t.Dir.Encode(dst[4:])
	return nil
}

func (t *Twstat) Decode(src []byte) error {
	t.Fid = binary.LittleEndian.Uint32(src)
	t.Dir.Decode(src[4:])
	return nil
}

type Rwstat struct {
	tag uint16
}

func (r *Rwstat) Size() int               { return 0 }
func (r *Rwstat) Type() byte              { return rwstat }
func (r *Rwstat) Tag() uint16             { return r.tag }
func (r *Rwstat) Encode(dst []byte) error { return nil }
func (r *Rwstat) Decode(src []byte) error { return nil }

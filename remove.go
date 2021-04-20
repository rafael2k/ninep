package ninep

import "encoding/binary"

type Tremove struct {
	rf  respFunc
	tag uint16
	Fid uint32
}

func (t *Tremove) Size() int   { return 4 }
func (t *Tremove) Type() byte  { return tremove }
func (t *Tremove) Tag() uint16 { return t.tag }

func (t *Tremove) Respond(r *Rremove, err string) {
	if r != nil {
		r.tag = t.tag
	}
	t.rf(t, r, err)
}

func (t *Tremove) Encode(dst []byte) error { binary.LittleEndian.PutUint32(dst, t.Fid); return nil }
func (t *Tremove) Decode(src []byte) error { t.Fid = binary.LittleEndian.Uint32(src); return nil }

type Rremove struct {
	tag uint16
}

func (r *Rremove) Size() int               { return 0 }
func (r *Rremove) Type() byte              { return rremove }
func (r *Rremove) Tag() uint16             { return r.tag }
func (r *Rremove) Encode(dst []byte) error { return nil }
func (r *Rremove) Decode(src []byte) error { return nil }

type Tclunk struct {
	rf  respFunc
	tag uint16
	Fid uint32
}

func (t *Tclunk) Size() int   { return 4 }
func (t *Tclunk) Type() byte  { return tclunk }
func (t *Tclunk) Tag() uint16 { return t.tag }

func (t *Tclunk) Respond(r *Rclunk, err string) {
	if r != nil {
		r.tag = t.tag
	}
	t.rf(t, r, err)
}

func (t *Tclunk) Encode(dst []byte) error { binary.LittleEndian.PutUint32(dst, t.Fid); return nil }
func (t *Tclunk) Decode(src []byte) error { t.Fid = binary.LittleEndian.Uint32(src); return nil }

type Rclunk struct {
	tag uint16
}

func (r *Rclunk) Size() int               { return 0 }
func (r *Rclunk) Type() byte              { return rclunk }
func (r *Rclunk) Tag() uint16             { return r.tag }
func (r *Rclunk) Encode(dst []byte) error { return nil }
func (r *Rclunk) Decode(src []byte) error { return nil }

type Tflush struct {
	rf     respFunc
	tag    uint16
	Oldtag uint16
}

func (t *Tflush) Size() int   { return 2 }
func (t *Tflush) Type() byte  { return tflush }
func (t *Tflush) Tag() uint16 { return t.tag }

func (t *Tflush) Respond(r *Rflush, err string) {
	if r != nil {
		r.tag = t.tag
	}
	t.rf(t, r, err)
}

func (t *Tflush) Encode(dst []byte) error { binary.LittleEndian.PutUint16(dst, t.Oldtag); return nil }
func (t *Tflush) Decode(src []byte) error { t.Oldtag = binary.LittleEndian.Uint16(src); return nil }

type Rflush struct {
	tag uint16
}

func (r *Rflush) Size() int               { return 0 }
func (r *Rflush) Type() byte              { return rflush }
func (r *Rflush) Tag() uint16             { return r.tag }
func (r *Rflush) Encode(dst []byte) error { return nil }
func (r *Rflush) Decode(src []byte) error { return nil }

package ninep

import "encoding/binary"

type Tremove struct {
	rf  respFunc
	t   uint16
	Fid uint32
}

func (t *Tremove) size() int   { return 4 }
func (t *Tremove) typ() byte  { return tremove }
func (t *Tremove) tag() uint16 { return t.t }

func (t *Tremove) Respond(r *Rremove, err string) {
	if r != nil {
		r.t = t.t
	}
	t.rf(t, r, err)
}

func (t *Tremove) encode(dst []byte) error { binary.LittleEndian.PutUint32(dst, t.Fid); return nil }
func (t *Tremove) decode(src []byte) error { t.Fid = binary.LittleEndian.Uint32(src); return nil }

type Rremove struct {
	t uint16
}

func (r *Rremove) size() int               { return 0 }
func (r *Rremove) typ() byte              { return rremove }
func (r *Rremove) tag() uint16             { return r.t }
func (r *Rremove) encode(dst []byte) error { return nil }
func (r *Rremove) decode(src []byte) error { return nil }

type Tclunk struct {
	rf  respFunc
	t   uint16
	Fid uint32
}

func (t *Tclunk) size() int   { return 4 }
func (t *Tclunk) typ() byte  { return tclunk }
func (t *Tclunk) tag() uint16 { return t.t }

func (t *Tclunk) Respond(r *Rclunk, err string) {
	if r != nil {
		r.t = t.t
	}
	t.rf(t, r, err)
}

func (t *Tclunk) encode(dst []byte) error { binary.LittleEndian.PutUint32(dst, t.Fid); return nil }
func (t *Tclunk) decode(src []byte) error { t.Fid = binary.LittleEndian.Uint32(src); return nil }

type Rclunk struct {
	t uint16
}

func (r *Rclunk) size() int               { return 0 }
func (r *Rclunk) typ() byte              { return rclunk }
func (r *Rclunk) tag() uint16             { return r.t }
func (r *Rclunk) encode(dst []byte) error { return nil }
func (r *Rclunk) decode(src []byte) error { return nil }

type Tflush struct {
	rf     respFunc
	t      uint16
	Oldtag uint16
}

func (t *Tflush) size() int   { return 2 }
func (t *Tflush) typ() byte  { return tflush }
func (t *Tflush) tag() uint16 { return t.t }

func (t *Tflush) Respond(r *Rflush, err string) {
	if r != nil {
		r.t = t.t
	}
	t.rf(t, r, err)
}

func (t *Tflush) encode(dst []byte) error { binary.LittleEndian.PutUint16(dst, t.Oldtag); return nil }
func (t *Tflush) decode(src []byte) error { t.Oldtag = binary.LittleEndian.Uint16(src); return nil }

type Rflush struct {
	t uint16
}

func (r *Rflush) size() int               { return 0 }
func (r *Rflush) typ() byte              { return rflush }
func (r *Rflush) tag() uint16             { return r.t }
func (r *Rflush) encode(dst []byte) error { return nil }
func (r *Rflush) decode(src []byte) error { return nil }

package ninep

import "encoding/binary"

type Twrite struct {
	rf   respFunc
	tag  uint16
	Fid  uint32
	Off  uint64
	Data []byte
}

func (t *Twrite) Size() int   { return 4 + 8 + 4 + len(t.Data) }
func (t *Twrite) Type() byte  { return twrite }
func (t *Twrite) Tag() uint16 { return t.tag }

func (t *Twrite) Respond(r *Rwrite, err string) {
	if r != nil {
		r.tag = t.tag
	}
	t.rf(t, r, err)
}

func (t *Twrite) Encode(b []byte) error {
	binary.LittleEndian.PutUint32(b, t.Fid)
	binary.LittleEndian.PutUint64(b[4:], t.Off)
	binary.LittleEndian.PutUint32(b[12:], uint32(len(t.Data)))
	copy(b[16:], t.Data)
	return nil
}

func (t *Twrite) Decode(b []byte) error {
	t.Fid = binary.LittleEndian.Uint32(b)
	t.Off = binary.LittleEndian.Uint64(b[4:])
	t.Data = b[16:]
	return nil
}

type Rwrite struct {
	tag   uint16
	Count uint32
}

func (r *Rwrite) Size() int   { return 4 }
func (r *Rwrite) Type() byte  { return rwrite }
func (r *Rwrite) Tag() uint16 { return r.tag }

func (r *Rwrite) Encode(b []byte) error { binary.LittleEndian.PutUint32(b, r.Count); return nil }
func (r *Rwrite) Decode(b []byte) error { r.Count = binary.LittleEndian.Uint32(b); return nil }

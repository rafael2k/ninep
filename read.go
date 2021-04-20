package ninep

import "encoding/binary"

type Tread struct {
	rf    respFunc
	tag   uint16
	Fid   uint32
	Off   uint64
	Count uint32
}

func (t *Tread) Size() int   { return 4 + 8 + 4 }
func (t *Tread) Type() byte  { return tread }
func (t *Tread) Tag() uint16 { return t.tag }

func (t *Tread) Respond(r *Rread, err string) {
	if r != nil {
		r.tag = t.tag
	}
	t.rf(t, r, err)
}

func (t *Tread) Encode(b []byte) error {
	binary.LittleEndian.PutUint32(b, t.Fid)
	binary.LittleEndian.PutUint64(b[4:], t.Off)
	binary.LittleEndian.PutUint32(b[12:], t.Count)
	return nil
}

func (t *Tread) Decode(b []byte) error {
	t.Fid = binary.LittleEndian.Uint32(b)
	t.Off = binary.LittleEndian.Uint64(b[4:])
	t.Count = binary.LittleEndian.Uint32(b[12:])
	return nil
}

type Rread struct {
	tag  uint16
	Data []byte
}

func (r *Rread) Size() int   { return 4 + len(r.Data) }
func (r *Rread) Type() byte  { return rread }
func (r *Rread) Tag() uint16 { return r.tag }

func (r *Rread) Encode(b []byte) error {
	binary.LittleEndian.PutUint32(b, uint32(len(r.Data)))
	copy(b[4:], r.Data)
	return nil
}

func (r *Rread) Decode(b []byte) error {
	r.Data = b[4:]
	return nil
}

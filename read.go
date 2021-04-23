package ninep

import "encoding/binary"

type Tread struct {
	rf    respFunc
	t     uint16
	Fid   uint32
	Off   uint64
	Count uint32
}

func (t *Tread) size() int   { return 4 + 8 + 4 }
func (t *Tread) typ() byte  { return tread }
func (t *Tread) tag() uint16 { return t.t }

func (t *Tread) Respond(r *Rread, err string) {
	if r != nil {
		r.t = t.t
	}
	t.rf(t, r, err)
}

func (t *Tread) encode(b []byte) error {
	binary.LittleEndian.PutUint32(b, t.Fid)
	binary.LittleEndian.PutUint64(b[4:], t.Off)
	binary.LittleEndian.PutUint32(b[12:], t.Count)
	return nil
}

func (t *Tread) decode(b []byte) error {
	t.Fid = binary.LittleEndian.Uint32(b)
	t.Off = binary.LittleEndian.Uint64(b[4:])
	t.Count = binary.LittleEndian.Uint32(b[12:])
	return nil
}

type Rread struct {
	t    uint16
	Data []byte
}

func (r *Rread) size() int   { return 4 + len(r.Data) }
func (r *Rread) typ() byte  { return rread }
func (r *Rread) tag() uint16 { return r.t }

func (r *Rread) encode(b []byte) error {
	binary.LittleEndian.PutUint32(b, uint32(len(r.Data)))
	copy(b[4:], r.Data)
	return nil
}

func (r *Rread) decode(b []byte) error {
	r.Data = b[4:]
	return nil
}

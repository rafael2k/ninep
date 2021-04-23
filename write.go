package ninep

import "encoding/binary"

type Twrite struct {
	rf   respFunc
	t    uint16
	Fid  uint32
	Off  uint64
	Data []byte
}

func (t *Twrite) size() int   { return 4 + 8 + 4 + len(t.Data) }
func (t *Twrite) typ() byte  { return twrite }
func (t *Twrite) tag() uint16 { return t.t }

func (t *Twrite) Respond(r *Rwrite, err string) {
	if r != nil {
		r.t = t.t
	}
	t.rf(t, r, err)
}

func (t *Twrite) encode(b []byte) error {
	binary.LittleEndian.PutUint32(b, t.Fid)
	binary.LittleEndian.PutUint64(b[4:], t.Off)
	binary.LittleEndian.PutUint32(b[12:], uint32(len(t.Data)))
	copy(b[16:], t.Data)
	return nil
}

func (t *Twrite) decode(b []byte) error {
	t.Fid = binary.LittleEndian.Uint32(b)
	t.Off = binary.LittleEndian.Uint64(b[4:])
	t.Data = b[16:]
	return nil
}

type Rwrite struct {
	t     uint16
	Count uint32
}

func (r *Rwrite) size() int   { return 4 }
func (r *Rwrite) typ() byte  { return rwrite }
func (r *Rwrite) tag() uint16 { return r.t }

func (r *Rwrite) encode(b []byte) error { binary.LittleEndian.PutUint32(b, r.Count); return nil }
func (r *Rwrite) decode(b []byte) error { r.Count = binary.LittleEndian.Uint32(b); return nil }

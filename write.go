package ninep

import "encoding/binary"

type Twrite struct {
	Header
	Fid  uint32
	Off  uint64
	Data []byte
}

func (t *Twrite) Type() byte { return twrite }
func (t *Twrite) Size() int  { return 4 + 8 + 4 + len(t.Data) }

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
	Header
	Count uint32
}

func (r *Rwrite) Type() byte { return rwrite }
func (r *Rwrite) Size() int  { return 4 }

func (r *Rwrite) Encode(b []byte) error { binary.LittleEndian.PutUint32(b, r.Count); return nil }
func (r *Rwrite) Decode(b []byte) error { r.Count = binary.LittleEndian.Uint32(b); return nil }
